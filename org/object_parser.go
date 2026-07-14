package org

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type markupKind byte

const (
	markupBold markupKind = iota
	markupItalic
	markupUnderline
	markupStrikeThrough
	markupVerbatim
	markupCode
)

var linkTypes = []string{"http", "https", "ftp", "mailto", "file", "id", "news", "doi", "elisp", "shell", "help"}

type objectParseOptions struct {
	allowTargets    bool
	allowTimestamps bool
	allowFootnotes  bool
}

var defaultObjectParseOptions = objectParseOptions{
	allowTargets:    true,
	allowTimestamps: true,
	allowFootnotes:  true,
}

func parseObjects(text string, base int) []InlineObject {
	return parseObjectsWithOptions(text, base, defaultObjectParseOptions)
}

func parseLinkDescriptionObjects(text string, base int) []InlineObject {
	opts := defaultObjectParseOptions
	opts.allowTargets = false
	opts.allowTimestamps = false
	opts.allowFootnotes = false
	return parseObjectsWithOptions(text, base, opts)
}

func parseTableCellObjects(text string, base int) []InlineObject {
	return parseObjectsWithOptions(text, base, defaultObjectParseOptions)
}

func parseObjectsWithOptions(text string, base int, opts objectParseOptions) []InlineObject {
	var out []InlineObject
	if text == "" {
		return out
	}

	runStart := 0
	for i := 0; i < len(text); {
		consumed, obj := tryObject(text, i, base, opts)
		if consumed > 0 {
			if i > runStart {
				out = append(out, makePlainText(text[runStart:i], base+runStart))
			}
			out = append(out, obj)
			i += consumed
			runStart = i
		} else {
			i++
		}
	}
	if runStart < len(text) {
		out = append(out, makePlainText(text[runStart:], base+runStart))
	}

	if len(out) > 0 {
		if pt, ok := out[0].(*PlainText); ok {
			trimmed := leadingOrgWhitespaceBytes(pt.Raw)
			pt.Raw = pt.Raw[trimmed:]
			pt.Text = trimOrgLeft(pt.Text)
			pt.Begin += trimmed
			pt.PostAffiliated = pt.Begin
			if pt.Text == "" {
				out = out[1:]
			}
		}
	}
	if len(out) > 0 {
		if pt, ok := out[len(out)-1].(*PlainText); ok {
			trimmed := trailingOrgWhitespaceBytes(pt.Raw)
			pt.Raw = pt.Raw[:len(pt.Raw)-trimmed]
			pt.End -= trimmed
			pt.Text = trimOrgRight(pt.Text)
			if pt.Text == "" {
				out = out[:len(out)-1]
			}
		}
	}

	return out
}

func tryObject(text string, i int, base int, opts objectParseOptions) (int, InlineObject) {
	consumed, obj := tryObjectTight(text, i, base, opts)
	if consumed == 0 {
		return 0, nil
	}
	setObjectPostBlank(obj, text, i, consumed, base)
	return consumed, obj
}

func tryObjectTight(text string, i int, base int, opts objectParseOptions) (int, InlineObject) {
	switch text[i] {
	case '[':
		if consumed, obj := tryStatisticsCookie(text, i); consumed > 0 {
			return consumed, obj
		}
		if opts.allowFootnotes {
			if consumed, obj := tryFootnoteRef(text, i, base, opts); consumed > 0 {
				return consumed, obj
			}
		}
		if opts.allowTimestamps {
			if consumed, obj := tryTimestamp(text, i); consumed > 0 {
				return consumed, obj
			}
		}
	case '<':
		if opts.allowTargets {
			if consumed, obj := tryRadioTarget(text, i); consumed > 0 {
				return consumed, obj
			}
			if consumed, obj := tryTarget(text, i); consumed > 0 {
				return consumed, obj
			}
		}
		if opts.allowTimestamps {
			if consumed, obj := tryTimestamp(text, i); consumed > 0 {
				return consumed, obj
			}
		}
	case '@':
		if consumed, obj := tryExportSnippet(text, i); consumed > 0 {
			return consumed, obj
		}
	case '\\':
		if consumed, obj := tryLineBreak(text, i); consumed > 0 {
			return consumed, obj
		}
		if consumed, obj := tryEntity(text, i); consumed > 0 {
			return consumed, obj
		}
		if consumed, obj := tryLatexFragment(text, i); consumed > 0 {
			return consumed, obj
		}
	case '$':
		if consumed, obj := tryLatexFragment(text, i); consumed > 0 {
			return consumed, obj
		}
	case '{':
		if consumed, obj := tryMacro(text, i); consumed > 0 {
			return consumed, obj
		}
	}
	if consumed, obj := tryLink(text, i, base); consumed > 0 {
		return consumed, obj
	}
	if text[i] == '_' {
		if consumed, obj := tryMarkup(text, i, base, markupUnderline, opts); consumed > 0 {
			return consumed, obj
		}
	}
	if text[i] == '_' || text[i] == '^' {
		if consumed, obj := trySubsuperscript(text, i, base, opts); consumed > 0 {
			return consumed, obj
		}
	}
	if kind, ok := kindForMarker(text[i]); ok {
		return tryMarkup(text, i, base, kind, opts)
	}
	return 0, nil
}

