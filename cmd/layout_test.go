// SPDX-License-Identifier: GPL-2.0-or-later

package cmd

import "testing"

func TestChooseLayout(t *testing.T) {
	const mermaid, dotSrc = "graph LR\nA --> B", "digraph { a -> b }"
	for _, tc := range []struct {
		name        string
		given       bool
		flag, env   string
		from, input string
		want        string
	}{
		{"nothing set", false, "", "", "auto", mermaid, "easy"},
		{"the environment asks for classic", false, "", "classic", "auto", mermaid, "classic"},
		{"the environment", false, "", "easy", "auto", mermaid, "easy"},
		{"the flag over the environment", true, "classic", "easy", "auto", mermaid, "classic"},
		{"DOT ignores the environment", false, "", "classic", "auto", dotSrc, ""},
		{"--from dot ignores it too", false, "", "classic", "dot", mermaid, ""},
		{"DOT with the flag keeps it, to be refused", true, "classic", "", "auto", dotSrc, "classic"},
		{"Graph::Easy's notation ignores the environment", false, "", "classic", "auto", "[ a ] -> [ b ]", ""},
		{"--from graph-easy too", false, "", "classic", "graph-easy", mermaid, ""},
	} {
		if got := chooseLayout(tc.given, tc.flag, tc.env, tc.from, tc.input); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}
