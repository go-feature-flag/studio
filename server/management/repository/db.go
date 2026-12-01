package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/gofeatureflag/flag-management-system/server/management/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	// ErrNotFound is returned by lookups (GetByID, GetByEmail...) when no live
	// row matches. Optional reads (Membership, GetRole, First) return nil or ""
	// instead: having none is a normal state there.
	ErrNotFound           = errors.New("not found")
	ErrConflictOrNotFound = errors.New("conflict or not found")
	// ErrLastCompanyAdmin and ErrLastTeamAdmin refuse demoting or removing the
	// only admin, so a company or team always keeps someone able to manage it.
	ErrLastCompanyAdmin = errors.New("company must keep at least one admin")
	ErrLastTeamAdmin    = errors.New("team must keep at least one admin")
)

type DB struct {
	Pool *pgxpool.Pool
}

func NewDB(ctx context.Context, cfg config.DBConfig) (*DB, error) {
	pcfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse db url: %w", err)
	}
	if cfg.MaxConns > 0 {
		pcfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		pcfg.MinConns = cfg.MinConns
	}
	if cfg.ConnMaxLifetime > 0 {
		pcfg.MaxConnLifetime = cfg.ConnMaxLifetime
	}
	// A span per query (SQL in db.query.text), via the global tracer provider.
	pcfg.ConnConfig.Tracer = otelpgx.NewTracer()

	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, pcfg)
	if err != nil {
		return nil, fmt.Errorf("connect db: %w", err)
	}
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	var versionNum int
	var version string
	if err := pool.QueryRow(pingCtx, `SELECT current_setting('server_version_num')::int,
		current_setting('server_version')`).Scan(&versionNum, &version); err != nil {
		pool.Close()
		return nil, fmt.Errorf("read db server version: %w", err)
	}
	if err := requireServerVersion(versionNum, version); err != nil {
		pool.Close()
		return nil, err
	}
	if err := otelpgx.RecordStats(pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db pool metrics: %w", err)
	}
	return &DB{Pool: pool}, nil
}

// minServerVersionNum is the oldest Postgres the schema runs on (as in
// server_version_num): uuidv7() and VIRTUAL generated columns are new in 18.
const minServerVersionNum = 180000

// requireServerVersion fails on a server older than PostgreSQL 18 with a clear
// message, instead of an obscure error at migration time.
func requireServerVersion(num int, version string) error {
	if num < minServerVersionNum {
		return fmt.Errorf("PostgreSQL 18 or later is required, found %s", version)
	}
	return nil
}

func (d *DB) Close() {
	if d.Pool != nil {
		d.Pool.Close()
	}
}

// execOne runs a write that must touch at least one row; zero rows → ErrNotFound.
func (d *DB) execOne(ctx context.Context, q string, args ...any) error {
	ct, err := d.Pool.Exec(ctx, q, args...)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// adminGuard serializes the membership writes of a company or team: lock
// locks its row, lastAdmin tells whether user $2 is its only admin, and err is
// returned when a demotion or removal targets them. lastAdmin compares the
// ids in SQL: the API accepts uppercase UUIDs, which Postgres matches but a Go
// string comparison would not.
type adminGuard struct {
	lock, lastAdmin string
	err             error
}

var (
	companyAdmins = adminGuard{
		lock: `SELECT 1 FROM companies WHERE id = $1 FOR NO KEY UPDATE`,
		lastAdmin: `SELECT COALESCE(COUNT(*) = 1 AND BOOL_OR(id = $2), false)
			FROM users WHERE company_id = $1 AND company_role = 'admin'`,
		err: ErrLastCompanyAdmin,
	}
	teamAdmins = adminGuard{
		lock: `SELECT 1 FROM teams WHERE id = $1 FOR NO KEY UPDATE`,
		lastAdmin: `SELECT COALESCE(COUNT(*) = 1 AND BOOL_OR(user_id = $2), false)
			FROM team_members WHERE team_id = $1 AND role = 'admin'`,
		err: ErrLastTeamAdmin,
	}
)

// write runs fn in a transaction that first locks the company or team row,
// so its membership writes (promotions included) run one at a time and the
// admin read next sees every earlier one: READ COMMITTED takes a new snapshot
// per statement. Locking only the admin rows would miss an admin promoted
// after the read started. When demote is set, it fails with g.err if userID
// is the only admin. FOR NO KEY UPDATE leaves foreign-key checks (KEY SHARE)
// on the row free, and the parent is locked before users or team_members rows,
// in the same order as CompanyRepo.Delete and the team delete cascade.
// READ COMMITTED is set explicitly: under a repeatable read default (server
// setting or db.url) the snapshot would predate the wait for the lock.
func (g adminGuard) write(
	ctx context.Context, db *DB, demote bool, scopeID, userID string, fn func(pgx.Tx) error,
) error {
	return pgx.BeginTxFunc(ctx, db.Pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		// No row (an unknown or deleted parent) is left to fn's write to report.
		if _, err := tx.Exec(ctx, g.lock, scopeID); err != nil {
			return err
		}
		if demote {
			var last bool
			if err := tx.QueryRow(ctx, g.lastAdmin, scopeID, userID).Scan(&last); err != nil {
				return err
			}
			if last {
				return g.err
			}
		}
		return fn(tx)
	})
}

// isNoRows reports a query that matched nothing. A malformed id (pg 22P02) is
// not folded in: the API rejects those before any query (middleware.ValidIDs),
// so a failed cast here is a bug to surface, not a missing row.
func isNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
