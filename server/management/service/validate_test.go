package service_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A write that changes nothing leaves no trace: no audit entry, no new flag
// version, no updated_at bump.
func TestNoOpWritesAreNotRecorded(t *testing.T) {
	db := testutil.StartPostgres(t)
	ctx := t.Context()
	teams, companies, flagsets, flags := newTeamService(db), newCompanyService(db), newFlagsetService(db), newFlagService(db)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	fs := flagsetWithTeam(t, db)
	team, err := teams.Get(ctx, fs.TeamID)
	require.NoError(t, err)
	company, err := companies.Get(ctx, team.CompanyID)
	require.NoError(t, err)
	member := testutil.SeedUser(t, db, "m@acme.com", "M", false)
	testutil.SetCompanyMember(t, db, company.ID, member.ID, model.CompanyRoleMember)
	testutil.AddTeamMember(t, db, team.ID, member.ID, model.RoleViewer)

	// State the no-ops below repeat: a flagset setting and a saved flag payload.
	_, err = flagsets.Update(ctx, model.UserActor(actor.ID), fs.ID, &model.UpdateFlagsetRequest{
		EvaluationContextEnrichment: json.RawMessage(`{"a":1,"b":[2]}`),
	})
	require.NoError(t, err)
	flag := testutil.SeedFlag(t, db, fs.ID, "f", nil, &actor.ID)
	saved, err := flags.Update(ctx, model.UserActor(actor.ID), flag.ID, &model.UpdateFlagRequest{Payload: json.RawMessage(testutil.DefaultFlagPayload)})
	require.NoError(t, err)

	tests := []struct {
		name  string
		write func() error
	}{
		{"team: empty body", func() error {
			_, err := teams.Update(ctx, model.UserActor(actor.ID), team.ID, &model.UpdateTeamRequest{})
			return err
		}},
		{"team: same values", func() error {
			_, err := teams.Update(ctx, model.UserActor(actor.ID), team.ID, &model.UpdateTeamRequest{
				Name: new(" " + team.Name + " "), Description: new(team.Description)})
			return err
		}},
		{"team: re-add with the same role", func() error {
			_, _, err := teams.AddMember(ctx, model.UserActor(actor.ID), team.ID, &model.AddMemberRequest{Email: member.Email, Role: model.RoleViewer})
			return err
		}},
		{"team: update to the same role", func() error {
			return teams.UpdateMember(ctx, model.UserActor(actor.ID), team.ID, member.ID, model.RoleViewer)
		}},
		{"company: empty body", func() error {
			_, err := companies.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{})
			return err
		}},
		{"company: same name", func() error {
			_, err := companies.Update(ctx, model.UserActor(actor.ID), company.ID, &model.UpdateCompanyRequest{DisplayName: new(company.DisplayName)})
			return err
		}},
		{"flagset: empty body", func() error {
			_, err := flagsets.Update(ctx, model.UserActor(actor.ID), fs.ID, &model.UpdateFlagsetRequest{})
			return err
		}},
		{"flagset: same JSON, other key order and spacing", func() error {
			_, err := flagsets.Update(ctx, model.UserActor(actor.ID), fs.ID, &model.UpdateFlagsetRequest{
				EvaluationContextEnrichment: json.RawMessage(`{ "b": [2], "a": 1 }`)})
			return err
		}},
		{"flag: byte-identical payload", func() error {
			got, err := flags.Update(ctx, model.UserActor(actor.ID), flag.ID, &model.UpdateFlagRequest{Payload: json.RawMessage(testutil.DefaultFlagPayload)})
			if err == nil {
				assert.Equal(t, saved.CurrentVersion, got.CurrentVersion)
			}
			return err
		}},
		{"flag: enable an enabled flag", func() error { return flags.SetDisabled(ctx, model.UserActor(actor.ID), flag.ID, false) }},
	}
	count := func(q string) int {
		var n int
		require.NoError(t, db.Pool.QueryRow(ctx, q).Scan(&n))
		return n
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			audits, versions := count(`SELECT COUNT(*) FROM audit_log`), count(`SELECT COUNT(*) FROM flag_versions`)
			stamps := count(`SELECT COUNT(DISTINCT updated_at) FROM (SELECT updated_at FROM teams UNION ALL
				SELECT updated_at FROM companies UNION ALL SELECT updated_at FROM flagsets) x`)
			require.NoError(t, tt.write())
			assert.Equal(t, audits, count(`SELECT COUNT(*) FROM audit_log`), "no audit entry")
			assert.Equal(t, versions, count(`SELECT COUNT(*) FROM flag_versions`), "no new version")
			assert.Equal(t, stamps, count(`SELECT COUNT(DISTINCT updated_at) FROM (SELECT updated_at FROM teams UNION ALL
				SELECT updated_at FROM companies UNION ALL SELECT updated_at FROM flagsets) x`), "no updated_at bump")
		})
	}
}

