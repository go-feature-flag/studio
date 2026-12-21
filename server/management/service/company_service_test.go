package service_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCompanyService(db *repository.DB) *service.CompanyService {
	return service.NewCompanyService(
		repository.NewCompanyRepo(db),
		repository.NewUserRepo(db),
		repository.NewAuditRepo(db),
		false,
	)
}

func TestCompanyServiceCreate(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newCompanyService(db)
	ctx := t.Context()
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)

	// founder seeds a user without a company to be a new company's admin.
	founder := func(t *testing.T) *model.User {
		t.Helper()
		return testutil.SeedUser(t, db, strings.ReplaceAll(t.Name(), "/", "-")+"@acme.com", "F", false)
	}

	t.Run("happy path with audit", func(t *testing.T) {
		f := founder(t)
		req := companyReq("Acme", f.Email)
		req.Description = "desc"
		req.RelayProxyURL = "https://relay.acme.com"
		c, err := svc.Create(ctx, model.UserActor(actor.ID), req)
		require.NoError(t, err)
		assert.Equal(t, "Acme", c.DisplayName)
		assert.Equal(t, "https://relay.acme.com", c.RelayProxyURL)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompany))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompanyMember), "admin added")
		role, err := svc.Role(ctx, c.ID, f.ID)
		require.NoError(t, err)
		assert.Equal(t, model.CompanyRoleAdmin, role, "created with its admin")
	})

	errTests := []struct {
		name       string
		req        *model.CreateCompanyWithAdminRequest
		wantFields []string
		wantErr    error
		wantMsg    string
	}{
		{name: "blank name and admin", req: companyReq("  ", " "), wantFields: []string{"displayName", "adminEmail"}},
		{name: "invalid relay proxy URL", req: func() *model.CreateCompanyWithAdminRequest {
			r := companyReq("X", "x@acme.com")
			r.RelayProxyURL = "not a url"
			return r
		}(), wantFields: []string{"relayProxyUrl"}},
		{name: "unknown admin", req: companyReq("X", "nobody@acme.com"), wantErr: service.ErrNotFound,
			wantMsg: "user with email nobody@acme.com not found"},
		{name: "admin already in a company", req: companyReq("X", "actor@acme.com"), wantErr: service.ErrConflict,
			wantMsg: "user with email actor@acme.com already belongs to a company"},
	}
	testutil.SetCompanyMember(t, db, testutil.SeedCompany(t, db, "Taken").ID, actor.ID, model.CompanyRoleAdmin)
	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			before := auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompany)
			_, err := svc.Create(ctx, model.UserActor(actor.ID), tt.req)
			if tt.wantFields != nil {
				assert.Equal(t, tt.wantFields, validationFields(t, err))
			} else {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, tt.wantMsg, service.PublicMessage(err))
			}
			assert.Equal(t, before, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompany))
		})
	}

	t.Run("a failed insert leaves no company, admin or audit entry", func(t *testing.T) {
		f := founder(t)
		_, err := db.Pool.Exec(ctx, `
			CREATE FUNCTION fail_company() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN RAISE EXCEPTION 'companies down'; END $$;
			CREATE TRIGGER fail_company BEFORE INSERT ON companies FOR EACH STATEMENT EXECUTE FUNCTION fail_company();`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, _ = db.Pool.Exec(context.Background(),
				`DROP TRIGGER fail_company ON companies; DROP FUNCTION fail_company();`)
		})
		before := auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompany)
		_, err = svc.Create(ctx, model.UserActor(actor.ID), companyReq("Down", f.Email))
		require.ErrorContains(t, err, "companies down")
		assert.Equal(t, before, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompany))
		m, err := svc.Membership(ctx, f.ID)
		require.NoError(t, err)
		assert.Nil(t, m, "the admin was not attached")
	})

	t.Run("display name limit counts characters, not bytes", func(t *testing.T) {
		_, err := svc.Create(ctx, model.UserActor(actor.ID), companyReq(strings.Repeat("é", 120), founder(t).Email))
		require.NoError(t, err)
		_, err = svc.Create(ctx, model.UserActor(actor.ID), companyReq(strings.Repeat("é", 121), founder(t).Email))
		assert.Equal(t, []string{"displayName"}, validationFields(t, err))
	})
}

