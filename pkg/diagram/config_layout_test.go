// SPDX-License-Identifier: MIT

package diagram

import "testing"

func TestConfigLayoutValidation(t *testing.T) {
	config := DefaultConfig()
	for _, layout := range []string{"", "classic"} {
		config.Layout = layout
		if err := config.Validate(); err != nil {
			t.Errorf("layout %q rejected: %v", layout, err)
		}
	}
	config.Layout = "easy"
	if err := config.Validate(); err == nil {
		t.Error("layout \"easy\" accepted before it exists")
	}
}
