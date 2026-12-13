// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graph"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
)

// TestFit runs the width ladder (DESIGN.md §7) on the wide case of
// corpus 3 and a few small graphs: the steps taken, the width reached, and
// the checker on the model and placement returned.
func TestFit(t *testing.T) {
	wide, err := os.ReadFile(filepath.Join("testdata", "cases", "wide-lr.mmd"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		src   string
		max   int
		steps []string // the messages of the width-step infos, up to the colon
		width int      // the width reached, at most
		warn  string   // the fix of the width warning, "" for none
	}{
		{name: "fits as it is", src: string(wide), max: 200, width: 151},
		{name: "smaller spacing", src: string(wide), max: 140,
			steps: []string{"smaller spacing (-x 1 -y 1 -p 0)"}, width: 140},
		{name: "labels wrapped while it narrows", src: string(wide), max: 120,
			steps: []string{"smaller spacing (-x 1 -y 1 -p 0)", "the label of Enrich wrapped",
				"the label of Ingest wrapped", "the label of Normalize wrapped"}, width: 120},
		{name: "top to bottom", src: string(wide), max: 80,
			steps: []string{"laid out TB instead of LR"}, width: 80},
		{name: "right to left becomes bottom to top", src: strings.Replace(string(wide), "graph LR", "graph RL", 1), max: 80,
			steps: []string{"laid out BT instead of RL"}, width: 80},
		{name: "nothing fits: a long label", src: "graph TD\nA[an_unbreakable_label] --> B", max: 10,
			steps: []string{"smaller spacing (-x 1 -y 1 -p 0)"}, width: 23, warn: "shorten-label:A"},
		{name: "nothing fits: many things side by side", src: "graph TD\nA --> B\nA --> C\nA --> D\nA --> E", max: 10,
			steps: []string{"smaller spacing (-x 1 -y 1 -p 0)"}, width: 30, warn: "split-diagram"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			props, err := graph.Parse(tc.src, "cli")
			if err != nil {
				t.Fatal(err)
			}
			o := options
			o.MaxWidth = tc.max
			m, p, diags := gridlayout.Easy{}.Fit(props.Model(), o)
			var steps []string
			warn := ""
			for _, d := range diags {
				switch d.Code {
				case "width-step":
					steps = append(steps, d.Message[:strings.LastIndex(d.Message, ":")])
				case "width":
					warn = strings.Join(d.Fixes, ",")
				default:
					t.Errorf("unexpected diagnostic %v", d)
				}
			}
			if strings.Join(steps, "; ") != strings.Join(tc.steps, "; ") {
				t.Errorf("steps %q, want %q", steps, tc.steps)
			}
			if warn != tc.warn {
				t.Errorf("width warning fixes %q, want %q", warn, tc.warn)
			}
			if p.Width > tc.width {
				t.Errorf("%d columns, want %d at most", p.Width, tc.width)
			}
			for _, ascii := range []bool{false, true} {
				text := gridlayout.Draw(m, p, ascii)
				for _, pr := range verify.Check(m, p, text) {
					t.Errorf("%s\n%s", pr, text)
				}
			}
			if again, _ := (gridlayout.Easy{}).Place(props.Model(), o); gridlayout.Draw(m, again, false) != gridlayout.Draw(m, p, false) {
				t.Errorf("Place draws otherwise than Fit")
			}
		})
	}
}

// TestFitKeepsModel: Fit does not change the model it is given.
func TestFitKeepsModel(t *testing.T) {
	props, err := graph.Parse("graph LR\nA[a b c d e f] --> B[g h i j k l]", "cli")
	if err != nil {
		t.Fatal(err)
	}
	m := props.Model()
	o := options
	o.MaxWidth = 20
	fitted, _, _ := gridlayout.Easy{}.Fit(m, o)
	if len(fitted.Nodes[0].Label) < 2 {
		t.Errorf("the label is not wrapped: %q", fitted.Nodes[0].Label)
	}
	if len(m.Nodes[0].Label) != 1 || m.Nodes[0].Label[0] != "a b c d e f" || m.Direction != graphmodel.LR {
		t.Errorf("the model given changed: %q, %v", m.Nodes[0].Label, m.Direction)
	}
}
