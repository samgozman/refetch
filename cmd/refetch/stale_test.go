package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samgozman/refetch/config"
)

// pluginCache lays out Claude Code's versioned plugin cache with the given
// versions installed, and returns its directory.
func pluginCache(t *testing.T, versions ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cache", "refetch", "refetch")
	for _, v := range versions {
		if err := os.MkdirAll(filepath.Join(dir, v, ".claude-plugin"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, v, ".claude-plugin", "plugin.json"), []byte(`{"version":"`+v+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestNewerPlugin(t *testing.T) {
	dir := pluginCache(t, "0.3.0", "0.5.0", "0.10.0")
	if err := os.MkdirAll(filepath.Join(dir, "0.11.0"), 0o700); err != nil { // a half-installed version
		t.Fatal(err)
	}
	for _, tc := range []struct{ root, version, want string }{
		{filepath.Join(dir, "0.3.0"), "0.3.0", "0.10.0"},
		{filepath.Join(dir, "0.10.0"), "0.10.0", ""},
		{filepath.Join(dir, "0.5.0"), "0.0.0", ""},      // a checkout of main
		{t.TempDir(), "0.3.0", ""},                      // a plugin outside the versioned cache
		{"", "0.3.0", ""},                               // not run through the plugin
		{filepath.Join(dir, "0.3.0"), "0.3.0-rc.1", ""}, // not a release
	} {
		t.Setenv("REFETCH_PLUGIN_ROOT", tc.root)
		t.Setenv("REFETCH_PLUGIN_VERSION", tc.version)
		if got := newerPlugin(); got != tc.want {
			t.Errorf("root %s, version %s: newerPlugin = %q, want %q", tc.root, tc.version, got, tc.want)
		}
	}
}

func TestStaleSessionIsTold(t *testing.T) {
	dir := pluginCache(t, "0.3.0", "0.5.0")
	t.Setenv("REFETCH_PLUGIN_ROOT", filepath.Join(dir, "0.3.0"))
	t.Setenv("REFETCH_PLUGIN_VERSION", "0.3.0")
	t.Setenv("REFETCH_DATA", t.TempDir())
	h := hooker{cfg: config.Default(), now: time.Now(), debug: func(error) {}}
	got := h.handle(t.Context(), parse(t, sessionStart))
	if !strings.Contains(got, "refetch 0.5.0 is installed") || !strings.Contains(got, "/reload-plugins") || !strings.Contains(got, "fetch_page") {
		t.Errorf("SessionStart in a stale session: %q", got)
	}
	old := version
	version = "0.3.0"
	t.Cleanup(func() { version = old })
	if c := versionCheck(); c.ok || !strings.Contains(c.detail, "0.5.0 is installed") {
		t.Errorf("doctor's version check: %+v", c)
	}
}