func trySubsuperscript(text string, i int, base int, opts objectParseOptions) (int, InlineObject) {
	if i == 0 || prevRuneIsOrgWhitespace(text, i) || i+1 >= len(text) {
		return 0, nil
	}
	make := func(content string, contentStart int, contentEnd int, tightEnd int) InlineObject {
		if text[i] == '_' {
			return &Subscript{
				Span:     spanWithContents(base+i, base+contentStart, base+contentEnd, base+tightEnd),
				Children: parseObjectsWithOptions(content, base+contentStart, opts),
			}
		}
		return &Superscript{
			Span:     spanWithContents(base+i, base+contentStart, base+contentEnd, base+tightEnd),
			Children: parseObjectsWithOptions(content, base+contentStart, opts),
		}
	}
	p := i + 1
	if text[p] == '{' {
		q := findBalancedScriptBrace(text, p)
		if q < 0 {
			return 0, nil
		}
		return q + 1 - i, make(text[p+1:q], p+1, q, q+1)
	}
	if text[p] == '(' {
		q := p + 1
		for q < len(text) && text[q] != ')' && text[q] != '\n' {
			q++
		}
		if q >= len(text) || text[q] != ')' {
			return 0, nil
		}
		return q + 1 - i, make(text[p:q+1], p, q+1, q+1)
	}
	if text[p] == '*' {
		return p + 1 - i, make(text[p:p+1], p, p+1, p+1)
	}
	q := p
	if text[q] == '+' || text[q] == '-' {
		q++
	}
	runStart := q
	for q < len(text) {
		r, size := utf8.DecodeRuneInString(text[q:])
		if isOrgWordRune(r) || r == '.' || r == ',' || r == '\\' {
			q += size
			continue
		}
		break
	}
	for q > runStart {
		r, size := lastRuneBefore(text, q)
		if isOrgWordRune(r) {
			break
		}
		q -= size
	}
	if q <= runStart {
		return 0, nil
	}
	return q - i, make(text[i+1:q], i+1, q, q)
}

func findBalancedScriptBrace(text string, open int) int {
	if open >= len(text) || text[open] != '{' {
		return -1
	}
	depth := 1
	for p := open + 1; p < len(text); p++ {
		if text[p] == '\n' {
			return -1
		}
		if p+2 < len(text) && text[p] == '{' && text[p+1] == '{' && text[p+2] == '{' {
			return -1
		}
		switch text[p] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return p
			}
		}
	}
	return -1
}

func tryFootnoteRef(text string, i int, base int, opts objectParseOptions) (int, InlineObject) {
	if i+3 >= len(text) || text[i:i+4] != "[fn:" {
		return 0, nil
	}
	p := i + 4
	labelStart := p
	p = scanFootnoteLabel(text, p)
	if p >= len(text) {
		return 0, nil
	}
	label := text[labelStart:p]
	if text[p] == ']' {
		if label == "" {
			return 0, nil
		}
		return p + 1 - i, &FootnoteReference{Span: noContentSpan(base+i, base+p+1), Label: label}
	}
	if text[p] == ':' {
		defStart := p + 1
		depth := 1
		q := defStart
		for q < len(text) {
			if text[q] == '[' {
				depth++
			} else if text[q] == ']' {
				depth--
				if depth == 0 {
					break
				}
			}
			q++
		}
		if q >= len(text) {
			return 0, nil
		}
		return q + 1 - i, &FootnoteReference{
			Span:     spanWithContents(base+i, base+defStart, base+q, base+q+1),
			Label:    label,
			Children: parseObjectsWithOptions(text[defStart:q], base+defStart, opts),
		}
	}
	return 0, nil
}

