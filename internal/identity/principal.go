package identity

// Principal is the caller attached by the optional access-token middleware.
type Principal struct {
	ID       string
	Username string
}

// LocalKey is the Fiber locals slot for *Principal.
const LocalKey = "principal"
