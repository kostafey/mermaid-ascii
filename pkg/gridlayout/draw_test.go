// SPDX-License-Identifier: GPL-2.0-or-later

package gridlayout_test

import (
	"testing"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/internal/sketch"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/gridlayout/verify"
)

func TestDraw(t *testing.T) {
	for _, tc := range sketch.Cases() {
		t.Run(tc.Name, func(t *testing.T) {
			for _, ascii := range []bool{false, true} {
				want := tc.Unicode
				if ascii {
					want = tc.ASCII
				}
				got := gridlayout.Draw(tc.Model, tc.Placed, ascii)
				if got != want {
					t.Errorf("ascii=%v:\ngot:\n%s\nwant:\n%s", ascii, got, want)
				}
				for _, p := range verify.Check(tc.Model, tc.Placed, got) {
					t.Errorf("ascii=%v: %s", ascii, p)
				}
			}
		})
	}
}
