// Package buildinfo carries build metadata injected at link time via -ldflags.
//
// Stamp all three at build time:
//
//	go build -ldflags "\
//	  -X github.com/fd1x/go-cli-app/buildinfo.Version=v1.2.3 \
//	  -X github.com/fd1x/go-cli-app/buildinfo.Commit=$(git rev-parse --short HEAD) \
//	  -X github.com/fd1x/go-cli-app/buildinfo.Date=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
package buildinfo

import (
	"strconv"
	"strings"
	"time"
)

// Version is the release version. "dev" means an unstamped local build.
var Version = "dev"

// Commit is the git SHA the binary was built from.
var Commit = "unknown"

// Date is the build timestamp in RFC 3339 form.
var Date = "unknown"

// CacheToken is a cache-busting token for static assets: the version for a
// stamped release (stable across replicas, changes on deploy), a per-process
// random-ish token for dev builds (changes on every restart, so a browser
// never serves yesterday's CSS against today's template).
var CacheToken = devCacheToken()

func devCacheToken() string {
	if Version != "dev" {
		return Version
	}
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

// Summary renders "v1.2.3 (abc1234, 2026-08-15T12:00:00Z)" for version
// commands, omitting unstamped fields.
func Summary() string {
	var b strings.Builder
	b.WriteString(Version)
	details := make([]string, 0, 2)
	if Commit != "unknown" {
		details = append(details, Commit)
	}
	if Date != "unknown" {
		details = append(details, Date)
	}
	if len(details) > 0 {
		b.WriteString(" (")
		b.WriteString(strings.Join(details, ", "))
		b.WriteString(")")
	}
	return b.String()
}
