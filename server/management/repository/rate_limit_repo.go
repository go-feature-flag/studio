package repository

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"
)

// RateLimitRepo keeps the API's token buckets in Postgres, so every replica
// draws from the same bucket.
type RateLimitRepo struct {
	db *DB
	// inFlight holds a slot per running Take, so the limiter never holds more
	// than rateLimitMaxInFlight of the pool's connections, whatever the
	// request rate.
	inFlight chan struct{}
	// nextCleanup is when this process next deletes idle buckets (unix nanos).
	nextCleanup atomic.Int64
}

func NewRateLimitRepo(db *DB) *RateLimitRepo {
	return &RateLimitRepo{db: db, inFlight: make(chan struct{}, rateLimitMaxInFlight)}
}

// rateLimitMaxInFlight caps the concurrent Takes per process. A Take holds a
// connection for about a millisecond, so this still serves thousands of
// requests a second; past that (a flood of new keys) the pool is left to the
// API instead of queueing behind the limiter.
const rateLimitMaxInFlight = 4

// ErrRateLimitBusy is returned by Take, without waiting, when
// rateLimitMaxInFlight Takes are already running.
var ErrRateLimitBusy = errors.New("rate limit checks at capacity")

// rateLimitIdle is how long a bucket stays after its last request. A bucket
// refilled to burst is the same as no row, and the API's limits (burst =
// rate) refill in about a second, so a minute is far past that.
const rateLimitIdle = time.Minute

// Take spends one token of key's bucket, which holds at most burst tokens
// and refills at rate per second, and reports whether there was one and the
// tokens left after it.
//
// burst/rate must not exceed rateLimitIdle: a bucket idle that long is
// deleted, so a slower one would come back full early.
//
// One statement, so concurrent requests serialize on the row lock and each
// sees the tokens the previous one left. The database clock is the only one
// read, so replicas whose clocks drift still agree. A denied request writes
// nothing: the refill is computed from updated_at on the next request.
func (r *RateLimitRepo) Take(ctx context.Context, key string, rate float64, burst int) (float64, bool, error) {
	r.deleteIdle(ctx)
	select {
	case r.inFlight <- struct{}{}:
		defer func() { <-r.inFlight }()
	default:
		return 0, false, ErrRateLimitBusy
	}
	// GREATEST(0, …): a statement that started before the row's last update
	// (now() is the statement's start) refills nothing rather than going back.
	var left float64
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO rate_limits AS b (key, tokens, updated_at) VALUES ($1, $3::float8 - 1, now())
		ON CONFLICT (key) DO UPDATE
		SET tokens = LEAST($3, b.tokens + $2 * GREATEST(0, EXTRACT(EPOCH FROM now() - b.updated_at)::float8)) - 1,
		    updated_at = GREATEST(b.updated_at, now())
		WHERE LEAST($3, b.tokens + $2 * GREATEST(0, EXTRACT(EPOCH FROM now() - b.updated_at)::float8)) >= 1
		RETURNING tokens`,
		key, rate, float64(burst)).Scan(&left)
	if isNoRows(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return left, true, nil
}

// rateLimitCleanupTimeout bounds the idle delete. It scans the whole table
// (an index on updated_at would cost every Take a write), which a flood of
// new keys can make slower than a request may wait.
const rateLimitCleanupTimeout = 10 * time.Second

// deleteIdle drops idle buckets at most once per rateLimitIdle per process,
// so the table only holds the clients seen in the last minute or so. It runs
// in the background: a request neither waits for it nor fails with it.
func (r *RateLimitRepo) deleteIdle(ctx context.Context) {
	next := r.nextCleanup.Load()
	now := time.Now()
	if now.UnixNano() < next || !r.nextCleanup.CompareAndSwap(next, now.Add(rateLimitIdle).UnixNano()) {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rateLimitCleanupTimeout)
		defer cancel()
		_, err := r.db.Pool.Exec(ctx, `DELETE FROM rate_limits WHERE updated_at < now() - $1 * interval '1 second'`,
			rateLimitIdle.Seconds())
		if err != nil {
			slog.WarnContext(ctx, "deleting idle rate limit buckets failed", "error", err)
		}
	}()
}
