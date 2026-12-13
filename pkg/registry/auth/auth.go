// Package auth provides credentials for container registries.
package auth

import "context"

// Credentials holds registry login credentials independent of the transport.
type Credentials struct {
	Username      string
	Password      string
	IdentityToken string
}

// Provider resolves credentials for a registry. Implementations must support
// concurrent calls and refresh expiring credentials. Provider values must be
// comparable because registry options are used as client cache keys.
type Provider interface {
	Credentials(context.Context, string) (Credentials, error)
}

// CacheKey identifies providers that can share a registry client. Docker and
// static credentials are fixed for the scan. Other providers keep their identity.
func CacheKey(p Provider) Provider {
	if d, ok := p.(Docker); ok {
		return Static(d.credentials)
	}
	return p
}
