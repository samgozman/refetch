package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// newerPlugin returns the newest refetch version installed next to the
// plugin this process runs from, when it is newer than this one; else "".
// Claude Code keeps a session's plugin, MCP server and hooks on the version
// it started with, so a long session goes on running an old refetch after
// an update (Nov 2026: 0.3.0 for days after 0.5.0 came out). Only the
// versioned plugin cache (…/refetch/<version>) has versions side by side.
func newerPlugin() string {
	root, current := os.Getenv("REFETCH_PLUGIN_ROOT"), os.Getenv("REFETCH_PLUGIN_VERSION")
	cur, ok := releaseVersion(current)
	if !ok || root == "" || filepath.Base(root) != current {
		return ""
	}
	cache := os.DirFS(filepath.Dir(root))
	entries, err := fs.ReadDir(cache, ".")
	if err != nil {
		return ""
	}
	best, bestV := "", cur
	for _, e := range entries {
		v, ok := releaseVersion(e.Name())
		if !ok || slices.Compare(v[:], bestV[:]) <= 0 {
			continue
		}
		if _, err := fs.Stat(cache, e.Name()+"/.claude-plugin/plugin.json"); err == nil {
			best, bestV = e.Name(), v
		}
	}
	return best
}

// staleNote tells Claude, and through it the user, that this session runs
// an older refetch than the one installed; "" when it does not.
func staleNote() string {
	v := newerPlugin()
	if v == "" {
		return ""
	}
	return fmt.Sprintf("refetch %s is installed, but this Claude Code session still runs refetch %s, which it started with. "+
		"Tell the user to run /reload-plugins or restart Claude Code to use the new version.", v, os.Getenv("REFETCH_PLUGIN_VERSION"))
}

// releaseVersion parses a release version such as 1.2.3; development and
// snapshot builds do not parse, and neither does main's 0.0.0.
func releaseVersion(v string) ([3]int, bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 || v == "0.0.0" {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}
