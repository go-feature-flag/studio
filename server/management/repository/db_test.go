package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/config"
	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewDB(t *testing.T) {
	tests := []struct {
		name    string
		cfg     func(t *testing.T) config.DBConfig
		wantErr string
	}{
		{
			name:    "invalid url",
			cfg:     func(*testing.T) config.DBConfig { return config.DBConfig{URL: "://bad"} },
			wantErr: "parse db url",
		},
		{
			// Nothing listens on port 1, so the pool is created but the ping fails.
			name: "unreachable server",
			cfg: func(*testing.T) config.DBConfig {
				return config.DBConfig{URL: "postgres://u:p@127.0.0.1:1/db?connect_timeout=1"}
			},
			wantErr: "ping db",
		},
		{
			name: "pool settings applied",
			cfg: func(t *testing.T) config.DBConfig {
				return config.DBConfig{
					URL:             testutil.StartPostgres(t).Pool.Config().ConnString(),
					MaxConns:        3,
					MinConns:        1,
					ConnMaxLifetime: time.Minute,
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg(t)
			db, err := repository.NewDB(t.Context(), cfg)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			defer db.Close()
			got := db.Pool.Config()
			assert.Equal(t, cfg.MaxConns, got.MaxConns)
			assert.Equal(t, cfg.MinConns, got.MinConns)
			assert.Equal(t, cfg.ConnMaxLifetime, got.MaxConnLifetime)
		})
	}
}

func TestRequireServerVersion(t *testing.T) {
	tests := []struct {
		name    string
		num     int
		version string
		wantErr string
	}{
		{"18.0", 180000, "18.0", ""},
		{"later major", 190002, "19.2 (Debian 19.2-1)", ""},
		{"17 lacks uuidv7 and virtual columns", 170006, "17.6", "PostgreSQL 18 or later is required, found 17.6"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repository.RequireServerVersion(tt.num, tt.version)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

// A malformed id makes Postgres fail the uuid cast (22P02). The API rejects
// those before any query (middleware.ValidIDs), so a lookup must surface the
// error instead of passing it off as not found.
func TestLookupMalformedIDIsAnError(t *testing.T) {
	db := testutil.StartPostgres(t)
	const bad = "not-a-uuid"

	tests := []struct {
		name   string
		lookup func(ctx context.Context) error
	}{
		{"TeamRepo.GetByID", func(ctx context.Context) error {
			_, err := repository.NewTeamRepo(db).GetByID(ctx, bad)
			return err
		}},
		{"TeamRepo.GetRole", func(ctx context.Context) error {
			_, err := repository.NewTeamRepo(db).GetRole(ctx, bad, bad)
			return err
		}},
		{"CompanyRepo.GetByID", func(ctx context.Context) error {
			_, err := repository.NewCompanyRepo(db).GetByID(ctx, bad)
			return err
		}},
		{"CompanyRepo.Membership", func(ctx context.Context) error {
			_, err := repository.NewCompanyRepo(db).Membership(ctx, bad)
			return err
		}},
		{"FlagsetRepo.GetByID", func(ctx context.Context) error {
			_, err := repository.NewFlagsetRepo(db).GetByID(ctx, bad)
			return err
		}},
		{"FlagRepo.GetByID", func(ctx context.Context) error {
			_, err := repository.NewFlagRepo(db).GetByID(ctx, bad)
			return err
		}},
		{"FlagRepo.TeamID", func(ctx context.Context) error {
			_, err := repository.NewFlagRepo(db).TeamID(ctx, bad)
			return err
		}},
		{"FlagsetRepo.TeamID", func(ctx context.Context) error {
			_, err := repository.NewFlagsetRepo(db).TeamID(ctx, bad)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var pgErr *pgconn.PgError
			require.ErrorAs(t, tt.lookup(t.Context()), &pgErr)
			assert.Equal(t, "22P02", pgErr.Code)
		})
	}
}

// A failed query (here a cancelled context) surfaces its error, never a not
// found or an empty result.
func TestQueryErrors(t *testing.T) {
	db := testutil.StartPostgres(t)
	companies, teams := repository.NewCompanyRepo(db), repository.NewTeamRepo(db)
	flagsets, flags, versions := repository.NewFlagsetRepo(db), repository.NewFlagRepo(db), repository.NewFlagVersionRepo(db)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	id := "00000000-0000-0000-0000-000000000000"
	// errOf and errOf2 keep only the error of a call.
	errOf := func(_ any, err error) error { return err }
	errOf2 := func(_, _ any, err error) error { return err }

	tests := []struct {
		name string
		call func() error
	}{
		{"CompanyRepo.Create", func() error { return errOf(companies.Create(ctx, "x", "")) }},
		{"CompanyRepo.CreateWithAdmin", func() error {
			return errOf2(companies.CreateWithAdmin(ctx, &model.CreateCompanyRequest{DisplayName: "x"}, id, false))
		}},
		{"CompanyRepo.GetByID", func() error { return errOf(companies.GetByID(ctx, id)) }},
		{"CompanyRepo.First", func() error { return errOf(companies.First(ctx)) }},
		{"CompanyRepo.List", func() error { return errOf(companies.List(ctx)) }},
		{"CompanyRepo.Update", func() error { return errOf(companies.Update(ctx, id, nil, nil, nil)) }},
		{"CompanyRepo.Delete", func() error { return companies.Delete(ctx, id) }},
		{"CompanyRepo.ListMembers", func() error { return errOf(companies.ListMembers(ctx, id)) }},
		{"CompanyRepo.SetMember", func() error { return errOf2(companies.SetMember(ctx, id, id, model.CompanyRoleMember)) }},
		{"CompanyRepo.RemoveMember", func() error { return errOf(companies.RemoveMember(ctx, id, id)) }},
		{"CompanyRepo.Membership", func() error { return errOf(companies.Membership(ctx, id)) }},
		{"CompanyRepo.SetRelayProxySecret", func() error { return errOf(companies.SetRelayProxySecret(ctx, id, "s", 0)) }},
		{"CompanyRepo.RevokePreviousRelayProxySecret", func() error {
			return companies.RevokePreviousRelayProxySecret(ctx, id)
		}},
		{"CompanyRepo.GetRelayProxySecret", func() error { return errOf(companies.GetRelayProxySecret(ctx, id)) }},
		{"CompanyRepo.IDByRelayProxySecret", func() error { return errOf(companies.IDByRelayProxySecret(ctx, "s")) }},
		{"TeamRepo.Create", func() error { return errOf(teams.Create(ctx, id, "x", "")) }},
		{"TeamRepo.GetByID", func() error { return errOf(teams.GetByID(ctx, id)) }},
		{"TeamRepo.List", func() error { return errOf(teams.List(ctx, id, false)) }},
		{"TeamRepo.Update", func() error { return errOf(teams.Update(ctx, id, nil, nil)) }},
		{"TeamRepo.GetRole", func() error { return errOf(teams.GetRole(ctx, id, id)) }},
		{"TeamRepo.ListMembers", func() error { return errOf(teams.ListMembers(ctx, id)) }},
		{"TeamRepo.SetMember", func() error { return errOf2(teams.SetMember(ctx, id, id, model.RoleViewer)) }},
		{"TeamRepo.CreateWithAdmin", func() error { return errOf2(teams.CreateWithAdmin(ctx, id, "x", "", id)) }},
		{"TeamRepo.Memberships", func() error { return errOf(teams.Memberships(ctx, id)) }},
		{"FlagsetRepo.GetByID", func() error { return errOf(flagsets.GetByID(ctx, id)) }},
		{"FlagsetRepo.ListByTeam", func() error { return errOf(flagsets.ListByTeam(ctx, id)) }},
		{"FlagsetRepo.SoftDelete", func() error { return flagsets.SoftDelete(ctx, id) }},
		{"FlagsetRepo.InsertAPIKey", func() error { return errOf(flagsets.InsertAPIKey(ctx, id, "ci", "k", id)) }},
		{"FlagsetRepo.ListAPIKeys", func() error { return errOf(flagsets.ListAPIKeys(ctx, id)) }},
		{"FlagsetRepo.ListForRelayProxy", func() error { return errOf(flagsets.ListForRelayProxy(ctx, id)) }},
		{"FlagsetRepo.FlagsForRelayProxy", func() error { return errOf(flagsets.FlagsForRelayProxy(ctx, id, id)) }},
		{"FlagsetRepo.GetNotifiers", func() error { return errOf(flagsets.GetNotifiers(ctx, id)) }},
		{"FlagsetRepo.UpdateNotifiers", func() error { return flagsets.UpdateNotifiers(ctx, id, []model.Notifier{}) }},
		{"FlagsetRepo.GetExporters", func() error { return errOf(flagsets.GetExporters(ctx, id)) }},
		{"FlagsetRepo.UpdateExporters", func() error { return flagsets.UpdateExporters(ctx, id, []model.Exporter{}) }},
		{"FlagRepo.GetByID", func() error { return errOf(flags.GetByID(ctx, id)) }},
		{"FlagRepo.ListByFlagset", func() error { return errOf2(flags.ListByFlagset(ctx, id, model.FlagFilters{})) }},
		{"FlagRepo.ListByTeam", func() error { return errOf2(flags.ListByTeam(ctx, id, model.TeamFlagFilters{})) }},
		{"FlagRepo.ListTeamOwners", func() error { return errOf(flags.ListTeamOwners(ctx, id)) }},
		{"FlagRepo.ListTeamTags", func() error { return errOf(flags.ListTeamTags(ctx, id)) }},
		{"FlagRepo.SoftDelete", func() error { return flags.SoftDelete(ctx, nil, id) }},
		{"FlagRepo.SetDisabled", func() error { return flags.SetDisabled(ctx, nil, id, true, nil) }},
		{"FlagRepo.TeamID", func() error { return errOf(flags.TeamID(ctx, id)) }},
		{"FlagVersionRepo.GetByFlagAndNumber", func() error { return errOf(versions.GetByFlagAndNumber(ctx, id, 1)) }},
		{"FlagVersionRepo.ListByFlag", func() error { return errOf2(versions.ListByFlag(ctx, id, 10, 0)) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.call(), context.Canceled)
		})
	}
}
