// SPDX-License-Identifier: MIT

package graphmodel

import (
	"reflect"
	"testing"
)

func TestEdgeLabelLines(t *testing.T) {
	for _, tc := range []struct {
		label string
		want  []string
	}{
		{"", nil},
		{"yes", []string{"yes"}},
		{"two<br>lines", []string{"two", "lines"}},
		{"a<BR/>b<br />c", []string{"a", "b", "c"}},
		{"dot\nlabel", []string{"dot", "label"}},
	} {
		if got := EdgeLabelLines(tc.label); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("EdgeLabelLines(%q) = %q, want %q", tc.label, got, tc.want)
		}
	}
}
