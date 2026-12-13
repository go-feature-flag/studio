package repository

import (
	"context"
	"errors"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrRelayProxyPreviousSecretActive prevents a rotation from revoking a secret
// that relay proxies may still be using during its grace period.
var ErrRelayProxyPreviousSecretActive = errors.New("previous relay proxy secret is still valid")

type CompanyRepo struct{ db *DB }

func NewCompanyRepo(db *DB) *CompanyRepo { return &CompanyRepo{db: db} }

const companyCols = `id, display_name, description, relay_proxy_url, created_at, updated_at`

func scanCompany(row pgx.Row, c *model.Company) error {
	return row.Scan(&c.ID, &c.DisplayName, &c.Description, &c.RelayProxyURL, &c.CreatedAt, &c.UpdatedAt)
}

func (r *CompanyRepo) Create(ctx context.Context, displayName, description string) (*model.Company, error) {
	var c model.Company
	err := scanCompany(r.db.Pool.QueryRow(ctx,
		`INSERT INTO companies (display_name, description) VALUES ($1, $2)
		 RETURNING `+companyCols,
		displayName, description,
	), &c)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CompanyRepo) GetByID(ctx context.Context, id string) (*model.Company, error) {
	var c model.Company
	err := scanCompany(r.db.Pool.QueryRow(ctx,
		`SELECT `+companyCols+` FROM companies WHERE id = $1`, id,
	), &c)
	if err != nil {
		if isNoRows(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

// First returns the oldest company, or nil, nil when there is none. In mono
// company mode it is THE company.
func (r *CompanyRepo) First(ctx context.Context) (*model.Company, error) {
	var c model.Company
	err := scanCompany(r.db.Pool.QueryRow(ctx,
		`SELECT `+companyCols+` FROM companies ORDER BY created_at, id LIMIT 1`,
	), &c)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CompanyRepo) List(ctx context.Context) ([]model.Company, error) {
	rows, err := r.db.Pool.Query(ctx,
		`SELECT `+companyCols+` FROM companies ORDER BY display_name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[model.Company])
}

// Update applies optional patches: nil fields are COALESCE'd.
func (r *CompanyRepo) Update(
	ctx context.Context, id string, displayName, description, relayProxyURL *string,
) (*model.Company, error) {
	var c model.Company
	err := scanCompany(r.db.Pool.QueryRow(ctx, `
		UPDATE companies SET
			display_name    = COALESCE($2, display_name),
			description     = COALESCE($3, description),
			relay_proxy_url = COALESCE($4, relay_proxy_url),
			updated_at      = NOW()
		WHERE id = $1
		RETURNING `+companyCols, id, displayName, description, relayProxyURL,
	), &c)
	if err != nil {
		if isNoRows(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

// Delete removes the company and its teams (by cascade). users.company_id has
// no ON DELETE action, because SET NULL would leave company_role behind and
// break users_company_role_pair, so members are detached first in the same
// transaction.
func (r *CompanyRepo) Delete(ctx context.Context, id string) error {
	err := pgx.BeginFunc(ctx, r.db.Pool, func(tx pgx.Tx) error {
		// Locking the company first makes a concurrent membership write wait
		// for the delete and then fail, instead of slipping a member in
		// between the detach and the delete.
		if err := tx.QueryRow(ctx, `SELECT id FROM companies WHERE id = $1 FOR UPDATE`, id).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET company_id = NULL, company_role = NULL, updated_at = NOW()
			WHERE company_id = $1`, id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM companies WHERE id = $1`, id)
		return err
	})
	if isNoRows(err) {
		return ErrNotFound
	}
	return err
}

func (r *CompanyRepo) ListMembers(ctx context.Context, companyID string) ([]model.CompanyMember, error) {
	rows, err := r.db.Pool.Query(ctx, `
		SELECT u.id, u.company_id, u.id AS user_id, u.email, u.name, u.company_role AS role, u.created_at
		FROM users u
		WHERE u.company_id = $1 AND u.company_role IS NOT NULL
		ORDER BY u.email`, companyID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[model.CompanyMember])
}

const companyMemberCols = `id, company_id, id AS user_id, email, name, company_role AS role, created_at`

// SetMember assigns a user to a company with the given role and returns the
// membership plus the previous role ("" when newly added), both from the
// write itself. Fails with ErrConflictOrNotFound if the user doesn't exist or
// is attached to a different company (one company per user), and with
// ErrLastCompanyAdmin if it would demote the company's only admin.
func (r *CompanyRepo) SetMember(
	ctx context.Context, companyID, userID string, role model.CompanyRole,
) (*model.CompanyMember, model.CompanyRole, error) {
	return r.memberWrite(ctx, role != model.CompanyRoleAdmin, companyID, userID, `
		UPDATE users SET company_id = $1, company_role = $2, updated_at = NOW()
		WHERE id = $3 AND (company_id IS NULL OR company_id = $1)
		RETURNING `+companyMemberCols+`, old.company_role`,
		ErrConflictOrNotFound, companyID, role, userID)
}

// ErrCompanyExists is returned by CreateWithAdmin in mono company mode when a
// company already exists.
var ErrCompanyExists = errors.New("a company already exists")

// CreateWithAdmin creates a company in one transaction and, unless adminID is
// "", makes that user its admin, so a failed assignment leaves no empty
// company behind. The admin must not belong to any company yet
// (ErrConflictOrNotFound otherwise). In mono company mode it fails with
// ErrCompanyExists when a company exists, and makes every user without a
// company a member: everyone belongs to the single company, including those
// who logged in before it existed.
func (r *CompanyRepo) CreateWithAdmin(
	ctx context.Context, req *model.CreateCompanyRequest, adminID string, mono bool,
) (*model.Company, *model.CompanyMember, error) {
	var c model.Company
	var admin *model.CompanyMember
	// READ COMMITTED: ensureNoCompany must see a company committed while it
	// waited on the lock, and the users updates below re-check company_id
	// against concurrent commits instead of failing to serialize.
	err := pgx.BeginTxFunc(ctx, r.db.Pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if mono {
			if err := ensureNoCompany(ctx, tx); err != nil {
				return err
			}
		}
		err := scanCompany(tx.QueryRow(ctx,
			`INSERT INTO companies (display_name, description, relay_proxy_url) VALUES ($1, $2, $3)
			 RETURNING `+companyCols,
			req.DisplayName, req.Description, req.RelayProxyURL), &c)
		if err != nil {
			return err
		}
		if adminID != "" {
			var m model.CompanyMember
			err = tx.QueryRow(ctx, `
				UPDATE users SET company_id = $1, company_role = 'admin', updated_at = NOW()
				WHERE id = $2 AND company_id IS NULL
				RETURNING `+companyMemberCols, c.ID, adminID,
			).Scan(&m.ID, &m.CompanyID, &m.UserID, &m.Email, &m.Name, &m.Role, &m.CreatedAt)
			if isNoRows(err) {
				return ErrConflictOrNotFound
			}
			if err != nil {
				return err
			}
			admin = &m
		}
		if mono {
			_, err = tx.Exec(ctx, `UPDATE users SET company_id = $1, company_role = 'member', updated_at = NOW()
				WHERE company_id IS NULL`, c.ID)
		}
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return &c, admin, nil
}

// ensureNoCompany fails with ErrCompanyExists when a company exists. The
// advisory lock serializes mono company creates; the check is a separate
// statement so its snapshot is taken once the lock is held.
func ensureNoCompany(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('goff-studio:mono-company', 0))`)
	if err != nil {
		return err
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM companies)`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrCompanyExists
	}
	return nil
}

// UpdateMemberRole sets an existing member's role and returns the previous one.
// Fails with ErrLastCompanyAdmin if it would demote the company's only admin.
func (r *CompanyRepo) UpdateMemberRole(
	ctx context.Context, companyID, userID string, role model.CompanyRole,
) (*model.CompanyMember, model.CompanyRole, error) {
	return r.memberWrite(ctx, role != model.CompanyRoleAdmin, companyID, userID, `
		UPDATE users SET company_role = $3, updated_at = NOW()
		WHERE company_id = $1 AND id = $2
		RETURNING `+companyMemberCols+`, old.company_role`,
		ErrNotFound, companyID, userID, role)
}

// memberWrite runs a users write returning companyMemberCols plus the previous
// role, behind the last-admin guard when demote is set; zero rows → notFound.
func (r *CompanyRepo) memberWrite(
	ctx context.Context, demote bool, companyID, userID, q string, notFound error, args ...any,
) (*model.CompanyMember, model.CompanyRole, error) {
	var m model.CompanyMember
	var prev *model.CompanyRole
	err := companyAdmins.write(ctx, r.db, demote, companyID, userID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, q, args...).
			Scan(&m.ID, &m.CompanyID, &m.UserID, &m.Email, &m.Name, &m.Role, &m.CreatedAt, &prev)
	})
	if err != nil {
		// 23503: the company doesn't exist (or is being deleted).
		var pgErr *pgconn.PgError
		if isNoRows(err) || (errors.As(err, &pgErr) && pgErr.Code == "23503") {
			return nil, "", notFound
		}
		return nil, "", err
	}
	if prev == nil {
		return &m, "", nil
	}
	return &m, *prev, nil
}

// RemoveMember detaches the user from the company and, in the same
// transaction, drops their explicit roles on the company's teams so a former
// member keeps no team access. It returns the role the user had, or
// ErrLastCompanyAdmin if the user is the company's only admin.
func (r *CompanyRepo) RemoveMember(ctx context.Context, companyID, userID string) (model.CompanyRole, error) {
	var prev model.CompanyRole
	err := companyAdmins.write(ctx, r.db, true, companyID, userID, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`UPDATE users SET company_id = NULL, company_role = NULL, updated_at = NOW()
			 WHERE company_id = $1 AND id = $2 RETURNING old.company_role`, companyID, userID).Scan(&prev)
		if err != nil {
			if isNoRows(err) {
				return ErrNotFound
			}
			return err
		}
		_, err = tx.Exec(ctx,
			`DELETE FROM team_members
			 WHERE user_id = $2 AND team_id IN (SELECT id FROM teams WHERE company_id = $1)`, companyID, userID)
		return err
	})
	return prev, err
}

// Membership returns the user's company role and id, if any.
func (r *CompanyRepo) Membership(ctx context.Context, userID string) (*model.CompanyMembership, error) {
	var m model.CompanyMembership
	err := r.db.Pool.QueryRow(ctx, `
		SELECT c.id, c.display_name, u.company_role
		FROM users u JOIN companies c ON c.id = u.company_id
		WHERE u.id = $1 AND u.company_role IS NOT NULL`, userID,
	).Scan(&m.CompanyID, &m.CompanyDisplayName, &m.Role)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

// SetRelayProxySecret replaces the company's relay proxy secret. With
// keepPrevious > 0 the replaced secret stays valid that long. Rotation is
// blocked until an existing previous secret expires or is explicitly revoked.
func (r *CompanyRepo) SetRelayProxySecret(
	ctx context.Context, companyID, secret string, keepPrevious time.Duration,
) (*model.RelayProxySecret, error) {
	s := model.RelayProxySecret{Secret: secret}
	// SET expressions read the row before the update, so the previous secret
	// is the one being replaced. The predicate is rechecked after concurrent
	// updates, so a rotation cannot overwrite an active previous secret.
	err := r.db.Pool.QueryRow(ctx, `
		UPDATE companies SET
			relay_proxy_previous_secret = CASE WHEN $3 > 0 THEN relay_proxy_secret END,
			relay_proxy_previous_secret_expires_at =
				CASE WHEN $3 > 0 AND relay_proxy_secret IS NOT NULL THEN NOW() + make_interval(secs => $3) END,
			relay_proxy_secret = $2, relay_proxy_secret_created_at = NOW()
		WHERE id = $1 AND (relay_proxy_previous_secret IS NULL
			OR relay_proxy_previous_secret_expires_at IS NULL
			OR relay_proxy_previous_secret_expires_at <= NOW())
		RETURNING relay_proxy_secret_created_at, relay_proxy_previous_secret_expires_at,
			RIGHT(relay_proxy_previous_secret, 5)`,
		companyID, secret, keepPrevious.Seconds()).Scan(&s.CreatedAt, &s.PreviousExpiresAt, &s.PreviousSecretEnd)
	if err != nil {
		if isNoRows(err) {
			if _, lookupErr := r.GetByID(ctx, companyID); lookupErr != nil {
				return nil, lookupErr
			}
			return nil, ErrRelayProxyPreviousSecretActive
		}
		return nil, err
	}
	return &s, nil
}

// GetRelayProxySecret returns the company's relay proxy secret, or nil, nil
// when none was generated.
func (r *CompanyRepo) GetRelayProxySecret(ctx context.Context, companyID string) (*model.RelayProxySecret, error) {
	var secret, previousEnd *string
	var createdAt, previousExpiresAt *time.Time
	err := r.db.Pool.QueryRow(ctx, `
		SELECT relay_proxy_secret, relay_proxy_secret_created_at,
			CASE WHEN relay_proxy_previous_secret_expires_at > NOW() THEN relay_proxy_previous_secret_expires_at END,
			CASE WHEN relay_proxy_previous_secret_expires_at > NOW() THEN RIGHT(relay_proxy_previous_secret, 5) END
		FROM companies WHERE id = $1`, companyID,
	).Scan(&secret, &createdAt, &previousExpiresAt, &previousEnd)
	if err != nil {
		if isNoRows(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if secret == nil || createdAt == nil {
		return nil, nil
	}
	return &model.RelayProxySecret{
		Secret: *secret, CreatedAt: *createdAt, PreviousExpiresAt: previousExpiresAt, PreviousSecretEnd: previousEnd,
	}, nil
}

// RevokePreviousRelayProxySecret stops accepting the secret the last rotation
// replaced, before its expiry.
func (r *CompanyRepo) RevokePreviousRelayProxySecret(ctx context.Context, companyID string) error {
	tag, err := r.db.Pool.Exec(ctx, `
		UPDATE companies SET relay_proxy_previous_secret = NULL, relay_proxy_previous_secret_expires_at = NULL
		WHERE id = $1`, companyID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// IDByRelayProxySecret returns the company holding secret, as its current
// secret or a previous one not expired yet, or ErrNotFound.
func (r *CompanyRepo) IDByRelayProxySecret(ctx context.Context, secret string) (string, error) {
	var id string
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id FROM companies
		WHERE relay_proxy_secret = $1
			OR (relay_proxy_previous_secret = $1 AND relay_proxy_previous_secret_expires_at > NOW())`,
		secret).Scan(&id)
	if isNoRows(err) {
		return "", ErrNotFound
	}
	return id, err
}
