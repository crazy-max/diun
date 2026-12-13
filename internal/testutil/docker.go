// Package testutil provides shared test fixtures.
package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.podman.io/image/v5/pkg/sysregistriesv2"
)

// DockerConfig isolates Docker credential discovery and returns the directory
// where the test can write its config.json.
func DockerConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	conf := filepath.Join(dir, "registries.conf")
	require.NoError(t, os.WriteFile(conf, nil, 0o600))

	// Restore the environment before invalidating the cache during cleanup.
	t.Cleanup(sysregistriesv2.InvalidateCache)
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("DOCKER_CONFIG", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("CONTAINERS_REGISTRIES_CONF", conf)
	t.Setenv("CONTAINERS_REGISTRIES_CONF_OVERRIDE", "")
	sysregistriesv2.InvalidateCache()
	return dir
}