func tryStatisticsCookie(text string, i int) (int, InlineObject) {
	if i+2 >= len(text) || text[i] != '[' {
		return 0, nil
	}
	p := i + 1
	digits := 0
	for p < len(text) && isDigit(text[p]) {
		p++
		digits++
	}
	if digits == 0 || p >= len(text) {
		return 0, nil
	}
	if text[p] == '%' {
		p++
		if p < len(text) && text[p] == ']' {
			return p + 1 - i, &StatisticsCookie{Value: text[i : p+1]}
		}
		return 0, nil
	}
	if text[p] != '/' {
		return 0, nil
	}
	p++
	secondDigits := 0
	for p < len(text) && isDigit(text[p]) {
		p++
		secondDigits++
	}
	if secondDigits == 0 || p >= len(text) || text[p] != ']' {
		return 0, nil
	}
	return p + 1 - i, &StatisticsCookie{Value: text[i : p+1]}
}

func tryTarget(text string, i int) (int, InlineObject) {
	consumed := trySimpleTargetSpan(text, i)
	if consumed == 0 {
		return 0, nil
	}
	content := text[i+2 : i+consumed-2]
	return consumed, &Target{Value: content}
}

func tryRadioTarget(text string, i int) (int, InlineObject) {
	consumed := tryRadioTargetSpan(text, i)
	if consumed == 0 {
		return 0, nil
	}
	content := text[i+3 : i+consumed-3]
	return consumed, &RadioTarget{Value: content}
}

func trySimpleTargetSpan(text string, i int) int {
	if i+1 >= len(text) || text[i] != '<' || text[i+1] != '<' {
		return 0
	}
	if i+2 < len(text) && text[i+2] == '<' {
		return 0
	}
	if i > 0 && text[i-1] == '<' {
		return 0
	}
	p := i + 2
	start := p
	for p < len(text) && text[p] != '>' && text[p] != '<' && text[p] != '\n' {
		p++
	}
	if p+1 >= len(text) || text[p] != '>' || text[p+1] != '>' {
		return 0
	}
	content := text[start:p]
	if content == "" || isOrgWhitespace(content[0]) || isOrgWhitespace(content[len(content)-1]) {
		return 0
	}
	return p + 2 - i
}

func tryRadioTargetSpan(text string, i int) int {
	if i+2 >= len(text) || text[i] != '<' || text[i+1] != '<' || text[i+2] != '<' {
		return 0
	}
	if i > 0 && text[i-1] == '<' {
		return 0
	}
	p := i + 3
	start := p
	for p < len(text) && text[p] != '>' && text[p] != '<' && text[p] != '\n' {
		p++
	}
	if p+2 >= len(text) || text[p] != '>' || text[p+1] != '>' || text[p+2] != '>' {
		return 0
	}
	content := text[start:p]
	if content == "" || isOrgWhitespace(content[0]) || isOrgWhitespace(content[len(content)-1]) {
		return 0
	}
	return p + 3 - i
}

func tryExportSnippet(text string, i int) (int, InlineObject) {
	if i+1 >= len(text) || text[i] != '@' || text[i+1] != '@' {
		return 0, nil
	}
	p := i + 2
	backendStart := p
	for p < len(text) && (isWordChar(text[p]) || text[p] == '-') {
		p++
	}
	if p == backendStart || p >= len(text) || text[p] != ':' {
		return 0, nil
	}
	valueStart := p + 1
	q := valueStart
	for q+1 < len(text) && !(text[q] == '@' && text[q+1] == '@') {
		q++
	}
	if q+1 >= len(text) {
		return 0, nil
	}
	return q + 2 - i, &ExportSnippet{Backend: text[backendStart:p], Value: text[valueStart:q]}
}

