package handler

import (
	"net/http"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlagsetHandler(t *testing.T) {
	s := newStack(t)
	h := NewFlagsetHandler(s.flagsetSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	team := testutil.SeedTeam(t, s.db, co.ID, "Platform")

	t.Run("Create success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"name":"prod"}`)
		params(c, "teamId", team.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Create(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "prod", dataMap(t, decodeResp(t, rec).Data)["name"])
	})

	t.Run("ListByTeam", func(t *testing.T) {
		listed := testutil.SeedTeam(t, s.db, co.ID, "Listed")
		fs := testutil.SeedFlagset(t, s.db, listed.ID, "only")
		testutil.SeedFlagset(t, s.db, team.ID, "elsewhere")
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "teamId", listed.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.ListByTeam(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, []string{fs.ID}, ids(t, decodeResp(t, rec).Data, "id"))
	})

	t.Run("Create with a taken name -> 409", func(t *testing.T) {
		testutil.SeedFlagset(t, s.db, team.ID, "taken")
		c, rec := reqCtx(http.MethodPost, `{"name":"taken"}`)
		params(c, "teamId", team.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Create(c))
		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Equal(t, "flagset name already used in this team", decodeResp(t, rec).Message)
	})

	t.Run("Get success", func(t *testing.T) {
		fs := testutil.SeedFlagset(t, s.db, team.ID, "staging")
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "id", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Get(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "staging", dataMap(t, decodeResp(t, rec).Data)["name"])
	})

	t.Run("Update success", func(t *testing.T) {
		fs := testutil.SeedFlagset(t, s.db, team.ID, "qa")
		c, rec := reqCtx(http.MethodPatch, `{"name":"qa2"}`)
		params(c, "id", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Update(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "qa2", dataMap(t, decodeResp(t, rec).Data)["name"])
	})

	t.Run("Delete success", func(t *testing.T) {
		fs := testutil.SeedFlagset(t, s.db, team.ID, "doomed")
		c, rec := reqCtx(http.MethodDelete, "")
		params(c, "id", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Delete(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	onMissing := []string{"id", missingUUID}
	runErrorCases(t, actor.ID, []errorCase{
		{name: "Create empty name", call: h.Create, params: []string{"teamId", team.ID}, body: `{"name":""}`,
			wantStatus: http.StatusBadRequest, wantFields: []string{"name"}},
		{name: "Create bad body", call: h.Create, params: []string{"teamId", team.ID}, body: `{`,
			wantStatus: http.StatusBadRequest},
		{name: "Get not found", call: h.Get, params: onMissing, wantStatus: http.StatusNotFound},
		{name: "Update not found", call: h.Update, params: onMissing, body: `{"name":"x"}`, wantStatus: http.StatusNotFound},
		{name: "Update bad body", call: h.Update, params: onMissing, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "Delete not found", call: h.Delete, params: onMissing, wantStatus: http.StatusNotFound},
		{name: "ReplaceNotifiers without the list", call: h.ReplaceNotifiers, params: onMissing, body: `{}`,
			wantStatus: http.StatusBadRequest, wantFields: []string{"notifiers"}},
		{name: "ReplaceNotifiers with a null list", call: h.ReplaceNotifiers, params: onMissing, body: `{"notifiers":null}`,
			wantStatus: http.StatusBadRequest, wantFields: []string{"notifiers"}},
	})
}

func TestFlagsetHandlerAPIKeys(t *testing.T) {
	s := newStack(t)
	h := NewFlagsetHandler(s.flagsetSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	team := testutil.SeedTeam(t, s.db, co.ID, "Platform")
	fs := testutil.SeedFlagset(t, s.db, team.ID, "prod")

	t.Run("CreateAPIKey success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"label":"ci"}`)
		params(c, "id", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.CreateAPIKey(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		data := dataMap(t, decodeResp(t, rec).Data)
		assert.Equal(t, "ci", data["label"])
		assert.NotEmpty(t, data["id"])
	})

	t.Run("ListAPIKeys", func(t *testing.T) {
		listed := testutil.SeedFlagset(t, s.db, team.ID, "listed")
		key, err := s.flagsetSvc.CreateAPIKey(t.Context(), model.UserActor(actor.ID), listed.ID, "ci")
		require.NoError(t, err)
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "id", listed.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.ListAPIKeys(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, []string{key.ID}, ids(t, decodeResp(t, rec).Data, "id"))
	})

	t.Run("DeleteAPIKey success", func(t *testing.T) {
		key, err := s.flagsetSvc.CreateAPIKey(t.Context(), model.UserActor(actor.ID), fs.ID, "to-revoke")
		require.NoError(t, err)
		c, rec := reqCtx(http.MethodDelete, "")
		params(c, "id", fs.ID, "keyId", key.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.DeleteAPIKey(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("DeleteAPIKey of another flagset -> 404", func(t *testing.T) {
		other := testutil.SeedFlagset(t, s.db, team.ID, "other")
		key, err := s.flagsetSvc.CreateAPIKey(t.Context(), model.UserActor(actor.ID), other.ID, "theirs")
		require.NoError(t, err)
		c, rec := reqCtx(http.MethodDelete, "")
		params(c, "id", fs.ID, "keyId", key.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.DeleteAPIKey(c))
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	runErrorCases(t, actor.ID, []errorCase{
		{name: "CreateAPIKey flagset not found", call: h.CreateAPIKey, params: []string{"id", missingUUID},
			body: `{"label":"x"}`, wantStatus: http.StatusNotFound},
		{name: "CreateAPIKey bad body", call: h.CreateAPIKey, params: []string{"id", fs.ID}, body: `{`,
			wantStatus: http.StatusBadRequest},
		// FlagsetService.DeleteAPIKey translates repository.ErrNotFound into
		// service.ErrNotFound, so deleting an unknown key returns 404.
		{name: "DeleteAPIKey unknown key", call: h.DeleteAPIKey, params: []string{"id", fs.ID, "keyId", missingUUID},
			wantStatus: http.StatusNotFound},
	})
}

func TestFlagsetHandlerExporters(t *testing.T) {
	s := newStack(t)
	h := NewFlagsetHandler(s.flagsetSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	fs := testutil.SeedFlagset(t, s.db, testutil.SeedTeam(t, s.db, co.ID, "Platform").ID, "prod")

	tests := []struct {
		name       string
		method     string
		id         string
		body       string
		wantStatus int
		wantNames  []string
		wantField  string
	}{
		{"replace", http.MethodPut, fs.ID,
			`{"exporters":[{"name":"lake","kind":"s3","enabled":true,"bucket":"evaluations"}]}`,
			http.StatusOK, []string{"lake"}, ""},
		// None of these clears the list: the next case still lists "lake".
		{"replace without the list", http.MethodPut, fs.ID, `{}`, http.StatusBadRequest, nil, "exporters"},
		{"replace with a null list", http.MethodPut, fs.ID, `{"exporters":null}`, http.StatusBadRequest, nil, "exporters"},
		{"replace with a misspelled key", http.MethodPut, fs.ID, `{"exporter":[]}`, http.StatusBadRequest, nil, "exporters"},
		{"list", http.MethodGet, fs.ID, "", http.StatusOK, []string{"lake"}, ""},
		{"replace with an empty list clears it", http.MethodPut, fs.ID, `{"exporters":[]}`, http.StatusOK, []string{}, ""},
		{"list once cleared", http.MethodGet, fs.ID, "", http.StatusOK, []string{}, ""},
		{"replace with an invalid exporter", http.MethodPut, fs.ID, `{"exporters":[{"name":"lake","kind":"s3"}]}`,
			http.StatusBadRequest, nil, "exporters[0].bucket"},
		{"replace with a bad body", http.MethodPut, fs.ID, `{`, http.StatusBadRequest, nil, ""},
		{"replace on an unknown flagset", http.MethodPut, missingUUID, `{"exporters":[]}`, http.StatusNotFound, nil, ""},
		{"list an unknown flagset", http.MethodGet, missingUUID, "", http.StatusNotFound, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec := reqCtx(tt.method, tt.body)
			params(c, "id", tt.id)
			withClaims(c, actor.ID, true)
			if tt.method == http.MethodGet {
				require.NoError(t, h.ListExporters(c))
			} else {
				require.NoError(t, h.ReplaceExporters(c))
			}
			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantNames != nil {
				assert.Equal(t, tt.wantNames, ids(t, decodeResp(t, rec).Data, "name"))
			}
			if tt.wantField != "" {
				assert.Contains(t, decodeResp(t, rec).Errors, tt.wantField)
			}
		})
	}
}
