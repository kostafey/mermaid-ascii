// SPDX-License-Identifier: MIT

package diagram

import "testing"

func TestConfigLayoutValidation(t *testing.T) {
	config := DefaultConfig()
	for _, layout := range []string{"", "classic", "easy"} {
		config.Layout = layout
		if err := config.Validate(); err != nil {
			t.Errorf("layout %q rejected: %v", layout, err)
		}
	}
	config.Layout = "dagre"
	if err := config.Validate(); err == nil {
		t.Error("layout \"dagre\" accepted")
	}
	config.Layout = ""
	for _, from := range []string{"", "auto", "mermaid", "dot", "graph-easy"} {
		config.From = from
		if err := config.Validate(); err != nil {
			t.Errorf("syntax %q rejected: %v", from, err)
		}
	}
	config.From = "graphml"
	if err := config.Validate(); err == nil {
		t.Error("syntax \"graphml\" accepted")
	}
}
