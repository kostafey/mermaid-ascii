// SPDX-License-Identifier: GPL-2.0-or-later

package dot

import (
	"html"
	"strings"
)

// labelLines turns a DOT label into display lines, in Graphviz's order:
// first \N, \G, \E, \T and \H are replaced (subst gives the text for each
// letter it knows), then HTML entities are decoded, then the label is
// broken into lines at \n, \l, \r and a newline. \\ is a backslash and any
// other escaped character stands for itself. A break at the very end adds
// no empty line.
func labelLines(raw string, subst func(byte) (string, bool)) []string {
	return lines(substitute(raw, subst))
}

// substitute is the first step of labelLines.
func substitute(raw string, subst func(byte) (string, bool)) string {
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' || i+1 == len(raw) {
			b.WriteByte(raw[i])
			continue
		}
		if s, ok := subst(raw[i+1]); ok {
			b.WriteString(s)
		} else {
			b.WriteString(raw[i : i+2]) // kept for the line rules below
		}
		i++
	}
	return b.String()
}

// lines is the rest of labelLines.
func lines(text string) []string {
	text = html.UnescapeString(text)
	var out []string
	var line strings.Builder
	broke := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\\' && i+1 < len(text):
			i++
			switch d := text[i]; d {
			case 'n', 'l', 'r':
				out = append(out, line.String())
				line.Reset()
				broke = true
				continue
			default:
				line.WriteByte(d)
			}
		case c == '\n':
			out = append(out, line.String())
			line.Reset()
			broke = true
			continue
		case c == '\r':
			continue
		default:
			line.WriteByte(c)
		}
		broke = false
	}
	if !broke || len(out) == 0 {
		out = append(out, line.String())
	}
	return out
}
