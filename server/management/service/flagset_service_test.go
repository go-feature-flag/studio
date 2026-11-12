package service_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFlagsetService(db *repository.DB) *service.FlagsetService {
	return service.NewFlagsetService(repository.NewFlagsetRepo(db), repository.NewAuditRepo(db))
}

func seedTeamForFlagset(t *testing.T, db *repository.DB) *model.Team {
	t.Helper()
	return testutil.SeedTeam(t, db, testutil.SeedCompany(t, db, "Acme").ID, "Platform")
}

func TestFlagsetServiceCRUD(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	ctx := t.Context()
	team := seedTeamForFlagset(t, db)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)

	created, err := svc.Create(ctx, actor.ID, team.ID, &model.CreateFlagsetRequest{Name: " default "})
	require.NoError(t, err)
	assert.Equal(t, "default", created.Name, "name is trimmed")
	assert.Equal(t, team.ID, created.TeamID)
	assert.Equal(t, 1, created.APIKeyCount, "a default key is provisioned")
	assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetFlagset))
	assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetAPIKey))
	keys, err := svc.ListAPIKeys(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, "default", keys[0].Label)

	t.Run("duplicate name -> conflict", func(t *testing.T) {
		_, err := svc.Create(ctx, actor.ID, team.ID, &model.CreateFlagsetRequest{Name: "default"})
		assert.ErrorIs(t, err, service.ErrConflict)
	})

	t.Run("get and list", func(t *testing.T) {
		got, err := svc.Get(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, created.ID, got.ID)
		teamID, err := svc.TeamID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, team.ID, teamID)
		_, err = svc.TeamID(ctx, "00000000-0000-0000-0000-000000000000")
		assert.ErrorIs(t, err, service.ErrNotFound)
		list, err := svc.ListByTeam(ctx, team.ID)
		require.NoError(t, err)
		assert.Len(t, list, 1)
	})

	t.Run("update with audit", func(t *testing.T) {
		fs, err := svc.Update(ctx, actor.ID, created.ID, &model.UpdateFlagsetRequest{
			Description:                     new("updated"),
			EvaluationContextEnrichment:     json.RawMessage(`null`),
			DefaultTestingEvaluationContext: json.RawMessage(`{"targetingKey":"k"}`),
		})
		require.NoError(t, err)
		assert.Equal(t, "updated", fs.Description)
		assert.JSONEq(t, `{"targetingKey":"k"}`, string(fs.DefaultTestingEvaluationContext))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetFlagset))
	})

	t.Run("relay proxy settings default to the relay proxy's, then update", func(t *testing.T) {
		assert.Equal(t, model.RelayProxySettings{PollingInterval: 60000}, created.RelayProxySettings)
		req := &model.UpdateFlagsetRequest{
			PollingInterval: new(5000), StartWithRetrieverError: new(true), EnablePollingJitter: new(true),
			DisableNotifierOnInit: new(true), Environment: new(" production "),
		}
		fs, err := svc.Update(ctx, actor.ID, created.ID, req)
		require.NoError(t, err)
		assert.Equal(t, model.RelayProxySettings{
			PollingInterval: 5000, StartWithRetrieverError: true, EnablePollingJitter: true, DisableNotifierOnInit: true,
			Environment: "production",
		}, fs.RelayProxySettings, "environment is trimmed")
		assert.Equal(t, 2, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetFlagset))
		// Same values: no-op, no audit entry.
		_, err = svc.Update(ctx, actor.ID, created.ID, req)
		require.NoError(t, err)
		assert.Equal(t, 2, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetFlagset))
		// Empty text unsets the option.
		fs, err = svc.Update(ctx, actor.ID, created.ID, &model.UpdateFlagsetRequest{Environment: new("")})
		require.NoError(t, err)
		assert.Empty(t, fs.Environment)
		assert.True(t, fs.EnablePollingJitter, "absent options are preserved")
	})

	t.Run("update missing -> not found", func(t *testing.T) {
		_, err := svc.Update(ctx, actor.ID, "00000000-0000-0000-0000-000000000000",
			&model.UpdateFlagsetRequest{Description: new("x")})
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("delete with audit", func(t *testing.T) {
		require.NoError(t, svc.Delete(ctx, actor.ID, created.ID))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionDelete, model.AuditTargetFlagset))
		_, err := svc.Get(ctx, created.ID)
		assert.ErrorIs(t, err, service.ErrNotFound)
		assert.ErrorIs(t, svc.Delete(ctx, actor.ID, created.ID), service.ErrNotFound)
	})
}

