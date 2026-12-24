package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefaultsWithoutFile(t *testing.T) {
	t.Setenv("REFETCH_CONFIG", filepath.Join(t.TempDir(), "missing.toml"))
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c != Default() {
		t.Errorf("got %+v", c)
	}
	if c.Impersonate != "always" || c.Render != "auto" || !c.Stats || c.RespectRobots || c.Mode != "nudge" || c.Archive != "wayback" ||
		c.LinkPreview != "auto" || c.RenderTimeout.Duration != 25*time.Second {
		t.Errorf("defaults changed: %+v", c)
	}
}

func TestFileThenEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("impersonate = \"off\"\nrender_timeout = \"15s\"\nstats = false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REFETCH_CONFIG", path)
	t.Setenv("REFETCH_STATS", "true")
	t.Setenv("REFETCH_RESPECT_ROBOTS", "1")
	t.Setenv("REFETCH_TIMEOUT", "5s")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Impersonate != "off" || c.RenderTimeout.Duration != 15*time.Second || !c.Stats || !c.RespectRobots || c.Timeout.Duration != 5*time.Second {
		t.Errorf("got %+v", c)
	}
}

func TestInvalid(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"bad mode":    "mode = \"loud\"\n",
		"unknown key": "impersonat = \"off\"\n",
		"bad dur":     "timeout = \"soon\"\n",
		"bad preview": "link_preview = \"slack\"\n",
		"bad archive": "archive = \"archive.today\"\n",
	} {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "_")+".toml")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("REFETCH_CONFIG", path)
		if _, err := Load(); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestDirs(t *testing.T) {
	t.Setenv("REFETCH_DATA", "")
	t.Setenv("XDG_DATA_HOME", "/x/data")
	if got := DataDir(); got != "/x/data/refetch" {
		t.Errorf("DataDir = %s", got)
	}
	t.Setenv("REFETCH_DATA", "/y")
	if got := DataDir(); got != "/y" {
		t.Errorf("DataDir = %s", got)
	}
	t.Setenv("REFETCH_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "/x/config")
	if got := Path(); got != "/x/config/refetch/config.toml" {
		t.Errorf("Path = %s", got)
	}
}

func TestDurationText(t *testing.T) {
	var d Duration
	if err := d.UnmarshalText([]byte("1m30s")); err != nil {
		t.Fatal(err)
	}
	b, err := d.MarshalText()
	if err != nil || string(b) != "1m30s" {
		t.Errorf("MarshalText = %q, %v", b, err)
	}
	if err := d.UnmarshalText([]byte("soon")); err == nil {
		t.Error("UnmarshalText accepted \"soon\"")
	}
}

func TestUseProxyFromEnv(t *testing.T) {
	t.Setenv("REFETCH_CONFIG", "/dev/null")
	t.Setenv("REFETCH_USE_PROXY", "")
	if c, err := Load(); err != nil || c.UseProxy {
		t.Errorf("use_proxy on by default: %v", err)
	}
	t.Setenv("REFETCH_USE_PROXY", "true")
	if c, err := Load(); err != nil || !c.UseProxy {
		t.Errorf("REFETCH_USE_PROXY=true: %v", err)
	}
}

func TestArchive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("archive = \"off\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REFETCH_CONFIG", path)
	t.Setenv("REFETCH_ARCHIVE", "")
	if c, err := Load(); err != nil || c.Archive != "off" {
		t.Errorf("archive = \"off\" in the file: %+v, %v", c, err)
	}
	t.Setenv("REFETCH_ARCHIVE", "wayback")
	if c, err := Load(); err != nil || c.Archive != "wayback" ||
		c.LinkPreview != "auto" || c.RenderTimeout.Duration != 25*time.Second {
		t.Errorf("REFETCH_ARCHIVE=wayback over the file: %+v, %v", c, err)
	}
	t.Setenv("REFETCH_ARCHIVE", "on")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "archive") {
		t.Errorf("REFETCH_ARCHIVE=on accepted: %v", err)
	}
}
