// Package perm lists the permissions an API route can require.
//
// Every route is registered with one of them through Server.handle.
package perm

// Perm is the permission a route needs. The zero value means "not set", and
// a route without a permission is denied.
type Perm uint8

const (
	// Public routes are served without a session (sign-in, health, ready).
	Public Perm = iota + 1
	// Authenticated routes need a valid session.
	Authenticated
	// TrafficIngest routes need a dedicated capture token.
	TrafficIngest
)

func (p Perm) String() string {
	switch p {
	case Public:
		return "public"
	case Authenticated:
		return "authenticated"
	case TrafficIngest:
		return "traffic-ingest"
	}
	return "none"
}