// A database failure (here a cancelled context) is returned as is by every
// service, never turned into a not found, a validation error or, for the relay
// proxy secret, an authentication failure.
func TestServiceQueryErrors(t *testing.T) {
	db := testutil.StartPostgres(t)
	companies, teams, flagsets, flags := newCompanyService(db), newTeamService(db), newFlagsetService(db), newFlagService(db)
	versions, onboarding := newVersionService(db), newOnboardingService(db)
	audits := service.NewAuditService(repository.NewAuditRepo(db), repository.NewCompanyRepo(db))
	mono := service.NewCompanyService(
		repository.NewCompanyRepo(db), repository.NewUserRepo(db), repository.NewAuditRepo(db), true)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	id := "00000000-0000-0000-0000-000000000000"
	payload := json.RawMessage(testutil.DefaultFlagPayload)

	tests := []struct {
		name string
		call func() error
	}{
		{"company: create", func() error {
			_, err := companies.Create(ctx, model.UserActor(id), companyReq("x", "a@x.com"))
			return err
		}},
		{"company: create (mono)", func() error { _, err := mono.Create(ctx, model.UserActor(id), companyReq("x", "a@x.com")); return err }},
		{"company: list", func() error { _, err := companies.List(ctx, id, false); return err }},
		{"company: update", func() error {
			_, err := companies.Update(ctx, model.UserActor(id), id, &model.UpdateCompanyRequest{})
			return err
		}},
		{"company: delete", func() error { return companies.Delete(ctx, model.UserActor(id), id) }},
		{"company: add member", func() error {
			_, _, err := companies.AddMember(ctx, model.UserActor(id), id,
				&model.AddCompanyMemberRequest{Email: "a@x.com", Role: model.CompanyRoleMember})
			return err
		}},
		{"company: update member", func() error { return companies.UpdateMember(ctx, model.UserActor(id), id, id, model.CompanyRoleMember) }},
		{"company: remove member", func() error { return companies.RemoveMember(ctx, model.UserActor(id), id, id) }},
		{"company: role", func() error { _, err := companies.Role(ctx, id, id); return err }},
		{"company: relay proxy secret lookup", func() error {
			_, err := companies.CompanyIDByRelayProxySecret(ctx, "goff_rp_x")
			return err
		}},
		{"company: rotate relay proxy secret", func() error {
			_, err := companies.RotateRelayProxySecret(ctx, model.UserActor(id), id, &model.RotateRelayProxySecretRequest{})
			return err
		}},
		{"team: create", func() error {
			_, err := teams.Create(ctx, model.UserActor(id), id, &model.CreateTeamRequest{Name: "x", AdminEmail: "a@x.com"})
			return err
		}},
		{"team: update", func() error {
			_, err := teams.Update(ctx, model.UserActor(id), id, &model.UpdateTeamRequest{})
			return err
		}},
		{"team: delete", func() error { return teams.Delete(ctx, model.UserActor(id), id) }},
		{"team: addable members", func() error { _, err := teams.AddableMembers(ctx, id); return err }},
		{"team: add member", func() error {
			_, _, err := teams.AddMember(ctx, model.UserActor(id), id, &model.AddMemberRequest{Email: "a@x.com", Role: model.RoleViewer})
			return err
		}},
		{"team: update member", func() error { return teams.UpdateMember(ctx, model.UserActor(id), id, id, model.RoleViewer) }},
		{"team: remove member", func() error { return teams.RemoveMember(ctx, model.UserActor(id), id, id) }},
		{"team: role", func() error { _, err := teams.Role(ctx, id, id); return err }},
		{"flagset: create", func() error {
			_, err := flagsets.Create(ctx, model.UserActor(id), id, &model.CreateFlagsetRequest{Name: "x"})
			return err
		}},
		{"flagset: update", func() error {
			_, err := flagsets.Update(ctx, model.UserActor(id), id, &model.UpdateFlagsetRequest{})
			return err
		}},
		{"flagset: delete", func() error { return flagsets.Delete(ctx, model.UserActor(id), id) }},
		{"flagset: create api key", func() error { _, err := flagsets.CreateAPIKey(ctx, model.UserActor(id), id, "x"); return err }},
		{"flagset: delete api key", func() error { return flagsets.DeleteAPIKey(ctx, model.UserActor(id), id, id) }},
		{"flag: create", func() error {
			_, err := flags.Create(ctx, model.UserActor(id), id, &model.CreateFlagRequest{Name: "f", Payload: payload})
			return err
		}},
		{"flag: update", func() error {
			_, err := flags.Update(ctx, model.UserActor(id), id, &model.UpdateFlagRequest{Payload: payload})
			return err
		}},
		{"flag: set disabled", func() error { return flags.SetDisabled(ctx, model.UserActor(id), id, true) }},
		{"flag: delete", func() error { return flags.Delete(ctx, model.UserActor(id), id) }},
		{"flag: evaluate", func() error { _, err := flags.Evaluate(ctx, id, &model.EvaluateFlagRequest{}); return err }},
		{"flag: team owners", func() error { _, err := flags.ListTeamOwners(ctx, id); return err }},
		{"version: list", func() error { _, _, err := versions.List(ctx, id, 1, 50); return err }},
		{"version: get", func() error { _, err := versions.Get(ctx, id, 1); return err }},
		{"version: rollback", func() error { _, _, err := versions.Rollback(ctx, model.UserActor(id), id, 1, ""); return err }},
		{"onboarding: create company", func() error {
			_, err := onboarding.CreateCompanyForNewUser(ctx, model.UserActor(id), false, &model.CreateCompanyRequest{DisplayName: "X"})
			return err
		}},
		{"audit: membership lookup", func() error {
			_, _, err := audits.List(ctx, id, false, model.AuditFilters{})
			return err
		}},
		{"audit: list", func() error { _, _, err := audits.List(ctx, id, true, model.AuditFilters{}); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, tt.call(), context.Canceled)
		})
	}
}
