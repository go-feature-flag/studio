package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validFlagPayload = `{"name":"my-flag","payload":{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}}`

func TestFlagHandler(t *testing.T) {
	s := newStack(t)
	h := NewFlagHandler(s.flagSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	team := testutil.SeedTeam(t, s.db, co.ID, "Platform")
	fs := testutil.SeedFlagset(t, s.db, team.ID, "prod")

	t.Run("Create success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, validFlagPayload)
		params(c, "flagsetId", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Create(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "my-flag", dataMap(t, decodeResp(t, rec).Data)["name"])
	})

	t.Run("List", func(t *testing.T) {
		c, rec := reqCtxQuery("page=1&pageSize=10&name=my")
		params(c, "flagsetId", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.List(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("List non-integer page/pageSize -> 400", func(t *testing.T) {
		c, rec := reqCtxQuery("page=abc&pageSize=1.5")
		params(c, "flagsetId", fs.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.List(c))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		errs := decodeResp(t, rec).Errors
		assert.Equal(t, []string{"must be an integer"}, errs["page"])
		assert.Contains(t, errs, "pageSize")
	})

	inFlagset := []string{"flagsetId", fs.ID}
	runErrorCases(t, actor.ID, []errorCase{
		{name: "Create empty name", call: h.Create, params: inFlagset,
			body:       `{"name":"","payload":{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}}`,
			wantStatus: http.StatusBadRequest, wantFields: []string{"name"}},
		{name: "Create invalid payload (1 variation)", call: h.Create, params: inFlagset,
			body:       `{"name":"f","payload":{"variations":{"on":true},"defaultRule":{"variation":"on"}}}`,
			wantStatus: http.StatusBadRequest},
		{name: "Create flagset not found", call: h.Create, params: []string{"flagsetId", missingUUID},
			body: validFlagPayload, wantStatus: http.StatusNotFound},
		{name: "Create bad body", call: h.Create, params: inFlagset, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "List invalid disabled filter", call: h.List, params: inFlagset, query: "disabled=maybe",
			wantStatus: http.StatusBadRequest, wantFields: []string{"disabled"}},
	})
}

// TestFlagHandlerListByTeam: the handler's sort/order defaults, overrides,
// owner filter and rejections, checked on the returned order.
func TestFlagHandlerListByTeam(t *testing.T) {
	s := newStack(t)
	h := NewFlagHandler(s.flagSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	team := testutil.SeedTeam(t, s.db, testutil.SeedCompany(t, s.db, "Acme").ID, "Platform")
	fs := testutil.SeedFlagset(t, s.db, team.ID, "prod")
	// Seeded in this order, so updated (newest first) is c, b, a.
	for _, name := range []string{"a", "b", "c"} {
		testutil.SeedFlag(t, s.db, fs.ID, name, nil, &actor.ID)
	}
	b, _, err := s.flagSvc.List(t.Context(), fs.ID, model.FlagFilters{Name: ptr("b")})
	require.NoError(t, err)
	require.NoError(t, s.flagSvc.SetDisabled(t.Context(), model.UserActor(actor.ID), b[0].ID, true))

	tests := []struct {
		name       string
		query      string
		wantNames  []string
		wantFields []string
		wantMsg    string
	}{
		{name: "default: updated, newest first", query: "", wantNames: []string{"b", "c", "a"}},
		{name: "name defaults to ascending", query: "sort=name", wantNames: []string{"a", "b", "c"}},
		{name: "name descending", query: "sort=name&order=desc", wantNames: []string{"c", "b", "a"}},
		{name: "state: enabled first", query: "sort=state", wantNames: []string{"a", "c", "b"}},
		{name: "unknown sort and order", query: "sort=size&order=up", wantFields: []string{"sort", "order"}},
		{name: "owner by user id", query: "sort=name&owner=" + actor.ID, wantNames: []string{"a", "b", "c"}},
		{name: "unassigned owner", query: "owner=__unassigned__", wantNames: []string{}},
		// The owner filter is a user id: a malformed one is the client's error.
		{name: "malformed owner", query: "owner=Alice", wantMsg: "invalid value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec := reqCtxQuery(tt.query)
			params(c, "teamId", team.ID)
			withClaims(c, actor.ID, true)
			require.NoError(t, h.ListByTeam(c))
			if tt.wantFields != nil || tt.wantMsg != "" {
				assert.Equal(t, http.StatusBadRequest, rec.Code)
				if tt.wantMsg != "" {
					assert.Equal(t, tt.wantMsg, decodeResp(t, rec).Message)
				}
				for _, f := range tt.wantFields {
					assert.Contains(t, decodeResp(t, rec).Errors, f)
				}
				return
			}
			assert.Equal(t, http.StatusOK, rec.Code)
			var page model.PaginatedResponse[model.FlagInstance]
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
			names := make([]string, len(page.Data))
			for i, f := range page.Data {
				names[i] = f.Name
			}
			assert.Equal(t, tt.wantNames, names)
		})
	}
}

func TestFlagHandlerSingle(t *testing.T) {
	s := newStack(t)
	h := NewFlagHandler(s.flagSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	team := testutil.SeedTeam(t, s.db, co.ID, "Platform")
	fs := testutil.SeedFlagset(t, s.db, team.ID, "prod")
	flag := testutil.SeedFlag(t, s.db, fs.ID, "feature-x", json.RawMessage(testutil.DefaultFlagPayload), &actor.ID)

	t.Run("Get success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "id", flag.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Get(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "feature-x", dataMap(t, decodeResp(t, rec).Data)["name"])
	})

	t.Run("Evaluate success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"evaluationContext":{"targetingKey":"user-1"}}`)
		params(c, "id", flag.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Evaluate(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("Update success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPut, `{"payload":{"variations":{"on":true,"off":false},"defaultRule":{"variation":"off"}}}`)
		params(c, "id", flag.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Update(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("Disable success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"disabled":true}`)
		params(c, "id", flag.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Disable(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("Disable without disabled field -> 400, state unchanged", func(t *testing.T) {
		require.NoError(t, s.flagSvc.SetDisabled(t.Context(), model.UserActor(actor.ID), flag.ID, true))
		for _, body := range []string{`{}`, ""} {
			c, rec := reqCtx(http.MethodPost, body)
			params(c, "id", flag.ID)
			withClaims(c, actor.ID, true)
			require.NoError(t, h.Disable(c))
			assert.Equal(t, http.StatusBadRequest, rec.Code, "body %q", body)
			assert.Contains(t, decodeResp(t, rec).Errors, "disabled")
			got, err := s.flagSvc.Get(t.Context(), flag.ID)
			require.NoError(t, err)
			assert.True(t, got.Disabled, "still disabled")
		}
	})

	t.Run("Delete success", func(t *testing.T) {
		victim := testutil.SeedFlag(t, s.db, fs.ID, "to-delete", json.RawMessage(testutil.DefaultFlagPayload), &actor.ID)
		c, rec := reqCtx(http.MethodDelete, "")
		params(c, "id", victim.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.Delete(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	onFlag, onMissing := []string{"id", flag.ID}, []string{"id", missingUUID}
	evaluate := `{"evaluationContext":{"targetingKey":"user-1"}}`
	runErrorCases(t, actor.ID, []errorCase{
		{name: "Get not found", call: h.Get, params: onMissing, wantStatus: http.StatusNotFound},
		{name: "Evaluate not found", call: h.Evaluate, params: onMissing, body: evaluate, wantStatus: http.StatusNotFound},
		{name: "Evaluate bad body", call: h.Evaluate, params: onFlag, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "Update not found", call: h.Update, params: onMissing,
			body:       `{"payload":{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}}`,
			wantStatus: http.StatusNotFound},
		{name: "Update invalid payload", call: h.Update, params: onFlag,
			body:       `{"payload":{"variations":{"on":true},"defaultRule":{"variation":"on"}}}`,
			wantStatus: http.StatusBadRequest},
		{name: "Update bad body", call: h.Update, params: onFlag, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "Disable not found", call: h.Disable, params: onMissing, body: `{"disabled":true}`,
			wantStatus: http.StatusNotFound},
		{name: "Disable bad body", call: h.Disable, params: onFlag, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "Delete not found", call: h.Delete, params: onMissing, wantStatus: http.StatusNotFound},
	})
}
