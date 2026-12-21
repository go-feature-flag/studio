package repository

// RequireServerVersion exposes the version gate to the external test package:
// no older Postgres runs in the tests to reach it through NewDB.
var RequireServerVersion = requireServerVersion

// HoldInFlight takes every in-flight slot of r, as that many running Takes
// would, until release is called.
func (r *RateLimitRepo) HoldInFlight() (release func()) {
	for range cap(r.inFlight) {
		r.inFlight <- struct{}{}
	}
	return func() {
		for range cap(r.inFlight) {
			<-r.inFlight
		}
	}
}
