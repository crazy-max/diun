package auth

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/crazy-max/diun/v4/internal/testutil"
	"github.com/stretchr/testify/require"
)

// Run the test binary as a Docker credential helper when invoked under its
// helper name. This exercises the same executable protocol on Windows and Unix.
func TestMain(m *testing.M) {
	if name := filepath.Base(os.Args[0]); name == "docker-credential-diun-test" || name == "docker-credential-diun-test.exe" {
		registry, err := io.ReadAll(os.Stdin)
		if err != nil || len(os.Args) != 2 || os.Args[1] != "get" {
			os.Exit(2)
		}
		switch string(registry) {
		case "private.example":
			fmt.Println(`{"Username":"watcher","Secret":"from-helper"}`)
		case "broken.example":
			fmt.Println("test credential store unavailable")
			os.Exit(1)
		default:
			os.Exit(2)
		}
		return
	}
	os.Exit(m.Run())
}

func TestDockerCredentialHelper(t *testing.T) {
	dir := testutil.DockerConfig(t)
	executable, err := os.Executable()
	require.NoError(t, err)
	binary, err := os.ReadFile(executable)
	require.NoError(t, err)
	helper := "docker-credential-diun-test"
	if runtime.GOOS == "windows" {
		helper += ".exe"
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, helper), binary, 0o700)) //nolint:gosec // The credential helper must be executable by the test user.
	t.Setenv("PATH", dir)
	config := `{"credHelpers":{"private.example":"diun-test","broken.example":"diun-test"}}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.json"), []byte(config), 0o600))

	provider, err := NewDocker("private.example")
	require.NoError(t, err)
	credentials, err := provider.Credentials(t.Context(), "private.example")
	require.NoError(t, err)
	require.Equal(t, Credentials{Username: "watcher", Password: "from-helper"}, credentials)

	_, err = NewDocker("broken.example")
	require.ErrorContains(t, err, "test credential store unavailable")
}

func TestNewDocker(t *testing.T) {
	dir := testutil.DockerConfig(t)
	for _, tc := range []struct {
		name      string
		config    string
		want      Credentials
		wantError bool
	}{
		{
			name:   "username and password",
			config: `{"auths":{"diun-auth-test.invalid":{"auth":"dXNlcjpwYXNz"}}}`,
			want: Credentials{
				Username: "user",
				Password: "pass",
			},
		},
		{
			name:   "identity token",
			config: `{"auths":{"diun-auth-test.invalid":{"auth":"Og==","identitytoken":"token"}}}`,
			want: Credentials{
				IdentityToken: "token",
			},
		},
		{
			name:   "no matching credentials",
			config: `{"auths":{}}`,
		},
		{
			name:      "invalid config",
			config:    `{`,
			wantError: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "config.json"), []byte(tc.config), 0o600))
			provider, err := NewDocker("diun-auth-test.invalid")
			if tc.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, Docker{credentials: tc.want}, provider)
			credentials, err := provider.Credentials(t.Context(), "diun-auth-test.invalid")
			require.NoError(t, err)
			require.Equal(t, tc.want, credentials)
			require.Equal(t, CacheKey(Static(tc.want)), CacheKey(provider))
			providers := map[Provider]bool{provider: true}
			require.True(t, providers[Docker{credentials: tc.want}])
		})
	}
}
