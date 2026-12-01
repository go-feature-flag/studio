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

// adminGuard is the last-admin check of a company or team: query returns the
// ids of its admins, locked, and err is returned when the user is the only one.
type adminGuard struct {
	query string
	err   error
}

var (
	companyAdmins = adminGuard{
		query: `SELECT id FROM users WHERE company_id = $1 AND company_role = 'admin' ORDER BY id FOR UPDATE`,
		err:   ErrLastCompanyAdmin,
	}
	teamAdmins = adminGuard{
		query: `SELECT user_id FROM team_members WHERE team_id = $1 AND role = 'admin' ORDER BY user_id FOR UPDATE`,
		err:   ErrLastTeamAdmin,
	}
)

// write runs fn in a transaction, after checking that userID is not the only
// admin of scopeID when demote is set. Locking the admin rows makes a
// concurrent demotion or removal wait for this transaction, then re-check the
// rows it changed (READ COMMITTED skips those no longer admin), so two admins
// can't demote each other and leave none. A conditional UPDATE alone would
// still race. ORDER BY takes the locks in the same order everywhere, so two
// guards can't deadlock.
func (g adminGuard) write(
	ctx context.Context, db *DB, demote bool, scopeID, userID string, fn func(pgx.Tx) error,
) error {
	return pgx.BeginFunc(ctx, db.Pool, func(tx pgx.Tx) error {
		if demote {
			rows, _ := tx.Query(ctx, g.query, scopeID)
			admins, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				return err
			}
			if len(admins) == 1 && admins[0] == userID {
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