func tryMacro(text string, i int) (int, InlineObject) {
	if i+2 >= len(text) || text[i] != '{' || text[i+1] != '{' || text[i+2] != '{' {
		return 0, nil
	}
	p := i + 3
	if p >= len(text) || !isASCIILetter(text[p]) {
		return 0, nil
	}
	nameStart := p
	for p < len(text) && (isWordChar(text[p]) || text[p] == '-' || text[p] == '_') {
		p++
	}
	name := text[nameStart:p]
	if p >= len(text) {
		return 0, nil
	}
	var args []string
	end := -1
	if text[p] == '(' {
		q := p + 1
		for q <= len(text)-4 && !(text[q] == ')' && text[q+1] == '}' && text[q+2] == '}' && text[q+3] == '}') {
			q++
		}
		if q > len(text)-4 {
			return 0, nil
		}
		args = splitMacroArgs(text[p+1 : q])
		end = q + 4
	} else if text[p] == '}' && p+2 < len(text) && text[p+1] == '}' && text[p+2] == '}' {
		end = p + 3
	} else {
		return 0, nil
	}
	return end - i, &Macro{Key: strings.ToLower(name), Args: args, Value: text[i:end]}
}

func splitMacroArgs(s string) []string {
	var out []string
	var b strings.Builder
	seg := 0
	for j := 0; j < len(s); {
		if s[j] == '\\' {
			r := j
			for r < len(s) && s[r] == '\\' {
				r++
			}
			if r < len(s) && s[r] == ',' {
				n := r - j
				b.WriteString(s[seg:j])
				for k := 0; k < n/2; k++ {
					b.WriteByte('\\')
				}
				if n%2 == 1 {
					b.WriteByte(',')
				} else {
					out = append(out, b.String())
					b.Reset()
				}
				j = r + 1
				seg = j
				continue
			}
			j = r
			continue
		}
		if s[j] == ',' {
			b.WriteString(s[seg:j])
			out = append(out, b.String())
			b.Reset()
			j++
			seg = j
			continue
		}
		j++
	}
	b.WriteString(s[seg:])
	out = append(out, b.String())
	return out
}

func tryTimestamp(text string, i int) (int, *Timestamp) {
	open := text[i]
	if open != '<' && open != '[' {
		return 0, nil
	}
	close := byte('>')
	if open == '[' {
		close = ']'
	}
	if !isDateAt(text, i+1) {
		return 0, nil
	}
	j := i + 1
	for j < len(text) && text[j] != close && text[j] != '\n' {
		j++
	}
	if j >= len(text) || text[j] != close {
		return 0, nil
	}
	firstEnd := j + 1
	isRange := hasInnerTimeRange(text[i+1 : j])
	end := firstEnd
	if firstEnd+2 < len(text) && text[firstEnd] == '-' && text[firstEnd+1] == '-' && text[firstEnd+2] == open {
		m := firstEnd + 3
		for m < len(text) && text[m] != close && text[m] != '\n' {
			m++
		}
		if m < len(text) && text[m] == close {
			end = m + 1
			isRange = true
		}
	}
	ts := &Timestamp{Raw: text[i:end]}
	if open == '<' {
		if isRange {
			ts.Type = TimestampActiveRange
		} else {
			ts.Type = TimestampActive
		}
	} else {
		if isRange {
			ts.Type = TimestampInactiveRange
		} else {
			ts.Type = TimestampInactive
		}
	}
	return end - i, ts
}

func isDateAt(text string, p int) bool {
	if p+9 >= len(text) {
		return false
	}
	for k := 0; k < 4; k++ {
		if !isDigit(text[p+k]) {
			return false
		}
	}
	return text[p+4] == '-' && isDigit(text[p+5]) && isDigit(text[p+6]) &&
		text[p+7] == '-' && isDigit(text[p+8]) && isDigit(text[p+9])
}

func hasInnerTimeRange(content string) bool {
	for k := 0; k < len(content); k++ {
		if content[k] == '-' && k >= 3 && k+1 < len(content) &&
			isDigit(content[k+1]) && isDigit(content[k-1]) &&
			isDigit(content[k-2]) && content[k-3] == ':' {
			return true
		}
	}
	return false
}

