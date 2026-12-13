// SPDX-License-Identifier: GPL-2.0-or-later

package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	defer SetVersion("", "", "")

	SetVersion("1.6.2-35-g0803819", "0803819776706a6ff4b25e7383ec664270e2b785", "2026-12-13T05:22:28Z")
	// A test binary may carry the checkout's state: "+dirty" or not.
	got := Version()
	if !strings.HasPrefix(got, "1.6.2-35-g0803819 (gridlayout fork, commit 0803819") || !strings.HasSuffix(got, ", 2026-12-13)") {
		t.Errorf("Version() = %q", got)
	}

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"--version"})
	defer rootCmd.SetArgs(nil)
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if want := "mermaid-ascii " + got + "\n"; out.String() != want {
		t.Errorf("--version prints %q, want %q", out.String(), want)
	}

	SetVersion("", "", "")
	if got := Version(); !strings.HasPrefix(got, "devel (gridlayout fork") {
		t.Errorf("Version() without a build version = %q", got)
	}
}
