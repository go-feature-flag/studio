package model

// Actor is who performs a write, as the audit log records it. Services take it
// instead of a bare user id, so a new kind of caller (an API token, a service
// account) reaches the audit log by adding a field here, not by changing every
// service signature again.
type Actor struct {
	// UserID is "" only in tests and seeds that act as nobody.
	UserID string
}

// UserActor is a user acting through a browser session.
func UserActor(userID string) Actor { return Actor{UserID: userID} }
