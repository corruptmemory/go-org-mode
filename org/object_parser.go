package org

import "strings"

type markupKind byte

const (
	markupBold markupKind = iota
	markupItalic
	markupUnderline
	markupStrikeThrough
	markupVerbatim
	markupCode
)

func parseObjects(text string) []InlineObject {
	var out []InlineObject
	if text == "" {
		return out
	}

	runStart := 0
	for i := 0; i < len(text); {
		consumed, obj := tryObject(text, i)
		if consumed > 0 {
			if i > runStart {
				out = append(out, &PlainText{Text: collapsePlainWhitespace(text[runStart:i])})
			}
			out = append(out, obj)
			i += consumed
			runStart = i
		} else {
			i++
		}
	}
	if runStart < len(text) {
		out = append(out, &PlainText{Text: collapsePlainWhitespace(text[runStart:])})
	}

	if len(out) > 0 {
		if pt, ok := out[0].(*PlainText); ok {
			pt.Text = trimOrgLeft(pt.Text)
			if pt.Text == "" {
				out = out[1:]
			}
		}
	}
	if len(out) > 0 {
		if pt, ok := out[len(out)-1].(*PlainText); ok {
			pt.Text = trimOrgRight(pt.Text)
			if pt.Text == "" {
				out = out[:len(out)-1]
			}
		}
	}

	return out
}

func tryObject(text string, i int) (int, InlineObject) {
	kind, ok := kindForMarker(text[i])
	if !ok {
		return 0, nil
	}
	return tryMarkup(text, i, kind)
}

func tryMarkup(text string, i int, kind markupKind) (int, InlineObject) {
	if i > 0 && !isPreChar(text[i-1]) {
		return 0, nil
	}
	marker := text[i]
	if i+1 >= len(text) || isOrgWhitespace(text[i+1]) {
		return 0, nil
	}

	for j := i + 1; j < len(text); j++ {
		if text[j] != marker {
			continue
		}
		postOK := j+1 >= len(text) || isPostChar(text[j+1])
		if !postOK || isOrgWhitespace(text[j-1]) || j <= i+1 {
			continue
		}
		contents := text[i+1 : j]
		return j + 1 - i, makeMarkupObject(kind, contents)
	}

	return 0, nil
}

func makeMarkupObject(kind markupKind, contents string) InlineObject {
	switch kind {
	case markupBold:
		return &Bold{Children: parseObjects(contents)}
	case markupItalic:
		return &Italic{Children: parseObjects(contents)}
	case markupUnderline:
		return &Underline{Children: parseObjects(contents)}
	case markupStrikeThrough:
		return &StrikeThrough{Children: parseObjects(contents)}
	case markupVerbatim:
		return &Verbatim{Text: contents}
	case markupCode:
		return &Code{Text: contents}
	default:
		return &PlainText{Text: contents}
	}
}

func kindForMarker(c byte) (markupKind, bool) {
	switch c {
	case '*':
		return markupBold, true
	case '/':
		return markupItalic, true
	case '_':
		return markupUnderline, true
	case '+':
		return markupStrikeThrough, true
	case '=':
		return markupVerbatim, true
	case '~':
		return markupCode, true
	default:
		return 0, false
	}
}

func collapsePlainWhitespace(s string) string {
	var b strings.Builder
	pendingSpace := false
	wrote := false

	if len(s) > 0 && isOrgWhitespace(s[0]) {
		b.WriteByte(' ')
	}
	for i := 0; i < len(s); i++ {
		if isOrgWhitespace(s[i]) {
			if wrote {
				pendingSpace = true
			}
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteByte(s[i])
		wrote = true
	}
	if pendingSpace {
		b.WriteByte(' ')
	}

	return b.String()
}

func canonWhitespace(s string) string {
	var b strings.Builder
	pendingSpace := false
	wrote := false

	for i := 0; i < len(s); i++ {
		if isOrgWhitespace(s[i]) {
			if wrote {
				pendingSpace = true
			}
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteByte(s[i])
		wrote = true
	}

	return b.String()
}

func trimOrgSpace(s string) string {
	return trimOrgLeft(trimOrgRight(s))
}

func trimOrgLeft(s string) string {
	start := 0
	for start < len(s) && isOrgWhitespace(s[start]) {
		start++
	}
	return s[start:]
}

func trimOrgRight(s string) string {
	end := len(s)
	for end > 0 && isOrgWhitespace(s[end-1]) {
		end--
	}
	return s[:end]
}

func isOrgWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func isPreChar(c byte) bool {
	return isOrgWhitespace(c) || c == '-' || c == '(' || c == '{' || c == '\'' || c == '"'
}

func isPostChar(c byte) bool {
	if isOrgWhitespace(c) {
		return true
	}
	switch c {
	case '-', '.', ',', ';', ':', '!', '?', '\'', ')', '}', '[', '"', '\\':
		return true
	default:
		return false
	}
}
