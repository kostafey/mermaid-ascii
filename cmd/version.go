// SPDX-License-Identifier: GPL-2.0-or-later

package cmd

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// fork names this fork in the version line, so that its binary is told
// from upstream's whatever the number; upstream's has no --version.
const fork = "gridlayout fork"

// What the release build passes in with -ldflags (main.version,
// main.commit, main.date), "" for a build without them.
var buildVersion, buildCommit, buildDate string

// SetVersion records the version, commit and date the build passed in,
// and makes them the answer to --version.
func SetVersion(version, commit, date string) {
	buildVersion, buildCommit, buildDate = version, commit, date
	rootCmd.Version = Version()
}

// Version is the version line without the program's name:
//
//	1.6.2-35-g0803819 (gridlayout fork, commit 0803819, 2026-12-13)
//	devel (gridlayout fork, commit 17de7a3+dirty, 2026-12-13)
//
// What the build did not pass in is taken from the build info Go embeds
// in a binary built from a git checkout (go build, go install .):
// the commit, its date, and whether the tree had changes not committed.
func Version() string {
	version, commit, date := buildVersion, buildCommit, buildDate
	dirty := false
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				if commit == "" {
					commit = s.Value
				}
			case "vcs.time":
				if date == "" {
					date = s.Value
				}
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
	}
	if version == "" {
		version = "devel"
	}
	parts := []string{fork}
	if commit != "" {
		short := commit[:min(len(commit), 7)]
		if dirty {
			short += "+dirty"
		}
		parts = append(parts, "commit "+short)
	}
	if date != "" {
		parts = append(parts, date[:min(len(date), 10)])
	}
	return fmt.Sprintf("%s (%s)", version, strings.Join(parts, ", "))
}
