package repository_test

import (
	"context"
	"slices"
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
// second, up to burst. Elapsed time is simulated by moving updated_at back,
// and the rates are low enough that the test's own run time refills nothing.
func TestRateLimitRepoTake(t *testing.T) {
	const slow = 0.001 // tokens per second
	tests := []struct {
		name     string
		burst    int
		backdate time.Duration
		want     []bool
		wantLeft []float64
	}{
		{name: "empty bucket denies", burst: 5, want: []bool{false}, wantLeft: []float64{0}},
		{
			name: "refills at rate", burst: 5, backdate: 2000 * time.Second,
			want: []bool{true, true, false}, wantLeft: []float64{1, 0, 0},
		},
		{
			name: "refill is capped at burst", burst: 2, backdate: 1000 * time.Hour,
			want: []bool{true, true, false}, wantLeft: []float64{1, 0, 0},
		},
		{
			name: "a partial token is not a token", burst: 1, backdate: 500 * time.Second,
			want: []bool{false}, wantLeft: []float64{0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testutil.StartPostgres(t)
			repo := repository.NewRateLimitRepo(db)
			ctx := t.Context()
			take := func(key string) (float64, bool) {
				left, ok, err := repo.Take(ctx, key, slow, tt.burst)
				require.NoError(t, err)
				return left, ok
			}
			for i := range tt.burst {
				left, ok := take("k")
				require.True(t, ok, "token %d of a fresh bucket", i+1)
				require.InDelta(t, float64(tt.burst-1-i), left, 0.01)
			}
			_, ok := take("other")
			assert.True(t, ok, "another key has its own bucket")
			_, err := db.Pool.Exec(ctx, `UPDATE rate_limits SET updated_at = updated_at - $1 * interval '1 second'
				WHERE key = 'k'`, tt.backdate.Seconds())
			require.NoError(t, err)

			got := make([]bool, len(tt.want))
			gotLeft := make([]float64, len(tt.want))
			for i := range got {
				left, ok := take("k")
				got[i], gotLeft[i] = ok, float64(int(left))
			}
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantLeft, gotLeft, "whole tokens left")
		})
	}
}

// Replicas hammering the same key together get exactly burst tokens between
// them: the bucket is one row, updated atomically. Each replica gets as many
// requests as it runs at once, so none is turned away as busy.
func TestRateLimitRepoTakeConcurrentReplicas(t *testing.T) {
	db := testutil.StartPostgres(t)
	replicas := make([]*repository.RateLimitRepo, 10)
	for i := range replicas {
		replicas[i] = repository.NewRateLimitRepo(db)
	}
	const burst, requests = 5, 40
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			// A rate this low refills nothing during the test.
			_, ok, err := replicas[i%len(replicas)].Take(t.Context(), "login:198.51.100.1", 0.0001, burst)
			assert.NoError(t, err)
			if ok {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	assert.Equal(t, int32(burst), allowed.Load())
}

// While a replica's Takes are at capacity, the next one is refused without
// waiting, so a flood can't queue on the pool. Not a
// TestRateLimitRepoTakeConcurrentReplicas case: that one needs every Take to
// run.
func TestRateLimitRepoTakeAtCapacity(t *testing.T) {
	repo := repository.NewRateLimitRepo(testutil.StartPostgres(t))
	release := repo.HoldInFlight()

	_, ok, err := repo.Take(t.Context(), "k", 5, 5)
	require.ErrorIs(t, err, repository.ErrRateLimitBusy)
	assert.False(t, ok)

	release()
	_, ok, err = repo.Take(t.Context(), "k", 5, 5)
	require.NoError(t, err, "freed slots serve Takes again")
	assert.True(t, ok)
}

// Buckets idle past a minute are deleted (they would be full anyway), so the
// table doesn't grow with every client ever seen. The delete runs off the
// request path: here it waits on a locked idle row while Take answers.
func TestRateLimitRepoDeletesIdleBuckets(t *testing.T) {
	db := testutil.StartPostgres(t)
	ctx := t.Context()
	_, err := db.Pool.Exec(ctx, `INSERT INTO rate_limits (key, tokens, updated_at) VALUES
		('idle', 0, now() - interval '2 minutes'), ('recent', 0, now() - interval '30 seconds')`)
	require.NoError(t, err)
	tx, err := db.Pool.Begin(ctx)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, `SELECT FROM rate_limits WHERE key = 'idle' FOR UPDATE`)
	require.NoError(t, err)

	takeCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, ok, err := repository.NewRateLimitRepo(db).Take(takeCtx, "new", 5, 5)
	require.NoError(t, err, "Take doesn't wait for the delete")
	assert.True(t, ok)

	require.NoError(t, tx.Rollback(ctx))
	assert.Eventually(t, func() bool {
		rows, err := db.Pool.Query(ctx, `SELECT key FROM rate_limits ORDER BY key`)
		require.NoError(t, err)
		keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
		require.NoError(t, err)
		return slices.Equal([]string{"new", "recent"}, keys)
	}, 5*time.Second, 10*time.Millisecond)
}