func TestCompanyServiceGetUpdateDelete(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newCompanyService(db)
	ctx := t.Context()
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	company := testutil.SeedCompany(t, db, "Acme")

	t.Run("get existing", func(t *testing.T) {
		got, err := svc.Get(ctx, company.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, company.ID, got.ID)
	})

	t.Run("update happy path with audit", func(t *testing.T) {
		c, err := svc.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{
			DisplayName: new("Acme Inc"),
		})
		require.NoError(t, err)
		assert.Equal(t, "Acme Inc", c.DisplayName)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetCompany))
	})

	t.Run("update relay proxy URL: set trimmed, then clear", func(t *testing.T) {
		c, err := svc.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{
			RelayProxyURL: new("  https://relay.acme.com  "),
		})
		require.NoError(t, err)
		assert.Equal(t, "https://relay.acme.com", c.RelayProxyURL)

		c, err = svc.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{RelayProxyURL: new(" ")})
		require.NoError(t, err)
		assert.Empty(t, c.RelayProxyURL)
		assert.Equal(t, 3, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetCompany))
	})

	t.Run("update invalid relay proxy URL -> validation error", func(t *testing.T) {
		tests := []struct {
			name string
			url  string
		}{
			{name: "not a URL", url: "not a url"},
			{name: "not http(s)", url: "ftp://relay.acme.com"},
			{name: "no host", url: "https://"},
			{name: "too long", url: "https://relay.acme.com/" + strings.Repeat("a", 2048)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := svc.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{
					RelayProxyURL: new(tt.url),
				})
				assert.Equal(t, []string{"relayProxyUrl"}, validationFields(t, err))
			})
		}
	})

	t.Run("update reports every invalid field", func(t *testing.T) {
		_, err := svc.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{
			DisplayName: new(" "), RelayProxyURL: new("ftp://x"),
		})
		assert.Equal(t, []string{"displayName", "relayProxyUrl"}, validationFields(t, err))
	})

	t.Run("update missing -> not found", func(t *testing.T) {
		_, err := svc.Update(ctx, model.UserActor(actor.ID), "00000000-0000-0000-0000-000000000000",
			&model.UpdateCompanyRequest{DisplayName: new("X")})
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("update empty display name -> validation error", func(t *testing.T) {
		_, err := svc.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{
			DisplayName: new("   "),
		})
		assert.Equal(t, []string{"displayName"}, validationFields(t, err))
	})

	t.Run("delete a company with members records audit and removes it", func(t *testing.T) {
		member := testutil.SeedUser(t, db, "m@acme.com", "M", false)
		testutil.SetCompanyMember(t, db, company.ID, member.ID, model.CompanyRoleAdmin)
		require.NoError(t, svc.Delete(ctx, model.UserActor(actor.ID), company.ID))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionDelete, model.AuditTargetCompany))
		_, err := svc.Get(ctx, company.ID)
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("delete missing -> not found, no audit", func(t *testing.T) {
		assert.ErrorIs(t, svc.Delete(ctx, model.UserActor(actor.ID), company.ID), service.ErrNotFound)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionDelete, model.AuditTargetCompany))
	})
}

func TestCompanyServiceList(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newCompanyService(db)
	ctx := t.Context()

	acme := testutil.SeedCompany(t, db, "Acme")
	_ = testutil.SeedCompany(t, db, "Beta")
	member := testutil.SeedUser(t, db, "m@acme.com", "Member", false)
	testutil.SetCompanyMember(t, db, acme.ID, member.ID, model.CompanyRoleMember)

	t.Run("super admin sees all", func(t *testing.T) {
		list, err := svc.List(ctx, "irrelevant", true)
		require.NoError(t, err)
		assert.Len(t, list, 2)
	})

	t.Run("member sees only own company", func(t *testing.T) {
		list, err := svc.List(ctx, member.ID, false)
		require.NoError(t, err)
		require.Len(t, list, 1)
		assert.Equal(t, acme.ID, list[0].ID)
	})

	t.Run("unattached user sees nothing", func(t *testing.T) {
		stranger := testutil.SeedUser(t, db, "s@x.com", "S", false)
		list, err := svc.List(ctx, stranger.ID, false)
		require.NoError(t, err)
		assert.Empty(t, list)
	})
}

