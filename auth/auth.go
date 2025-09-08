package auth

type TokenProvider interface {
	BearerToken() (string, error) // e.g. "Bearer <token>"
}

// Adapter: macht jede Funktion zum TokenProvider
type TokenProviderFunc func() (string, error)

func (f TokenProviderFunc) BearerToken() (string, error) {
	return f()
}
