package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// auditCount returns the number of audit_log rows with the given action and
// target type.
func auditCount(t *testing.T, db *repository.DB, action model.AuditAction, target model.AuditTargetType) int {
	t.Helper()
	var n int
	err := db.Pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM audit_log WHERE action = $1 AND target_type = $2`, action, target).Scan(&n)
	require.NoError(t, err)
	return n
}

// validationFields returns the fields named by a model.ValidationErrors error.
func validationFields(t *testing.T, err error) []string {
	t.Helper()
	var ve model.ValidationErrors
	require.ErrorAs(t, err, &ve)
	fields := make([]string, len(ve))
	for i, e := range ve {
		fields[i] = e.Field
	}
	return fields
}

// assertLastAudit checks the before/after payloads of the newest audit entry
// about the given target ("" means NULL).
func assertLastAudit(
	t *testing.T, db *repository.DB, target model.AuditTargetType, targetID, before, after string,
) {
	t.Helper()
	var gotBefore, gotAfter []byte
	require.NoError(t, db.Pool.QueryRow(context.Background(), `SELECT before, after FROM audit_log
		WHERE target_type = $1 AND target_id = $2 ORDER BY id DESC LIMIT 1`, target, targetID).Scan(&gotBefore, &gotAfter))
	for _, c := range []struct{ want, got string }{{before, string(gotBefore)}, {after, string(gotAfter)}} {
		if c.want == "" {
			assert.Empty(t, c.got)
		} else {
			assert.JSONEq(t, c.want, c.got)
		}
	}
}

// companyReq builds a super admin create-company body.
func companyReq(name, adminEmail string) *model.CreateCompanyWithAdminRequest {
	return &model.CreateCompanyWithAdminRequest{
		CreateCompanyRequest: model.CreateCompanyRequest{DisplayName: name}, AdminEmail: adminEmail,
	}
}

// holdLock runs q (a SELECT ... FOR ...) in a transaction kept open until
// release is called, so concurrent writes can be lined up behind it.
func holdLock(t *testing.T, db *repository.DB, q string, args ...any) (release func()) {
	t.Helper()
	tx, err := db.Pool.Begin(t.Context())
	require.NoError(t, err)
	release = func() { _ = tx.Rollback(context.Background()) }
	t.Cleanup(release)
	_, err = tx.Exec(t.Context(), q, args...)
	require.NoError(t, err)
	return release
}

// start runs op in the background and returns once op has finished or waits
// on a lock, so concurrent writes reach the database in a known order. wait
// returns op's error.
func start(t *testing.T, db *repository.DB, op func() error) (wait func() error) {
	t.Helper()
	before := lockWaiters(db)
	done := make(chan error, 1)
	go func() { done <- op() }()
	require.Eventually(t, func() bool { return len(done) > 0 || lockWaiters(db) > before },
		10*time.Second, 5*time.Millisecond, "op neither finished nor waited on a lock")
	return func() error { return <-done }
}

// lockWaiters counts the connections waiting on a lock.
func lockWaiters(db *repository.DB) int {
	var n int
	_ = db.Pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock'`).Scan(&n)
	return n
}