func TestCompanyServiceMembers(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newCompanyService(db)
	ctx := t.Context()
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	company := testutil.SeedCompany(t, db, "Acme")
	other := testutil.SeedCompany(t, db, "Beta")

	user := testutil.SeedUser(t, db, "u@acme.com", "U", false)

	t.Run("add member happy path with audit", func(t *testing.T) {
		m, added, err := svc.AddMember(ctx, model.UserActor(actor.ID), company.ID, &model.AddCompanyMemberRequest{
			Email: "u@acme.com", Role: model.CompanyRoleMember,
		})
		require.NoError(t, err)
		assert.True(t, added)
		assert.Equal(t, user.ID, m.UserID)
		assert.Equal(t, model.CompanyRoleMember, m.Role)
		assert.False(t, m.CreatedAt.IsZero())
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompanyMember))
	})

	t.Run("re-add existing member reports not added", func(t *testing.T) {
		_, added, err := svc.AddMember(ctx, model.UserActor(actor.ID), company.ID, &model.AddCompanyMemberRequest{
			Email: "u@acme.com", Role: model.CompanyRoleMember,
		})
		require.NoError(t, err)
		assert.False(t, added)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompanyMember))
		assert.Equal(t, 0, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetCompanyMember),
			"same role: nothing changed, nothing audited")
	})

	t.Run("add member invalid request -> every field reported", func(t *testing.T) {
		_, _, err := svc.AddMember(ctx, model.UserActor(actor.ID), company.ID, &model.AddCompanyMemberRequest{
			Email: " ", Role: model.CompanyRole("bogus"),
		})
		assert.Equal(t, []string{"email", "role"}, validationFields(t, err))
	})

	t.Run("add unknown email -> not found", func(t *testing.T) {
		_, _, err := svc.AddMember(ctx, model.UserActor(actor.ID), company.ID, &model.AddCompanyMemberRequest{
			Email: "nobody@acme.com", Role: model.CompanyRoleMember,
		})
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("add user already in another company -> not found", func(t *testing.T) {
		u2 := testutil.SeedUser(t, db, "u2@beta.com", "U2", false)
		testutil.SetCompanyMember(t, db, other.ID, u2.ID, model.CompanyRoleMember)
		_, _, err := svc.AddMember(ctx, model.UserActor(actor.ID), company.ID, &model.AddCompanyMemberRequest{
			Email: "u2@beta.com", Role: model.CompanyRoleMember,
		})
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("list members", func(t *testing.T) {
		members, err := svc.ListMembers(ctx, company.ID)
		require.NoError(t, err)
		require.Len(t, members, 1)
		assert.Equal(t, "u@acme.com", members[0].Email)
	})

	t.Run("update member role happy path", func(t *testing.T) {
		err := svc.UpdateMember(ctx, model.UserActor(actor.ID), company.ID, user.ID, model.CompanyRoleAdmin)
		require.NoError(t, err)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetCompanyMember))
		assertLastAudit(t, db, model.AuditTargetCompanyMember, user.ID, `{"role":"member"}`, `{"role":"admin"}`)
		require.NoError(t, svc.UpdateMember(ctx, model.UserActor(actor.ID), company.ID, user.ID, model.CompanyRoleAdmin))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetCompanyMember),
			"same role again: not audited")
	})

	t.Run("update member invalid role -> validation error", func(t *testing.T) {
		err := svc.UpdateMember(ctx, model.UserActor(actor.ID), company.ID, user.ID, model.CompanyRole("bogus"))
		assert.Equal(t, []string{"role"}, validationFields(t, err))
	})

	t.Run("update role of a non-member -> not found", func(t *testing.T) {
		stranger := testutil.SeedUser(t, db, "stranger-upd@acme.com", "S", false)
		err := svc.UpdateMember(ctx, model.UserActor(actor.ID), company.ID, stranger.ID, model.CompanyRoleAdmin)
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	// user is now the company's only admin.
	t.Run("demote the last admin -> conflict", func(t *testing.T) {
		err := svc.UpdateMember(ctx, model.UserActor(actor.ID), company.ID, user.ID, model.CompanyRoleMember)
		assert.ErrorIs(t, err, service.ErrConflict)
		_, _, err = svc.AddMember(ctx, model.UserActor(actor.ID), company.ID, &model.AddCompanyMemberRequest{
			Email: "u@acme.com", Role: model.CompanyRoleMember,
		})
		assert.ErrorIs(t, err, service.ErrConflict, "re-add as member is a demotion too")
	})

	t.Run("remove the last admin -> conflict", func(t *testing.T) {
		err := svc.RemoveMember(ctx, model.UserActor(actor.ID), company.ID, user.ID)
		assert.ErrorIs(t, err, service.ErrConflict)
	})

	t.Run("remove member happy path", func(t *testing.T) {
		admin2 := testutil.SeedUser(t, db, "admin2@acme.com", "A2", false)
		testutil.SetCompanyMember(t, db, company.ID, admin2.ID, model.CompanyRoleAdmin)
		err := svc.RemoveMember(ctx, model.UserActor(actor.ID), company.ID, user.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionDelete, model.AuditTargetCompanyMember))
		assertLastAudit(t, db, model.AuditTargetCompanyMember, user.ID, `{"role":"admin"}`, "")
		assert.ErrorIs(t, svc.RemoveMember(ctx, model.UserActor(actor.ID), company.ID, user.ID), service.ErrNotFound)
	})

	// The guard relies on READ COMMITTED: a repeatable read default (set on
	// the server or in db.url) would count admins from before the wait.
	rrCfg := db.Pool.Config()
	rrCfg.ConnConfig.RuntimeParams["default_transaction_isolation"] = "repeatable read"
	rrPool, err := pgxpool.NewWithConfig(ctx, rrCfg)
	require.NoError(t, err)
	t.Cleanup(rrPool.Close)
	for _, conn := range []struct {
		name string
		db   *repository.DB
	}{{"default", db}, {"repeatable read default", &repository.DB{Pool: rrPool}}} {
		t.Run("two admins demoting each other concurrently keep one: "+conn.name, func(t *testing.T) {
			svc := newCompanyService(conn.db)
			co := testutil.SeedCompany(t, db, "Race "+conn.name)
			a := testutil.SeedUser(t, db, "race-a-"+conn.name+"@acme.com", "A", false)
			b := testutil.SeedUser(t, db, "race-b-"+conn.name+"@acme.com", "B", false)
			testutil.SetCompanyMember(t, db, co.ID, a.ID, model.CompanyRoleAdmin)
			testutil.SetCompanyMember(t, db, co.ID, b.ID, model.CompanyRoleAdmin)
			// Locking both admins' rows holds each write after its last-admin
			// check, where a check-then-act guard lets both through.
			release := holdLock(t, db, `SELECT 1 FROM users WHERE id IN ($1, $2) FOR NO KEY UPDATE`, a.ID, b.ID)
			demote := start(t, db, func() error {
				return svc.UpdateMember(ctx, model.UserActor(actor.ID), co.ID, a.ID, model.CompanyRoleMember)
			})
			remove := start(t, db, func() error { return svc.RemoveMember(ctx, model.UserActor(actor.ID), co.ID, b.ID) })
			release()
			require.NoError(t, demote())
			require.ErrorIs(t, remove(), service.ErrConflict)
			var admins int
			require.NoError(t, db.Pool.QueryRow(ctx,
				`SELECT COUNT(*) FROM users WHERE company_id = $1 AND company_role = 'admin'`, co.ID).Scan(&admins))
			assert.Equal(t, 1, admins)
		})
	}

	t.Run("removing a member doesn't deadlock with a team add", func(t *testing.T) {
		teams := newTeamService(db)
		co := testutil.SeedCompany(t, db, "Deadlock")
		team := testutil.SeedTeam(t, db, co.ID, "Platform")
		var admins [3]*model.User
		for i := range admins {
			admins[i] = testutil.SeedUser(t, db, fmt.Sprintf("dl-%d@acme.com", i), "A", false)
			testutil.SetCompanyMember(t, db, co.ID, admins[i].ID, model.CompanyRoleAdmin)
		}
		a, b := admins[0], admins[1]
		testutil.AddTeamMember(t, db, team.ID, a.ID, model.RoleAdmin)
		// Holding the team row and a's team membership stops both writes
		// mid-way, so they then run together: the add's foreign-key check on b
		// must not wait for locks the removal holds while it waits on a's row.
		release := holdLock(t, db, `SELECT 1 FROM teams t JOIN team_members m ON m.team_id = t.id
			WHERE t.id = $1 AND m.user_id = $2 FOR NO KEY UPDATE`, team.ID, a.ID)
		add := start(t, db, func() error {
			_, _, err := teams.AddMember(ctx, model.UserActor(actor.ID), team.ID, &model.AddMemberRequest{Email: b.Email, Role: model.RoleEditor})
			return err
		})
		remove := start(t, db, func() error { return svc.RemoveMember(ctx, model.UserActor(actor.ID), co.ID, a.ID) })
		require.Equal(t, 2, lockWaiters(db), "both writes wait on the held lock")
		release()
		assert.NoError(t, add())
		assert.NoError(t, remove())
	})

	t.Run("deleting a company doesn't deadlock with an add", func(t *testing.T) {
		co := testutil.SeedCompany(t, db, "Doomed")
		admin := testutil.SeedUser(t, db, "doomed-admin@acme.com", "A", false)
		testutil.SetCompanyMember(t, db, co.ID, admin.ID, model.CompanyRoleAdmin)
		joiner := testutil.SeedUser(t, db, "doomed-joiner@acme.com", "J", false)
		// Holding the joiner's row stops the add after its guard, with the
		// delete then waiting on the add.
		release := holdLock(t, db, `SELECT 1 FROM users WHERE id = $1 FOR NO KEY UPDATE`, joiner.ID)
		add := start(t, db, func() error {
			_, _, err := svc.AddMember(ctx, model.UserActor(actor.ID), co.ID, &model.AddCompanyMemberRequest{
				Email: joiner.Email, Role: model.CompanyRoleMember,
			})
			return err
		})
		del := start(t, db, func() error { return svc.Delete(ctx, model.UserActor(actor.ID), co.ID) })
		require.Equal(t, 2, lockWaiters(db), "both writes wait on a lock")
		release()
		assert.NoError(t, add())
		assert.NoError(t, del())
		m, err := svc.Membership(ctx, joiner.ID)
		require.NoError(t, err)
		assert.Nil(t, m, "detached by the delete that ran after the add")
	})
}