func TestFlagsetServiceValidation(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	team := seedTeamForFlagset(t, db)
	fs := testutil.SeedFlagset(t, db, team.ID, "prod")

	createTests := []struct {
		name       string
		req        model.CreateFlagsetRequest
		wantFields []string
	}{
		{"empty name", model.CreateFlagsetRequest{}, []string{"name"}},
		{"non-object evaluation context", model.CreateFlagsetRequest{
			Name: "ctx", EvaluationContextEnrichment: json.RawMessage(`["a"]`),
		}, []string{"evaluationContextEnrichment"}},
		{"every problem at once", model.CreateFlagsetRequest{
			EvaluationContextEnrichment:     json.RawMessage(`42`),
			DefaultTestingEvaluationContext: json.RawMessage(`{`),
		}, []string{"name", "evaluationContextEnrichment", "defaultTestingEvaluationContext"}},
	}
	for _, tt := range createTests {
		t.Run("create: "+tt.name, func(t *testing.T) {
			_, err := svc.Create(t.Context(), "", team.ID, &tt.req)
			assert.Equal(t, tt.wantFields, validationFields(t, err))
		})
	}

	updateTests := []struct {
		name       string
		req        model.UpdateFlagsetRequest
		wantFields []string
	}{
		{"blank name", model.UpdateFlagsetRequest{Name: new("  ")}, []string{"name"}},
		{"string evaluation context", model.UpdateFlagsetRequest{
			DefaultTestingEvaluationContext: json.RawMessage(`"x"`),
		}, []string{"defaultTestingEvaluationContext"}},
		{"polling interval below 1s", model.UpdateFlagsetRequest{PollingInterval: new(999)}, []string{"pollingInterval"}},
		{"negative polling interval", model.UpdateFlagsetRequest{PollingInterval: new(-1)}, []string{"pollingInterval"}},
		{"polling interval over a day", model.UpdateFlagsetRequest{
			PollingInterval: new(model.MaxPollingInterval + 1),
		}, []string{"pollingInterval"}},
		{"control character in environment", model.UpdateFlagsetRequest{Environment: new("prod\nx: y")}, []string{"environment"}},
		{"invalid UTF-8 in environment", model.UpdateFlagsetRequest{Environment: new("prod\xff")}, []string{"environment"}},
		{"environment too long", model.UpdateFlagsetRequest{Environment: new(strings.Repeat("e", 121))}, []string{"environment"}},
		{"every problem at once", model.UpdateFlagsetRequest{
			Name: new(""), PollingInterval: new(0), Environment: new("a\tb"),
		}, []string{"name", "pollingInterval", "environment"}},
	}
	for _, tt := range updateTests {
		t.Run("update: "+tt.name, func(t *testing.T) {
			_, err := svc.Update(t.Context(), "", fs.ID, &tt.req)
			assert.Equal(t, tt.wantFields, validationFields(t, err))
		})
	}
}

