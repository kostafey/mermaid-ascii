// SPDX-License-Identifier: MIT

package render

import (
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
)

func TestGraphLayoutSelection(t *testing.T) {
	const src = "graph LR\nA -->|x| B\nB --> C"

	config := diagram.NewTestConfig(false, "cli")
	want, err := RenderDiagram(src, config)
	if err != nil {
		t.Fatal(err)
	}

	config.Layout = "classic"
	got, err := RenderDiagram(src, config)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("layout \"classic\" differs from the default\nwant:\n%s\ngot:\n%s", want, got)
	}

	config.Layout = "no-such-layout"
	if _, err := RenderDiagram(src, config); err == nil {
		t.Error("unknown layout accepted")
	}
}
