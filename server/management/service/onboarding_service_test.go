package service_test

import (
	"testing"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/gofeatureflag/flag-management-system/server/management/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newOnboardingService(db *repository.DB) *service.OnboardingService {
	return service.NewOnboardingService(
		repository.NewCompanyRepo(db),
		repository.NewUserRepo(db),
		repository.NewAuditRepo(db),
		false,
	)
}

func TestOnboardingCreateCompanyForNewUser(t *testing.T) {
	db := testutil.StartPostgres(t)
	svc := newOnboardingService(db)
	companySvc := newCompanyService(db)
	ctx := t.Context()

	t.Run("happy path: user becomes company admin with audit", func(t *testing.T) {
		u := testutil.SeedUser(t, db, "founder@acme.com", "Founder", false)
		c, err := svc.CreateCompanyForNewUser(ctx, model.UserActor(u.ID), false, &model.CreateCompanyRequest{
			DisplayName: "Acme", RelayProxyURL: " https://relay.acme.com ",
		})
		require.NoError(t, err)
		assert.Equal(t, "Acme", c.DisplayName)
		assert.Equal(t, "https://relay.acme.com", c.RelayProxyURL)

		m, err := companySvc.Membership(ctx, u.ID)
		require.NoError(t, err)
		require.NotNil(t, m)
		assert.Equal(t, c.ID, m.CompanyID)
		assert.Equal(t, model.CompanyRoleAdmin, m.Role)
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompany))
		assert.Equal(t, 1, auditCount(t, db, model.AuditActionCreate, model.AuditTargetCompanyMember))
	})

	t.Run("invalid fields -> validation error", func(t *testing.T) {
		u := testutil.SeedUser(t, db, "x@x.com", "X", false)
		tests := []struct {
			name       string
			req        model.CreateCompanyRequest
			wantFields []string
		}{
			{name: "empty display name", req: model.CreateCompanyRequest{}, wantFields: []string{"displayName"}},
			{
				name:       "not an http(s) relay proxy URL",
				req:        model.CreateCompanyRequest{DisplayName: "X", RelayProxyURL: "ftp://relay"},
				wantFields: []string{"relayProxyUrl"},
			},
			{
				name:       "every invalid field at once",
				req:        model.CreateCompanyRequest{RelayProxyURL: "relay.acme.com"},
				wantFields: []string{"displayName", "relayProxyUrl"},
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := svc.CreateCompanyForNewUser(ctx, model.UserActor(u.ID), false, &tt.req)
				assert.Equal(t, tt.wantFields, validationFields(t, err))
			})
		}
	})

	t.Run("unknown user -> not found", func(t *testing.T) {
		_, err := svc.CreateCompanyForNewUser(ctx, model.UserActor("00000000-0000-0000-0000-000000000000"), false,
			&model.CreateCompanyRequest{DisplayName: "X"})
		assert.ErrorIs(t, err, service.ErrNotFound)
	})

	t.Run("user already in a company -> forbidden", func(t *testing.T) {
		company := testutil.SeedCompany(t, db, "Existing")
		u := testutil.SeedUser(t, db, "member@existing.com", "M", false)
		testutil.SetCompanyMember(t, db, company.ID, u.ID, model.CompanyRoleMember)

		_, err := svc.CreateCompanyForNewUser(ctx, model.UserActor(u.ID), false, &model.CreateCompanyRequest{DisplayName: "New"})
		assert.ErrorIs(t, err, service.ErrForbidden)
	})
}

func TestOnboardingMonoCompany(t *testing.T) {
	db := testutil.StartPostgres(t)
	companyRepo := repository.NewCompanyRepo(db)
	userRepo := repository.NewUserRepo(db)
	auditRepo := repository.NewAuditRepo(db)
	svc := service.NewOnboardingService(companyRepo, userRepo, auditRepo, true)
	companySvc := service.NewCompanyService(companyRepo, userRepo, auditRepo, true)
	ctx := t.Context()

	user := testutil.SeedUser(t, db, "user@acme.com", "User", false)
	_, err := svc.CreateCompanyForNewUser(ctx, model.UserActor(user.ID), false, &model.CreateCompanyRequest{DisplayName: "Acme"})
	require.ErrorIs(t, err, service.ErrForbidden, "non-super-admin cannot create the company")

	// The session decides, not the stored flag: a super admin removed from
	// adminEmails keeps is_super_admin in the DB until their next login.
	admin := testutil.SeedUser(t, db, "admin@acme.com", "Admin", true)
	_, err = svc.CreateCompanyForNewUser(ctx, model.UserActor(admin.ID), false, &model.CreateCompanyRequest{DisplayName: "Acme"})
	require.ErrorIs(t, err, service.ErrForbidden, "revoked super admin")

	c, err := svc.CreateCompanyForNewUser(ctx, model.UserActor(admin.ID), true, &model.CreateCompanyRequest{DisplayName: "Acme"})
	require.NoError(t, err)
	m, err := companySvc.Membership(ctx, admin.ID)
	require.NoError(t, err)
	require.NotNil(t, m)
	assert.Equal(t, c.ID, m.CompanyID)
	assert.Equal(t, model.CompanyRoleAdmin, m.Role)
	m, err = companySvc.Membership(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, m, "a user who logged in before the company existed joins it")
	assert.Equal(t, model.CompanyRoleMember, m.Role)

	admin2 := testutil.SeedUser(t, db, "admin2@acme.com", "Admin2", true)
	_, err = svc.CreateCompanyForNewUser(ctx, model.UserActor(admin2.ID), true, &model.CreateCompanyRequest{DisplayName: "Second"})
	assert.ErrorIs(t, err, service.ErrConflict, "onboarding: second company")
	_, err = companySvc.Create(ctx, model.UserActor(admin2.ID), companyReq("Second", admin2.Email))
	assert.ErrorIs(t, err, service.ErrConflict, "POST /companies: second company")
	var n int
	require.NoError(t, db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM companies`).Scan(&n))
	assert.Equal(t, 1, n, "rejected creates leave no company")
}