func TestFlagsetServiceAPIKeys(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	ctx := t.Context()
	team := seedTeamForFlagset(t, db)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	fs := testutil.SeedFlagset(t, db, team.ID, "default")
	otherFs := testutil.SeedFlagset(t, db, team.ID, "other")

	k, err := svc.CreateAPIKey(ctx, actor.ID, fs.ID, "ci")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(k.APIKey, "goff_"))
	assert.Len(t, k.APIKey, len("goff_")+64)
	assert.Equal(t, "ci", k.Label)
	assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetAPIKey))
	assertLastAudit(t, db, model.AuditTargetAPIKey, k.ID, "", `{"label":"ci"}`)

	t.Run("blank label -> validation error", func(t *testing.T) {
		_, err := svc.CreateAPIKey(ctx, actor.ID, fs.ID, "  ")
		assert.Equal(t, []string{"label"}, validationFields(t, err))
	})

	t.Run("list keys of a missing flagset -> not found", func(t *testing.T) {
		_, err := svc.ListAPIKeys(ctx, "00000000-0000-0000-0000-000000000000")
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("missing or deleted flagset -> not found", func(t *testing.T) {
		_, err := svc.CreateAPIKey(ctx, actor.ID, "00000000-0000-0000-0000-000000000000", "x")
		assert.ErrorIs(t, err, service.ErrNotFound)
		gone := testutil.SeedFlagset(t, db, team.ID, "gone")
		require.NoError(t, svc.Delete(ctx, actor.ID, gone.ID))
		_, err = svc.CreateAPIKey(ctx, actor.ID, gone.ID, "x")
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("key of another flagset -> not found", func(t *testing.T) {
		assert.ErrorIs(t, svc.DeleteAPIKey(ctx, actor.ID, otherFs.ID, k.ID), service.ErrNotFound)
	})

	t.Run("delete with audit", func(t *testing.T) {
		require.NoError(t, svc.DeleteAPIKey(ctx, actor.ID, fs.ID, k.ID))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionDelete, model.AuditTargetAPIKey))
		assertLastAudit(t, db, model.AuditTargetAPIKey, k.ID, `{"label":"ci"}`, "")
		keys, err := svc.ListAPIKeys(ctx, fs.ID)
		require.NoError(t, err)
		assert.Empty(t, keys)
		assert.ErrorIs(t, svc.DeleteAPIKey(ctx, actor.ID, fs.ID, k.ID), service.ErrNotFound)
	})

	t.Run("delete on missing flagset -> not found", func(t *testing.T) {
		err := svc.DeleteAPIKey(ctx, actor.ID, "00000000-0000-0000-0000-000000000000", k.ID)
		assert.ErrorIs(t, err, service.ErrNotFound)
	})
}

func TestFlagsetServiceQueryErrors(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	id := "00000000-0000-0000-0000-000000000000"

	_, err := svc.Create(ctx, id, id, &model.CreateFlagsetRequest{Name: "x"})
	assert.ErrorIs(t, err, context.Canceled)
	_, err = svc.Update(ctx, id, id, &model.UpdateFlagsetRequest{})
	assert.ErrorIs(t, err, context.Canceled)
	assert.ErrorIs(t, svc.Delete(ctx, id, id), context.Canceled)
	_, err = svc.CreateAPIKey(ctx, id, id, "x")
	assert.ErrorIs(t, err, context.Canceled)
	assert.ErrorIs(t, svc.DeleteAPIKey(ctx, id, id, id), context.Canceled)
}

func TestFlagsetServiceRelayProxyConfig(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	ctx := t.Context()
	team := seedTeamForFlagset(t, db)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	fs, err := svc.Create(ctx, actor.ID, team.ID, &model.CreateFlagsetRequest{Name: "prod"})
	require.NoError(t, err)
	keys, err := svc.ListAPIKeys(ctx, fs.ID)
	require.NoError(t, err)
	require.Len(t, keys, 1)

	t.Run("renders the company's flagsets on Studio's database", func(t *testing.T) {
		out, err := svc.RelayProxyConfig(ctx, team.CompanyID)
		require.NoError(t, err)
		cfg := db.Pool.Config().ConnConfig
		assert.Contains(t, out, `- name: "`+fs.ID+`"`+"\n    pollingInterval: 60000\n")
		assert.Contains(t, out, `- "`+keys[0].APIKey+`"`)
		assert.Contains(t, out, fmt.Sprintf("@%s:%d/%s", cfg.Host, cfg.Port, cfg.Database))
	})

	t.Run("unknown company -> not found", func(t *testing.T) {
		_, err := svc.RelayProxyConfig(ctx, "00000000-0000-0000-0000-000000000000")
		assert.ErrorIs(t, err, service.ErrNotFound)
	})
}

func TestFlagsetServiceNotifiers(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	ctx := t.Context()
	team := seedTeamForFlagset(t, db)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	fs, err := svc.Create(ctx, actor.ID, team.ID, &model.CreateFlagsetRequest{Name: "prod"})
	require.NoError(t, err)
	_, err = svc.CreateAPIKey(ctx, actor.ID, fs.ID, "relay")
	require.NoError(t, err)
	missing := "00000000-0000-0000-0000-000000000000"

	got, err := svc.ListNotifiers(ctx, fs.ID)
	require.NoError(t, err)
	assert.Empty(t, got, "a new flagset has no notifiers")

	ns := []model.Notifier{
		{Name: " #flags ", Kind: model.NotifierSlack, Enabled: true, WebhookURL: "https://hooks.slack.com/x"},
		{
			Name: "Audit", Kind: model.NotifierWebhook, EndpointURL: "https://audit.example/goff",
			Secret: "top-secret", Headers: map[string]string{"Authorization": "Bearer t"},
		},
	}
	tests := []struct {
		name       string
		id         string
		notifiers  []model.Notifier
		wantErr    error
		wantFields []string
		wantAudits int
	}{
		{name: "invalid list is rejected", id: fs.ID, notifiers: []model.Notifier{{Name: "x", Kind: "log"}},
			wantFields: []string{"notifiers[0].kind"}},
		{name: "missing flagset", id: missing, notifiers: ns, wantErr: service.ErrNotFound},
		{name: "replace stores and audits", id: fs.ID, notifiers: ns, wantAudits: 1},
		{name: "same list is a no-op", id: fs.ID, notifiers: ns, wantAudits: 1},
		{name: "nil clears", id: fs.ID, notifiers: nil, wantAudits: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ReplaceNotifiers(ctx, actor.ID, tt.id, tt.notifiers)
			switch {
			case tt.wantFields != nil:
				assert.Equal(t, tt.wantFields, validationFields(t, err))
			case tt.wantErr != nil:
				assert.ErrorIs(t, err, tt.wantErr)
			default:
				require.NoError(t, err)
				stored, err := svc.ListNotifiers(ctx, tt.id)
				require.NoError(t, err)
				if tt.notifiers == nil {
					assert.Empty(t, stored)
				} else {
					assert.Equal(t, "#flags", stored[0].Name, "name is trimmed")
					assert.Equal(t, ns[1], stored[1])
				}
				assert.Equal(t, tt.wantAudits, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetFlagset))
			}
		})
	}

	t.Run("audit and relay proxy config", func(t *testing.T) {
		_, err := svc.ReplaceNotifiers(ctx, actor.ID, fs.ID, ns)
		require.NoError(t, err)
		var after string
		require.NoError(t, db.Pool.QueryRow(ctx,
			`SELECT after::text FROM audit_log WHERE target_type = 'flagset' ORDER BY occurred_at DESC, id DESC LIMIT 1`).Scan(&after))
		assert.Contains(t, after, `"name": "Audit"`)
		assert.NotContains(t, after, "top-secret", "secrets stay out of the audit log")
		assert.NotContains(t, after, "audit.example", "URLs stay out of the audit log")

		cfg, err := svc.RelayProxyConfig(ctx, team.CompanyID)
		require.NoError(t, err)
		assert.Contains(t, cfg, `webhookUrl: "https://hooks.slack.com/x"`)
		assert.NotContains(t, cfg, "audit.example", "a disabled notifier is left out")
	})

	t.Run("list missing flagset", func(t *testing.T) {
		_, err := svc.ListNotifiers(ctx, missing)
		assert.ErrorIs(t, err, service.ErrNotFound)
	})
}