func TestCompanyServiceRoleAndMembership(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newCompanyService(db)
	ctx := t.Context()
	company := testutil.SeedCompany(t, db, "Acme")
	other := testutil.SeedCompany(t, db, "Beta")
	user := testutil.SeedUser(t, db, "u@acme.com", "U", false)
	testutil.SetCompanyMember(t, db, company.ID, user.ID, model.CompanyRoleAdmin)

	t.Run("membership returns role", func(t *testing.T) {
		m, err := svc.Membership(ctx, user.ID)
		require.NoError(t, err)
		require.NotNil(t, m)
		assert.Equal(t, company.ID, m.CompanyID)
	})

	t.Run("role in own company", func(t *testing.T) {
		role, err := svc.Role(ctx, company.ID, user.ID)
		require.NoError(t, err)
		assert.Equal(t, model.CompanyRoleAdmin, role)
	})

	t.Run("role in foreign company is empty", func(t *testing.T) {
		role, err := svc.Role(ctx, other.ID, user.ID)
		require.NoError(t, err)
		assert.Equal(t, model.CompanyRole(""), role)
	})
}

func TestCompanyServiceMonoCompany(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := service.NewCompanyService(
		repository.NewCompanyRepo(db), repository.NewUserRepo(db), repository.NewAuditRepo(db), true)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)

	_, err := svc.Create(t.Context(), model.UserActor(actor.ID), companyReq("Acme", actor.Email))
	require.NoError(t, err)
	_, err = svc.Create(t.Context(), model.UserActor(actor.ID), companyReq("Beta", testutil.SeedUser(t, db, "b@acme.com", "B", false).Email))
	assert.ErrorIs(t, err, service.ErrMonoCompanyExists)
	assert.ErrorIs(t, err, service.ErrConflict)

	// The next login would re-join a removed user, so removal is refused and
	// the member is left in place.
	user := testutil.SeedUser(t, db, "u@acme.com", "U", false)
	co, err := repository.NewCompanyRepo(db).First(t.Context())
	require.NoError(t, err)
	testutil.SetCompanyMember(t, db, co.ID, user.ID, model.CompanyRoleMember)
	err = svc.RemoveMember(t.Context(), model.UserActor(actor.ID), co.ID, user.ID)
	assert.ErrorIs(t, err, service.ErrMonoRemoveMember)
	assert.ErrorIs(t, err, service.ErrConflict)
	role, err := svc.Role(t.Context(), co.ID, user.ID)
	require.NoError(t, err)
	assert.Equal(t, model.CompanyRoleMember, role)
	assert.Equal(t, 0, auditCount(t, db, model.AuditActionDelete, model.AuditTargetCompanyMember))
}

