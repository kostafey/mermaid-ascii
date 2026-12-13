// SPDX-License-Identifier: GPL-2.0-or-later

package grapheasy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
)

var drawOptions = graphmodel.Options{PaddingX: 5, PaddingY: 3, BorderPadding: 1}

// drawLoss are the files whose drawing loses edges, as their Mermaid
// translation in pkg/gridlayout's corpus does.
var drawLoss = map[string]int{
	"1_selfloop_2.txt": 1, // four labelled self-loops on one node
	"2_selfloop.txt":   1, // three labelled self-loops on one node
}

// TestDraw lays out every file of Graph::Easy's t/in that Parse reads
// with the easy layout and runs the checker on the drawing, twice, in
// both character sets.
func TestDraw(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "graph-easy", "*.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		if _, ok := graphEasyRejected[name]; ok {
			continue
		}
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			g, _, err := Parse(string(src))
			if err != nil {
				t.Fatal(err)
			}
			m, p, diags := gridlayout.Easy{}.Fit(g.Model, drawOptions)
			lost := map[string]bool{} // lookup only
			for _, d := range diags {
				switch d.Code {
				case "edge-unroutable":
					lost[d.Subject.Edge] = true
				case "hint-ignored":
				default:
					t.Errorf("%s: %s", d.Code, d.Message)
				}
			}
			if len(lost) != drawLoss[name] {
				t.Errorf("%d edges lost, want %d", len(lost), drawLoss[name])
			}
			text := ""
			for _, ascii := range []bool{false, true} {
				text = gridlayout.Draw(m, p, ascii)
				for _, pr := range verify.Check(m, p, text) {
					if pr.Property == verify.Paths && lost[pr.Subject] || pr.Property == verify.Labels && lost[pr.Subject] {
						continue
					}
					t.Errorf("ascii=%v: %s", ascii, pr)
				}
			}
			again, _ := gridlayout.Easy{}.Place(g.Model, drawOptions)
			if gridlayout.Draw(m, again, true) != text {
				t.Errorf("two runs differ")
			}
		})
	}
}