func TestFlagsetServiceExporters(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newFlagsetService(db)
	ctx := t.Context()
	team := seedTeamForFlagset(t, db)
	actor := testutil.SeedUser(t, db, "actor@acme.com", "Actor", true)
	fs, err := svc.Create(ctx, actor.ID, team.ID, &model.CreateFlagsetRequest{Name: "prod"})
	require.NoError(t, err)
	_, err = svc.CreateAPIKey(ctx, actor.ID, fs.ID, "relay")
	require.NoError(t, err)
	missing := "00000000-0000-0000-0000-000000000000"

	got, err := svc.ListExporters(ctx, fs.ID)
	require.NoError(t, err)
	assert.Empty(t, got, "a new flagset has no exporters")

	es := []model.Exporter{
		{Name: " Data lake ", Kind: model.ExporterS3, Enabled: true, Bucket: "evaluations", Format: "parquet"},
		{
			Name: "Collector", Kind: model.ExporterWebhook, EndpointURL: "https://collector.example/goff",
			Secret: "top-secret", Headers: map[string]string{"Authorization": "Bearer t"},
		},
	}
	tests := []struct {
		name       string
		id         string
		exporters  []model.Exporter
		wantErr    error
		wantFields []string
		wantAudits int
	}{
		{name: "invalid list is rejected", id: fs.ID, exporters: []model.Exporter{{Name: "x", Kind: model.ExporterS3}},
			wantFields: []string{"exporters[0].bucket"}},
		{name: "missing flagset", id: missing, exporters: es, wantErr: service.ErrNotFound},
		{name: "replace stores and audits", id: fs.ID, exporters: es, wantAudits: 1},
		{name: "same list is a no-op", id: fs.ID, exporters: es, wantAudits: 1},
		{name: "nil clears", id: fs.ID, exporters: nil, wantAudits: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ReplaceExporters(ctx, actor.ID, tt.id, tt.exporters)
			switch {
			case tt.wantFields != nil:
				assert.Equal(t, tt.wantFields, validationFields(t, err))
			case tt.wantErr != nil:
				assert.ErrorIs(t, err, tt.wantErr)
			default:
				require.NoError(t, err)
				stored, err := svc.ListExporters(ctx, tt.id)
				require.NoError(t, err)
				if tt.exporters == nil {
					assert.Empty(t, stored)
				} else {
					assert.Equal(t, "Data lake", stored[0].Name, "name is trimmed")
					assert.Equal(t, es[1], stored[1])
				}
				assert.Equal(t, tt.wantAudits, auditCount(t, db, model.AuditActionUpdate, model.AuditTargetFlagset))
			}
		})
	}

	t.Run("audit and relay proxy config", func(t *testing.T) {
		_, err := svc.ReplaceExporters(ctx, actor.ID, fs.ID, es)
		require.NoError(t, err)
		var after string
		require.NoError(t, db.Pool.QueryRow(ctx,
			`SELECT after::text FROM audit_log WHERE target_type = 'flagset' ORDER BY occurred_at DESC, id DESC LIMIT 1`).Scan(&after))
		assert.Contains(t, after, `"name": "Collector"`)
		assert.NotContains(t, after, "top-secret")
		assert.NotContains(t, after, "collector.example")
		assert.NotContains(t, after, "evaluations", "only names, kinds and states are audited")

		cfg, err := svc.RelayProxyConfig(ctx, team.CompanyID)
		require.NoError(t, err)
		assert.Contains(t, cfg, `bucket: "evaluations"`)
		assert.NotContains(t, cfg, "collector.example", "a disabled exporter is left out")
	})

	t.Run("list missing flagset", func(t *testing.T) {
		_, err := svc.ListExporters(ctx, missing)
		assert.ErrorIs(t, err, service.ErrNotFound)
	})
}
