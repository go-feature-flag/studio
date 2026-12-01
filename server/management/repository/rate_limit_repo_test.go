package repository_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/internal/testutil"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A fresh key gets burst tokens; once spent, the bucket refills at rate per
// second (elapsed time is simulated by moving updated_at back), up to burst.
func TestRateLimitRepoTake(t *testing.T) {
	tests := []struct {
		name     string
		rate     float64
		burst    int
		backdate time.Duration
		want     []bool
	}{
		{name: "empty bucket denies", rate: 5, burst: 5, want: []bool{false}},
		{name: "refills at rate", rate: 2, burst: 5, backdate: time.Second, want: []bool{true, true, false}},
		{name: "refill is capped at burst", rate: 1, burst: 2, backdate: time.Hour, want: []bool{true, true, false}},
		{name: "a partial token is not a token", rate: 1, burst: 1, backdate: 500 * time.Millisecond, want: []bool{false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testutil.StartPostgres(t)
			repo := repository.NewRateLimitRepo(db)
			ctx := t.Context()
			take := func(key string) bool {
				ok, err := repo.Take(ctx, key, tt.rate, tt.burst)
				require.NoError(t, err)
				return ok
			}
			for i := range tt.burst {
				require.True(t, take("k"), "token %d of a fresh bucket", i+1)
			}
			assert.True(t, take("other"), "another key has its own bucket")
			_, err := db.Pool.Exec(ctx, `UPDATE rate_limits SET updated_at = updated_at - $1 * interval '1 second'
				WHERE key = 'k'`, tt.backdate.Seconds())
			require.NoError(t, err)

			got := make([]bool, len(tt.want))
			for i := range got {
				got[i] = take("k")
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

// Replicas hammering the same key together get exactly burst tokens between
// them: the bucket is one row, updated atomically.
func TestRateLimitRepoTakeConcurrentReplicas(t *testing.T) {
	db := testutil.StartPostgres(t)
	replicas := []*repository.RateLimitRepo{repository.NewRateLimitRepo(db), repository.NewRateLimitRepo(db)}
	const burst, requests = 5, 40
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			// A rate this low refills nothing during the test.
			ok, err := replicas[i%len(replicas)].Take(t.Context(), "login:198.51.100.1", 0.0001, burst)
			assert.NoError(t, err)
			if ok {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	assert.Equal(t, int32(burst), allowed.Load())
}

// Buckets idle past a minute are deleted (they would be full anyway), so the
// table doesn't grow with every client ever seen.
func TestRateLimitRepoDeletesIdleBuckets(t *testing.T) {
	db := testutil.StartPostgres(t)
	ctx := t.Context()
	_, err := db.Pool.Exec(ctx, `INSERT INTO rate_limits (key, tokens, updated_at) VALUES
		('idle', 0, now() - interval '2 minutes'), ('recent', 0, now() - interval '30 seconds')`)
	require.NoError(t, err)

	_, err = repository.NewRateLimitRepo(db).Take(ctx, "new", 5, 5)
	require.NoError(t, err)

	rows, err := db.Pool.Query(ctx, `SELECT key FROM rate_limits ORDER BY key`)
	require.NoError(t, err)
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	assert.Equal(t, []string{"new", "recent"}, keys)
}