// TestMonoCompanyConcurrentCreates races two creates of the first company. A
// SHARE lock on companies lets reads through but holds every insert, so both
// creates are past any read-only check before either can insert. Without a
// guard taken before the insert, the loser deadlocks with the winner (each
// attaches the other's admin) or fails on its own admin row, instead of the
// clean 409 asserted here. Not part of
// TestCompanyServiceMonoCompany or TestOnboardingMonoCompany: they create the
// company first, and this race needs an empty companies table.
func TestMonoCompanyConcurrentCreates(t *testing.T) {
	type services struct {
		companies  *service.CompanyService
		onboarding *service.OnboardingService
	}
	tests := []struct {
		name   string
		second func(ctx context.Context, s services, admin *model.User) error
	}{
		{"POST /companies twice", func(ctx context.Context, s services, admin *model.User) error {
			_, err := s.companies.Create(ctx, model.UserActor(admin.ID), companyReq("Beta", admin.Email))
			return err
		}},
		{"POST /companies and onboarding", func(ctx context.Context, s services, admin *model.User) error {
			_, err := s.onboarding.CreateCompanyForNewUser(ctx, model.UserActor(admin.ID), true,
				&model.CreateCompanyRequest{DisplayName: "Beta"})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testutil.StartPostgres(t)
			companyRepo, userRepo, auditRepo := repository.NewCompanyRepo(db), repository.NewUserRepo(db),
				repository.NewAuditRepo(db)
			s := services{
				companies:  service.NewCompanyService(companyRepo, userRepo, auditRepo, true),
				onboarding: service.NewOnboardingService(companyRepo, userRepo, auditRepo, true),
			}
			ctx := t.Context()
			first := testutil.SeedUser(t, db, "first@acme.com", "First", true)
			second := testutil.SeedUser(t, db, "second@acme.com", "Second", true)

			release := holdLock(t, db, `LOCK TABLE companies IN SHARE MODE`)
			waitFirst := start(t, db, func() error {
				_, err := s.companies.Create(ctx, model.UserActor(first.ID), companyReq("Acme", first.Email))
				return err
			})
			waitSecond := start(t, db, func() error { return tt.second(ctx, s, second) })
			release()

			require.NoError(t, waitFirst())
			assert.ErrorIs(t, waitSecond(), service.ErrMonoCompanyExists)
			var n int
			require.NoError(t, db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM companies`).Scan(&n))
			assert.Equal(t, 1, n, "invariant: the loser rolls back either way")
		})
	}
}
