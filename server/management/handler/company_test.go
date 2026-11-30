package handler

import (
	"net/http"
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompanyHandler(t *testing.T) {
	s := newStack(t)
	h := NewCompanyHandler(s.companySvc, s.teamSvc)
	admin := testutil.SeedUser(t, s.db, "admin@acme.com", "Admin", true)

	testutil.SeedUser(t, s.db, "founder@acme.com", "Founder", false)
	t.Run("Create success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"displayName":"Acme","adminEmail":"founder@acme.com"}`)
		withClaims(c, admin.ID, true)
		require.NoError(t, h.Create(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		resp := decodeResp(t, rec)
		assert.Equal(t, "Acme", dataMap(t, resp.Data)["displayName"])
	})

	t.Run("List as super admin", func(t *testing.T) {
		testutil.SeedCompany(t, s.db, "Beta")
		c, rec := reqCtx(http.MethodGet, "")
		withClaims(c, admin.ID, true)
		require.NoError(t, h.List(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("Get success", func(t *testing.T) {
		co := testutil.SeedCompany(t, s.db, "Gamma")
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "companyId", co.ID)
		withClaims(c, admin.ID, true)
		require.NoError(t, h.Get(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "Gamma", dataMap(t, decodeResp(t, rec).Data)["displayName"])
	})

	t.Run("Update success", func(t *testing.T) {
		co := testutil.SeedCompany(t, s.db, "Delta")
		c, rec := reqCtx(http.MethodPatch, `{"displayName":"Delta Inc"}`)
		params(c, "companyId", co.ID)
		withClaims(c, admin.ID, true)
		require.NoError(t, h.Update(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "Delta Inc", dataMap(t, decodeResp(t, rec).Data)["displayName"])
	})

	t.Run("Delete success", func(t *testing.T) {
		co := testutil.SeedCompany(t, s.db, "Epsilon")
		c, rec := reqCtx(http.MethodDelete, "")
		params(c, "companyId", co.ID)
		withClaims(c, admin.ID, true)
		require.NoError(t, h.Delete(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	onMissing := []string{"companyId", missingUUID}
	runErrorCases(t, admin.ID, []errorCase{
		{name: "Create bad body", call: h.Create, body: `{not json`, wantStatus: http.StatusBadRequest},
		{name: "Create empty name and admin", call: h.Create, body: `{"displayName":""}`,
			wantStatus: http.StatusBadRequest, wantFields: []string{"displayName", "adminEmail"}},
		{name: "Get not found", call: h.Get, params: onMissing, wantStatus: http.StatusNotFound},
		{name: "Update not found", call: h.Update, params: onMissing, body: `{"displayName":"X"}`,
			wantStatus: http.StatusNotFound},
		{name: "Update bad body", call: h.Update, params: onMissing, body: `{bad`, wantStatus: http.StatusBadRequest},
		{name: "Delete not found", call: h.Delete, params: onMissing, wantStatus: http.StatusNotFound},
	})
}

func TestCompanyHandlerMembers(t *testing.T) {
	s := newStack(t)
	h := NewCompanyHandler(s.companySvc, s.teamSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	member := testutil.SeedUser(t, s.db, "member@acme.com", "Member", false)
	// owner is another admin, so removing member never trips the last-admin guard.
	owner := testutil.SeedUser(t, s.db, "owner@acme.com", "Owner", false)
	testutil.SetCompanyMember(t, s.db, co.ID, owner.ID, model.CompanyRoleAdmin)

	t.Run("AddMember success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"email":"member@acme.com","role":"member"}`)
		params(c, "companyId", co.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.AddMember(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, member.ID, dataMap(t, decodeResp(t, rec).Data)["userId"])
	})

	t.Run("AddMember existing member -> 200", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"email":"member@acme.com","role":"member"}`)
		params(c, "companyId", co.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.AddMember(c))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, member.ID, dataMap(t, decodeResp(t, rec).Data)["userId"])
	})

	inCompany := []string{"companyId", co.ID}
	runErrorCases(t, actor.ID, []errorCase{
		{name: "AddMember invalid role", call: h.AddMember, params: inCompany,
			body: `{"email":"member@acme.com","role":"wizard"}`, wantStatus: http.StatusBadRequest},
		{name: "AddMember unknown email", call: h.AddMember, params: inCompany,
			body: `{"email":"ghost@acme.com","role":"member"}`, wantStatus: http.StatusNotFound},
		{name: "AddMember bad body", call: h.AddMember, params: inCompany, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "UpdateMember invalid role", call: h.UpdateMember, params: []string{"companyId", co.ID, "uid", member.ID},
			body: `{"role":"nope"}`, wantStatus: http.StatusBadRequest},
		// CompanyService.RemoveMember translates repository.ErrNotFound into
		// service.ErrNotFound, so removing a non-member returns 404.
		{name: "RemoveMember not a member", call: h.RemoveMember, params: []string{"companyId", co.ID, "uid", missingUUID},
			wantStatus: http.StatusNotFound},
	})

	t.Run("ListMembers success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "companyId", co.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.ListMembers(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("UpdateMember success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPatch, `{"role":"admin"}`)
		params(c, "companyId", co.ID, "uid", member.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.UpdateMember(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("RemoveMember success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodDelete, "")
		params(c, "companyId", co.ID, "uid", member.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.RemoveMember(c))
		assert.Equal(t, http.StatusNoContent, rec.Code)
	})

	t.Run("demote or remove the last admin -> 409", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPatch, `{"role":"member"}`)
		params(c, "companyId", co.ID, "uid", owner.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.UpdateMember(c))
		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Equal(t, "company must keep at least one admin", decodeResp(t, rec).Message)

		c, rec = reqCtx(http.MethodDelete, "")
		params(c, "companyId", co.ID, "uid", owner.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.RemoveMember(c))
		assert.Equal(t, http.StatusConflict, rec.Code)
	})
}

func TestCompanyHandlerTeams(t *testing.T) {
	s := newStack(t)
	h := NewCompanyHandler(s.companySvc, s.teamSvc)
	actor := testutil.SeedUser(t, s.db, "actor@acme.com", "Actor", true)
	co := testutil.SeedCompany(t, s.db, "Acme")
	teamAdmin := testutil.SeedUser(t, s.db, "ta@acme.com", "TA", false)
	testutil.SetCompanyMember(t, s.db, co.ID, teamAdmin.ID, model.CompanyRoleAdmin)

	t.Run("CreateTeam success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodPost, `{"name":"Platform","adminEmail":"ta@acme.com"}`)
		params(c, "companyId", co.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.CreateTeam(c))
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "Platform", dataMap(t, decodeResp(t, rec).Data)["name"])
	})

	t.Run("ListTeams success", func(t *testing.T) {
		c, rec := reqCtx(http.MethodGet, "")
		params(c, "companyId", co.ID)
		withClaims(c, actor.ID, true)
		require.NoError(t, h.ListTeams(c))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	testutil.SeedUser(t, s.db, "outsider@x.com", "Out", false)
	runErrorCases(t, actor.ID, []errorCase{
		{name: "CreateTeam missing admin", call: h.CreateTeam, params: []string{"companyId", co.ID},
			body: `{"name":"NoAdmin"}`, wantStatus: http.StatusBadRequest},
		{name: "CreateTeam admin not in company", call: h.CreateTeam, params: []string{"companyId", co.ID},
			body: `{"name":"T","adminEmail":"outsider@x.com"}`, wantStatus: http.StatusNotFound},
	})
}
