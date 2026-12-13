// SPDX-License-Identifier: GPL-2.0-or-later

package grapheasy

import "strings"

// edgeMatch is one way to read an edge at a position of the text.
type edgeMatch struct {
	at, end  int    // where the edge starts, past the blanks before it, and ends
	pattern  string // what decides its style (Parser.pm $ed)
	label    string
	labelled bool
	bidi     bool // "<" in front
	undir    bool // no ">"
}

// unit reports the length of the edge-pattern unit name at s[q:], 0 if it
// is not there.
type unit func(s string, q int) int

func lit(t string) unit {
	return func(s string, q int) int {
		if strings.HasPrefix(s[q:], t) {
			return len(t)
		}
		return 0
	}
}

// spaced is c followed by one blank: "- ", "= ".
func spaced(c byte) unit {
	return func(s string, q int) int {
		if q+1 < len(s) && s[q] == c && isSpace(s[q+1]) {
			return 2
		}
		return 0
	}
}

// The units of an edge pattern, in the order of Parser.pm's alternation
// (=\s|=|-\s|-|\.\.-|\.-|\.|~): "- " before "-", "..-" before ".-"
// before ".".
var (
	allUnits    = []unit{spaced('='), lit("="), spaced('-'), lit("-"), lit("..-"), lit(".-"), lit("."), lit("~")}
	dotDash     = []unit{lit("..-"), lit(".-")}
	plainUnits  = []unit{spaced('='), lit("="), spaced('-'), lit("-"), lit("."), lit("~")}
	maxEdgeSpan = 64
)

type run struct {
	end  int
	last string // the last unit, which a repeated group captures in Perl
}

// runs are the ends of the sequences of at least min units starting at p,
// in the order a greedy repetition tries them: more units first, units in
// the order given.
func runs(s string, p int, units []unit, min int) []run {
	var out []run
	var walk func(q, count int, last string)
	walk = func(q, count int, last string) {
		if q-p > maxEdgeSpan {
			return
		}
		for _, u := range units {
			if q < len(s) {
				if n := u(s, q); n > 0 {
					walk(q+n, count+1, s[q:q+n])
				}
			}
		}
		if count >= min {
			out = append(out, run{end: q, last: last})
		}
	}
	walk(p, 0, "")
	return out
}

// matchEdges are the ways to read an edge at s[p:], in the order
// Parser.pm's edge pattern tries them: without a label ("-->", "<==>"),
// with a label between the same pattern on both sides ("-- label -->"),
// undirected dot-dashes (".-.-"), undirected others ("--", "==").
func matchEdges(s string, p int) []edgeMatch {
	for p < len(s) && isSpace(s[p]) {
		p++
	}
	at := p
	var out []edgeMatch
	q, bidi := p, false
	if q < len(s) && s[q] == '<' {
		q, bidi = q+1, true
	}
	for _, r := range runs(s, q, allUnits, 1) {
		if r.end < len(s) && s[r.end] == '>' {
			out = append(out, edgeMatch{at: at, end: r.end + 1, pattern: r.last, bidi: bidi})
		}
	}
	for _, r := range runs(s, q, allUnits, 1) {
		out = append(out, labelled(s, at, q, r.end, bidi)...)
	}
	for _, r := range runs(s, p, dotDash, 1) {
		out = append(out, edgeMatch{at: at, end: r.end, pattern: s[p:r.end], undir: true})
	}
	for _, r := range runs(s, p, plainUnits, 2) {
		out = append(out, edgeMatch{at: at, end: r.end, pattern: s[p:r.end], undir: true})
	}
	return out
}

// labelled reads "PATTERN label PATTERN>" where the pattern s[q:e] has
// been read: blanks, the label (shortest first, no >, [ or { unless
// escaped), blanks, the same pattern, ">".
func labelled(s string, at, q, e int, bidi bool) []edgeMatch {
	pattern := s[q:e]
	k := e
	for k < len(s) && isSpace(s[k]) {
		k++
	}
	if k == e {
		return nil
	}
	var out []edgeMatch
	for i := k; i < len(s); {
		if isSpace(s[i]) && i > k {
			j := i
			for j < len(s) && isSpace(s[j]) {
				j++
			}
			if strings.HasPrefix(s[j:], pattern) && j+len(pattern) < len(s) && s[j+len(pattern)] == '>' {
				label := strings.TrimRight(unquote(s[k:i], false), " ")
				out = append(out, edgeMatch{at: at, end: j + len(pattern) + 1, pattern: pattern,
					label: label, labelled: true, bidi: bidi})
			}
		}
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s):
			i += 2
		case c == '>' || c == '[' || c == '{':
			return out
		default:
			i++
		}
	}
	return out
}
