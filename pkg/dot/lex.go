// SPDX-License-Identifier: GPL-2.0-or-later

package dot

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/AlexanderGrooff/mermaid-ascii/pkg/graphmodel"
)

type tokKind uint8

const (
	tEOF      tokKind = iota
	tID               // bare, numeral or quoted
	tHTML             // <...>
	tLBrace           // {
	tRBrace           // }
	tLBracket         // [
	tRBracket         // ]
	tSemi             // ;
	tComma            // ,
	tColon            // :
	tEqual            // =
	tArrow            // ->
	tDashes           // --
)

func (k tokKind) String() string {
	return [...]string{"end of input", "id", "HTML string", "{", "}", "[", "]", ";", ",", ":", "=", "->", "--"}[k]
}

type token struct {
	kind   tokKind
	text   string // an id: quotes removed, \" and continuations resolved
	quoted bool   // a quoted id, which is never a keyword
	line   int
}

func (t token) describe() string {
	switch t.kind {
	case tID:
		if t.quoted {
			return fmt.Sprintf("%q", t.text)
		}
		return "'" + t.text + "'"
	case tHTML:
		return "an HTML string"
	case tEOF:
		return "the end of the input"
	}
	return "'" + t.kind.String() + "'"
}

// lexer splits DOT source into tokens (DESIGN.md §9.1): // and /* */
// comments, # lines, bare ids with any non-ASCII letter, numerals, quoted
// strings joined by +, HTML strings. It reads one token at a time, so that
// an error is reported where it is met in reading order.
type lexer struct {
	src   string
	pos   int
	line  int
	bol   bool  // only blanks since the start of the line
	tok   token // the token next read
	diags *[]graphmodel.Diagnostic
}

func newLexer(src string, diags *[]graphmodel.Diagnostic) *lexer {
	return &lexer{src: strings.TrimPrefix(src, "\ufeff"), line: 1, bol: true, diags: diags}
}

// token reads the next token; at the end it gives tEOF again and again.
func (lx *lexer) token() (token, error) {
	if err := lx.skipSpace(); err != nil {
		return token{}, err
	}
	if lx.pos >= len(lx.src) {
		return token{kind: tEOF, line: lx.line}, nil
	}
	lx.bol = false
	if err := lx.next(); err != nil {
		return token{}, err
	}
	return lx.tok, nil
}

// skipSpace skips blanks, newlines and comments.
func (lx *lexer) skipSpace() error {
	for lx.pos < len(lx.src) {
		rest := lx.src[lx.pos:]
		switch c := rest[0]; {
		case c == '\n':
			lx.line++
			lx.pos++
			lx.bol = true
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			lx.pos++
		case c == '#' && lx.bol, strings.HasPrefix(rest, "//"):
			end := strings.IndexByte(rest, '\n')
			if end < 0 {
				end = len(rest)
			}
			lx.pos += end
		case strings.HasPrefix(rest, "/*"):
			end := strings.Index(rest[2:], "*/")
			if end < 0 {
				return syntaxError(lx.line, "the comment opened here is not closed with */", "close-comment")
			}
			lx.line += strings.Count(rest[:end+2], "\n")
			lx.pos += end + 4
		default:
			return nil
		}
	}
	return nil
}

func (lx *lexer) emit(kind tokKind, text string, quoted bool, line int) {
	lx.tok = token{kind: kind, text: text, quoted: quoted, line: line}
}