func tryLineBreak(text string, i int) (int, InlineObject) {
	if i+1 >= len(text) || text[i] != '\\' || text[i+1] != '\\' {
		return 0, nil
	}
	j := i + 2
	for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
		j++
	}
	if j < len(text) && text[j] != '\n' {
		return 0, nil
	}
	if j < len(text) {
		j++
	}
	return j - i, &LineBreak{}
}

func tryEntity(text string, i int) (int, InlineObject) {
	if text[i] != '\\' {
		return 0, nil
	}
	p := i + 1
	nameStart := p
	for p < len(text) && isASCIILetter(text[p]) {
		p++
	}
	if p == nameStart {
		return 0, nil
	}
	q := p
	for q < len(text) && isDigit(text[q]) {
		q++
	}
	name := ""
	nameEnd := 0
	if q > p && isKnownEntity(text[nameStart:q]) && entityBoundaryOK(text, q) {
		name = text[nameStart:q]
		nameEnd = q
	} else if isKnownEntity(text[nameStart:p]) && (q > p || entityBoundaryOK(text, p)) {
		name = text[nameStart:p]
		nameEnd = p
	} else {
		return 0, nil
	}
	end := nameEnd
	if end+1 < len(text) && text[end] == '{' && text[end+1] == '}' {
		end += 2
	}
	return end - i, &Entity{Name: name}
}

func tryLatexFragment(text string, i int) (int, InlineObject) {
	end := -1
	if text[i] == '\\' {
		if i+1 >= len(text) {
			return 0, nil
		}
		switch text[i+1] {
		case '(':
			end = latexFindClose(text, i+2, `\)`)
		case '[':
			end = latexFindClose(text, i+2, `\]`)
		default:
			if isASCIILetter(text[i+1]) {
				end = latexScanCommand(text, i)
			} else {
				return 0, nil
			}
		}
	} else if text[i] == '$' {
		if i+1 < len(text) && text[i+1] == '$' {
			end = latexFindClose(text, i+2, "$$")
		} else {
			end = singleDollarClose(text, i)
		}
	} else {
		return 0, nil
	}
	if end < 0 {
		return 0, nil
	}
	return end - i, &LatexFragment{Value: text[i:end]}
}

func latexFindClose(text string, from int, delim string) int {
	for p := from; p+len(delim) <= len(text); p++ {
		if text[p:p+len(delim)] == delim {
			return p + len(delim)
		}
	}
	return -1
}

func latexScanCommand(text string, i int) int {
	p := i + 1
	for p < len(text) && isASCIILetter(text[p]) {
		p++
	}
	if p < len(text) && text[p] == '*' {
		p++
	}
	for p < len(text) && (text[p] == '{' || text[p] == '[') {
		open := text[p]
		q := p + 1
		closed := false
		for q < len(text) {
			ch := text[q]
			if ch == '\n' {
				break
			}
			if open == '{' {
				if ch == '}' {
					closed = true
					q++
					break
				}
				if ch == '{' {
					break
				}
			} else {
				if ch == ']' {
					closed = true
					q++
					break
				}
				if ch == '[' || ch == '{' || ch == '}' {
					break
				}
			}
			q++
		}
		if !closed {
			break
		}
		p = q
	}
	return p
}

func singleDollarClose(text string, i int) int {
	if i > 0 && text[i-1] == '$' {
		return -1
	}
	if i+1 >= len(text) || dollarBoundarySpace(text[i+1]) || text[i+1] == '$' {
		return -1
	}
	for j := i + 1; j < len(text); j++ {
		if text[j] == '\n' {
			return -1
		}
		if text[j] == '$' {
			if dollarBoundarySpace(text[j-1]) || text[j-1] == '$' {
				return -1
			}
			if j+1 >= len(text) {
				return j + 1
			}
			if text[j+1] == '$' {
				return -1
			}
			if dollarPostOK(text[j+1]) {
				return j + 1
			}
			return -1
		}
	}
	return -1
}

func dollarBoundarySpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func dollarPostOK(c byte) bool {
	if dollarBoundarySpace(c) {
		return true
	}
	switch c {
	case '.', ',', ';', ':', '!', '?', '\'', '"', ')', ']', '}', '^':
		return true
	default:
		return false
	}
}

