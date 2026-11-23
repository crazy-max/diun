package registry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crazy-max/diun/v4/pkg/registry/auth"
	ocispecs "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/require"
)

func TestDynamicCredentials(t *testing.T) {
	p := &testAuthProvider{credentials: auth.Credentials{Username: "identity", Password: "first"}}
	require.Same(t, p, auth.CacheKey(p))
	c, err := New(Options{AuthProvider: p})
	require.NoError(t, err)
	first, err := c.systemContext(context.Background(), "example.azurecr.io")
	require.NoError(t, err)
	p.credentials.Password = "refreshed"
	second, err := c.systemContext(context.Background(), "example.azurecr.io")
	require.NoError(t, err)
	require.Equal(t, "first", first.DockerAuthConfig.Password)
	require.Equal(t, "refreshed", second.DockerAuthConfig.Password)
	require.NotNil(t, c.sysCtx.DockerAuthConfig)
	require.Empty(t, c.sysCtx.DockerAuthConfig)
	p.err = errors.New("identity unavailable")
	image, err := ParseImage(ParseImageOptions{Name: "example.azurecr.io/app:latest"})
	require.NoError(t, err)
	_, err = c.ListTags(image)
	require.ErrorIs(t, err, p.err)
	_, _, err = c.Manifest(image, Manifest{})
	require.ErrorIs(t, err, p.err)
}

func TestRegistryRequestsUseCurrentCredentials(t *testing.T) {
	r := newTestRegistry(t, "acme/diun")
	r.addTagsPage("", []string{"latest"}, "")
	fixture := newTestRegistryImage(t, ocispecs.Platform{OS: "linux", Architecture: "amd64"}, "", nil)
	r.addImage("latest", fixture)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		wantPassword := "refreshed"
		if req.URL.Path == "/v2/acme/diun/tags/list" {
			wantPassword = "first"
		}
		username, password, ok := req.BasicAuth()
		if !ok || username != "identity" || (req.URL.Path != "/v2/" && password != wantPassword) {
			w.Header().Set("WWW-Authenticate", `Basic realm="registry"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		r.handle(w, req)
	}))
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "https://")
	image, err := ParseImage(ParseImageOptions{Name: host + "/acme/diun:latest"})
	require.NoError(t, err)
	p := &testAuthProvider{credentials: auth.Credentials{Username: "identity", Password: "first"}}
	c, err := New(Options{AuthProvider: p, InsecureTLS: true})
	require.NoError(t, err)
	tags, err := c.ListTags(image)
	require.NoError(t, err)
	require.Equal(t, []string{"latest"}, tags)
	require.Equal(t, []string{host}, p.domains)

	p.credentials.Password = "refreshed"
	manifest, _, err := c.Manifest(image, Manifest{})
	require.NoError(t, err)
	require.Equal(t, fixture.manifest.digest, manifest.Digest)
	require.Equal(t, []string{host, host}, p.domains)
}

func TestStaticCredentials(t *testing.T) {
	for _, credentials := range []auth.Static{
		{},
		{
			Username: "user",
			Password: "password",
		},
		{
			IdentityToken: "docker-identity-token",
		},
	} {
		c, err := New(Options{AuthProvider: credentials})
		require.NoError(t, err)
		sys, err := c.systemContext(context.Background(), "example.com")
		require.NoError(t, err)
		require.Equal(t, credentials.Username, sys.DockerAuthConfig.Username)
		require.Equal(t, credentials.Password, sys.DockerAuthConfig.Password)
		require.Equal(t, credentials.IdentityToken, sys.DockerAuthConfig.IdentityToken)
	}
}

func TestNoAuthProvider(t *testing.T) {
	c, err := New(Options{})
	require.NoError(t, err)
	sys, err := c.systemContext(context.Background(), "example.com")
	require.NoError(t, err)
	require.NotNil(t, sys.DockerAuthConfig)
	require.Empty(t, sys.DockerAuthConfig)
}

type testAuthProvider struct {
	credentials auth.Credentials
	domains     []string
	err         error
}

func (p *testAuthProvider) Credentials(_ context.Context, domain string) (auth.Credentials, error) {
	p.domains = append(p.domains, domain)
	return p.credentials, p.err
}
