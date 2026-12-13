// SPDX-License-Identifier: GPL-2.0-or-later

package dot_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/dot"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
)

var sameOptions = graphmodel.Options{PaddingX: 5, PaddingY: 3, BorderPadding: 1}

// TestSameAsMermaid draws each graph of task §6's set 3 from DOT
// (testdata/cases) and from Mermaid (../gridlayout/testdata/cases): the
// two drawings must be byte-identical (task §8). A case with hints has
// them in both: rank=same in DOT, %% @same-rank and @order in Mermaid.
func TestSameAsMermaid(t *testing.T) {
	files, err := filepath.Glob("testdata/cases/*.dot")
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases: %v", err)
	}
	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".dot")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			g, _, err := dot.Parse(string(src))
			if err != nil {
				t.Fatal(err)
			}
			mmd, err := os.ReadFile(filepath.Join("..", "gridlayout", "testdata", "cases", name+".mmd"))
			if err != nil {
				t.Fatal(err)
			}
			p, err := graph.Parse(string(mmd), "cli")
			if err != nil {
				t.Fatal(err)
			}
			mm := p.Model()
			if ds := render.MermaidHints(string(mmd), &mm); len(ds) > 0 {
				t.Fatalf("hints: %v", ds)
			}
			narrow := sameOptions
			narrow.MaxWidth = 80 // what set 3 asks of wide-lr
			for _, o := range []graphmodel.Options{sameOptions, narrow} {
				dm, fromDOT, _ := gridlayout.Easy{}.Fit(g.Model, o)
				mf, fromMermaid, _ := gridlayout.Easy{}.Fit(mm, o)
				for _, ascii := range []bool{false, true} {
					a, b := gridlayout.Draw(dm, fromDOT, ascii), gridlayout.Draw(mf, fromMermaid, ascii)
					if a != b {
						t.Fatalf("max-width %d, ascii=%v: DOT and Mermaid draw differently\nDOT:\n%s\nMermaid:\n%s", o.MaxWidth, ascii, a, b)
					}
				}
			}
		})
	}
}