func tryLink(text string, i int, base int) (int, InlineObject) {
	if text[i] == '[' && i+1 < len(text) && text[i+1] == '[' {
		if consumed, obj := tryRegularLink(text, i, base); consumed > 0 {
			return consumed, obj
		}
	}
	if text[i] == '<' {
		if consumed, obj := tryAngleLink(text, i); consumed > 0 {
			return consumed, obj
		}
	}
	if isWordChar(text[i]) && !isBoundaryWordBefore(text, i) {
		if consumed, obj := tryPlainLink(text, i); consumed > 0 {
			return consumed, obj
		}
	}
	return 0, nil
}

func tryRegularLink(text string, i int, base int) (int, InlineObject) {
	p := i + 2
	pathEnd := -1
	for j := p; j < len(text); {
		c := text[j]
		if c == '\\' && j+1 < len(text) && (text[j+1] == '\\' || text[j+1] == ']' || text[j+1] == '[') {
			j += 2
			continue
		}
		if c == ']' {
			if j+1 >= len(text) {
				return 0, nil
			}
			if text[j+1] == '[' || text[j+1] == ']' {
				pathEnd = j
				break
			}
			return 0, nil
		}
		j++
	}
	if pathEnd < 0 {
		return 0, nil
	}
	whole, _ := unescapeBrackets(text[p:pathEnd])
	if whole == "" {
		return 0, nil
	}
	if text[pathEnd+1] == ']' {
		return pathEnd + 2 - i, makeLink(LinkRegular, whole, text[i:pathEnd+2])
	}
	descStart := pathEnd + 2
	q := descStart
	for q+1 < len(text) {
		if text[q] == '\\' && q+1 < len(text) && (text[q+1] == '\\' || text[q+1] == ']' || text[q+1] == '[') {
			q += 2
			continue
		}
		if text[q] == ']' && text[q+1] == ']' {
			if q == descStart {
				q++
				continue
			}
			link := makeLink(LinkRegular, whole, text[i:q+2])
			link.Span = spanWithContents(base+i, base+descStart, base+q, base+q+2)
			link.HasDescription = true
			link.Description = parseLinkDescriptionObjects(text[descStart:q], base+descStart)
			return q + 2 - i, link
		}
		q++
	}
	return 0, nil
}

func unescapeBrackets(s string) (string, bool) {
	needs := false
	for i := 0; i < len(s); {
		if s[i] == '\\' {
			r := i
			for r < len(s) && s[r] == '\\' {
				r++
			}
			if r < len(s) && (s[r] == ']' || s[r] == '[') {
				needs = true
				break
			}
			i = r
			continue
		}
		i++
	}
	if !needs {
		return s, false
	}
	var b strings.Builder
	seg := 0
	for j := 0; j < len(s); {
		if s[j] == '\\' {
			r := j
			for r < len(s) && s[r] == '\\' {
				r++
			}
			if r < len(s) && (s[r] == ']' || s[r] == '[') {
				n := r - j
				b.WriteString(s[seg:j])
				for k := 0; k < n/2; k++ {
					b.WriteByte('\\')
				}
				seg = r
				j = r + 1
				continue
			}
			j = r
			continue
		}
		j++
	}
	b.WriteString(s[seg:])
	return b.String(), true
}

func tryAngleLink(text string, i int) (int, InlineObject) {
	j := i + 1
	colon := -1
	for j < len(text) && text[j] != '>' {
		if text[j] == ':' && colon < 0 {
			colon = j
		}
		j++
	}
	if j >= len(text) || colon < 0 {
		return 0, nil
	}
	if ok, _ := matchLinkScheme(text[i+1 : colon]); !ok {
		return 0, nil
	}
	return j + 1 - i, makeLink(LinkAngle, text[i+1:j], text[i:j+1])
}