func (lx *lexer) next() error {
	rest := lx.src[lx.pos:]
	line := lx.line
	if strings.HasPrefix(rest, "->") || strings.HasPrefix(rest, "--") {
		lx.pos += 2
		if rest[1] == '>' {
			lx.emit(tArrow, "", false, line)
		} else {
			lx.emit(tDashes, "", false, line)
		}
		return nil
	}
	if k := strings.IndexByte("{}[];,:=", rest[0]); k >= 0 {
		lx.pos++
		lx.emit([...]tokKind{tLBrace, tRBrace, tLBracket, tRBracket, tSemi, tComma, tColon, tEqual}[k], "", false, line)
		return nil
	}
	switch c := rest[0]; {
	case c == '"':
		return lx.quoted()
	case c == '<':
		return lx.html()
	case c == '-' || c == '.' || isDigit(c):
		return lx.numeral()
	case isIDByte(c):
		end := 1
		for end < len(rest) && (isIDByte(rest[end]) || isDigit(rest[end])) {
			end++
		}
		lx.pos += end
		lx.emit(tID, rest[:end], false, line)
		return nil
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return syntaxError(line, fmt.Sprintf("unexpected character %q", r))
}

// isIDByte reports whether c may start a bare id: an ASCII letter, an
// underscore, or any byte of a non-ASCII character, as in Graphviz.
func isIDByte(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c >= 0x80
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// numeral reads -?(.[0-9]+ | [0-9]+(.[0-9]*)?). A numeral that runs into
// letters ends where the digits do, with a warning, as Graphviz splits it.
func (lx *lexer) numeral() error {
	rest, line := lx.src[lx.pos:], lx.line
	end := 0
	if rest[0] == '-' {
		end++
	}
	digits := 0
	for end < len(rest) && isDigit(rest[end]) {
		end++
		digits++
	}
	if end < len(rest) && rest[end] == '.' {
		end++
		for end < len(rest) && isDigit(rest[end]) {
			end++
			digits++
		}
	}
	if digits == 0 {
		return syntaxError(line, fmt.Sprintf("unexpected %q", rest[:end]))
	}
	lx.pos += end
	lx.emit(tID, rest[:end], false, line)
	if end < len(rest) && (isIDByte(rest[end]) || rest[end] == '.') {
		word := end
		for word < len(rest) && (isIDByte(rest[word]) || isDigit(rest[word]) || rest[word] == '.') {
			word++
		}
		*lx.diags = append(*lx.diags, graphmodel.Diagnostic{
			Severity: graphmodel.Warning,
			Code:     "number-split",
			Subject:  graphmodel.Subject{Line: line},
			Message: fmt.Sprintf("%q is read as the number %q followed by %q, as Graphviz reads it; quote it to make it one id",
				rest[:word], rest[:end], rest[end:word]),
			Fixes: []string{"quote-id:" + rest[:word]},
		})
	}
	return nil
}

// quoted reads a quoted string and any "..." + "..." after it. Only \"
// and a backslash before a newline are resolved here; the other escapes
// stay for the label rules (label.go). \\ stays as two characters, so that
// \\" ends the string.
func (lx *lexer) quoted() error {
	line := lx.line
	var b strings.Builder
	for {
		lx.pos++ // the opening quote
		for {
			if lx.pos >= len(lx.src) {
				return syntaxError(line, "the string opened here has no closing quote", "close-quote")
			}
			c := lx.src[lx.pos]
			if c == '"' {
				lx.pos++
				break
			}
			if c == '\\' && lx.pos+1 < len(lx.src) {
				switch d := lx.src[lx.pos+1]; {
				case d == '"':
					b.WriteByte('"')
					lx.pos += 2
					continue
				case d == '\n':
					lx.line++
					lx.pos += 2
					continue
				case d == '\r' && strings.HasPrefix(lx.src[lx.pos+2:], "\n"):
					lx.line++
					lx.pos += 3
					continue
				case d == '\\':
					b.WriteString(`\\`)
					lx.pos += 2
					continue
				}
			}
			if c == '\n' {
				lx.line++
			}
			b.WriteByte(c)
			lx.pos++
		}
		// "a" + "b": look past blanks and comments for a +.
		pos, l, bol := lx.pos, lx.line, lx.bol
		if err := lx.skipSpace(); err != nil {
			return err
		}
		if lx.pos >= len(lx.src) || lx.src[lx.pos] != '+' {
			lx.pos, lx.line, lx.bol = pos, l, bol
			break
		}
		lx.pos++
		if err := lx.skipSpace(); err != nil {
			return err
		}
		if lx.pos >= len(lx.src) || lx.src[lx.pos] != '"' {
			return syntaxError(lx.line, "a + must join two quoted strings")
		}
	}
	lx.emit(tID, b.String(), true, line)
	return nil
}

// html reads an HTML string, <...> with nested angle brackets.
func (lx *lexer) html() error {
	line, depth := lx.line, 0
	for start := lx.pos; lx.pos < len(lx.src); lx.pos++ {
		switch lx.src[lx.pos] {
		case '<':
			depth++
		case '>':
			depth--
		case '\n':
			lx.line++
		}
		if depth == 0 {
			lx.pos++
			lx.emit(tHTML, lx.src[start+1:lx.pos-1], false, line)
			return nil
		}
	}
	return syntaxError(line, "the HTML string opened here has no closing >", "plain-label")
}