func tryPlainLink(text string, i int) (int, InlineObject) {
	j := i
	for j < len(text) && (isWordChar(text[j]) || text[j] == '+') {
		j++
	}
	if j >= len(text) || text[j] != ':' {
		return 0, nil
	}
	if ok, _ := matchLinkScheme(text[i:j]); !ok {
		return 0, nil
	}
	k := scanPlainLinkEnd(text, j+1)
	for k > j+1 && isTrailingPunct(text[k-1]) {
		k--
	}
	if k <= j+1 {
		return 0, nil
	}
	return k - i, makeLink(LinkPlain, text[i:k], text[i:k])
}

func scanPlainLinkEnd(text string, start int) int {
	k := start
	var parens []int
	for k < len(text) && !isOrgWhitespace(text[k]) {
		switch text[k] {
		case '[', ']', '<', '>':
			return k
		case '(':
			parens = append(parens, k)
		case ')':
			if len(parens) == 0 {
				return k
			}
			parens = parens[:len(parens)-1]
		}
		k++
	}
	if len(parens) > 0 {
		return parens[0]
	}
	return k
}

func makeLink(subtype LinkSubtype, whole string, raw string) *Link {
	link := &Link{Subtype: subtype, Raw: raw}
	if subtype == LinkRegular && len(whole) > 0 && whole[0] == '#' {
		link.Type = "custom-id"
		link.Path = whole[1:]
		return link
	}
	if colon := strings.IndexByte(whole, ':'); colon >= 0 {
		typ := whole[:colon]
		if ok, isFile := matchLinkScheme(typ); ok {
			link.Path = whole[colon+1:]
			if isFile {
				link.Type = "file"
				collapseLeadingSlashes(link)
				splitSearchOption(link)
			} else {
				link.Type = typ
			}
			return link
		}
	}
	link.Path = whole
	if subtype == LinkRegular && isFileishPath(whole) {
		splitSearchOption(link)
	}
	return link
}

func collapseLeadingSlashes(link *Link) {
	p := link.Path
	if len(p) < 3 || p[0] != '/' || p[1] != '/' || p[2] != '/' {
		return
	}
	k := 3
	for k < len(p) && p[k] == '/' {
		k++
	}
	link.Path = p[k-1:]
}

func splitSearchOption(link *Link) {
	for i := 0; i+1 < len(link.Path); i++ {
		if link.Path[i] == ':' && link.Path[i+1] == ':' {
			link.SearchOption = link.Path[i+2:]
			link.HasSearchOption = true
			link.Path = link.Path[:i]
			return
		}
	}
}

func isFileishPath(path string) bool {
	if path == "" {
		return false
	}
	if path[0] == '/' {
		return true
	}
	if path[0] == '~' {
		return len(path) > 1 && path[1] == '/'
	}
	if path[0] == '.' {
		if len(path) > 1 && path[1] == '/' {
			return true
		}
		return len(path) > 2 && path[1] == '.' && path[2] == '/'
	}
	return false
}

func matchLinkScheme(s string) (ok bool, isFile bool) {
	if equalCI(s, "file") {
		return true, true
	}
	if startsWithCI(s, "file+") {
		app := s[5:]
		if equalCI(app, "emacs") || equalCI(app, "sys") {
			return true, true
		}
		return false, false
	}
	for _, typ := range linkTypes {
		if equalCI(s, typ) {
			return true, false
		}
	}
	return false, false
}

func tryMarkup(text string, i int, base int, kind markupKind, opts objectParseOptions) (int, InlineObject) {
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
		return j + 1 - i, makeMarkupObject(kind, contents, base+i, base+i+1, base+j, base+j+1, opts)
	}
	return 0, nil
}

func makeMarkupObject(kind markupKind, contents string, begin int, contentsBegin int, contentsEnd int, tightEnd int, opts objectParseOptions) InlineObject {
	switch kind {
	case markupBold:
		return &Bold{Span: spanWithContents(begin, contentsBegin, contentsEnd, tightEnd), Children: parseObjectsWithOptions(contents, contentsBegin, opts)}
	case markupItalic:
		return &Italic{Span: spanWithContents(begin, contentsBegin, contentsEnd, tightEnd), Children: parseObjectsWithOptions(contents, contentsBegin, opts)}
	case markupUnderline:
		return &Underline{Span: spanWithContents(begin, contentsBegin, contentsEnd, tightEnd), Children: parseObjectsWithOptions(contents, contentsBegin, opts)}
	case markupStrikeThrough:
		return &StrikeThrough{Span: spanWithContents(begin, contentsBegin, contentsEnd, tightEnd), Children: parseObjectsWithOptions(contents, contentsBegin, opts)}
	case markupVerbatim:
		return &Verbatim{Span: noContentSpan(begin, tightEnd), Text: contents}
	case markupCode:
		return &Code{Span: noContentSpan(begin, tightEnd), Text: contents}
	default:
		return makePlainText(contents, contentsBegin)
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

func makePlainText(raw string, begin int) *PlainText {
	return &PlainText{
		Span: noContentSpan(begin, begin+len(raw)),
		Text: collapsePlainWhitespace(raw),
		Raw:  raw,
	}
}

func noContentSpan(begin int, end int) Span {
	return Span{
		Begin:          begin,
		End:            end,
		ContentsBegin:  -1,
		ContentsEnd:    -1,
		PostAffiliated: begin,
	}
}

func spanWithContents(begin int, contentsBegin int, contentsEnd int, end int) Span {
	return Span{
		Begin:          begin,
		End:            end,
		ContentsBegin:  contentsBegin,
		ContentsEnd:    contentsEnd,
		PostAffiliated: begin,
	}
}

func setObjectPostBlank(obj InlineObject, text string, i int, consumed int, base int) {
	span := SpanOf(obj)
	if span.ContentsBegin == 0 && span.ContentsEnd == 0 {
		span.ContentsBegin = -1
		span.ContentsEnd = -1
	}
	span.Begin = base + i
	span.End = base + i + consumed
	span.PostAffiliated = span.Begin
	postBlank := objectPostBlankLen(text[i+consumed:])
	span.End += postBlank
	span.PostBlank = postBlank
}

func objectPostBlankLen(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

func leadingOrgWhitespaceBytes(s string) int {
	i := 0
	for i < len(s) && isOrgWhitespace(s[i]) {
		i++
	}
	return i
}

func trailingOrgWhitespaceBytes(s string) int {
	i := len(s)
	for i > 0 && isOrgWhitespace(s[i-1]) {
		i--
	}
	return len(s) - i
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

func isWordChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func isOrgWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

func prevRuneIsOrgWhitespace(s string, i int) bool {
	if i <= 0 {
		return false
	}
	r, _ := lastRuneBefore(s, i)
	return isOrgWhitespaceRune(r)
}

func lastRuneBefore(s string, end int) (rune, int) {
	if end <= 0 {
		return utf8.RuneError, 0
	}
	r, size := utf8.DecodeLastRuneInString(s[:end])
	return r, size
}

func isOrgWhitespaceRune(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r':
		return true
	default:
		return false
	}
}

func isBoundaryWordBefore(s string, i int) bool {
	if i <= 0 {
		return false
	}
	r, _ := lastRuneBefore(s, i)
	return isBoundaryWordRune(r)
}

func isBoundaryWordAt(s string, i int) bool {
	if i < 0 || i >= len(s) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s[i:])
	return isBoundaryWordRune(r)
}

func isBoundaryWordRune(r rune) bool {
	if r < utf8.RuneSelf {
		return isWordChar(byte(r))
	}
	if unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana) {
		return false
	}
	return isOrgWordRune(r)
}

func scanFootnoteLabel(s string, p int) int {
	for p < len(s) {
		r, size := utf8.DecodeRuneInString(s[p:])
		if isOrgWordRune(r) || r == '-' || r == '_' {
			p += size
			continue
		}
		break
	}
	return p
}

func entityBoundaryOK(s string, p int) bool {
	if p >= len(s) {
		return true
	}
	if s[p] < utf8.RuneSelf {
		return !isASCIILetter(s[p])
	}
	r, _ := utf8.DecodeRuneInString(s[p:])
	return !isOrgWordRune(r)
}

func isTagCharRune(r rune) bool {
	return isOrgWordRune(r) || r == '_' || r == '@' || r == '#' || r == '%'
}

func isDrawerNameRune(r rune) bool {
	return isOrgWordRune(r) || r == '_' || r == '-'
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isTrailingPunct(c byte) bool {
	switch c {
	case '.', ',', ';', ':', '!', '?':
		return true
	default:
		return false
	}
}
