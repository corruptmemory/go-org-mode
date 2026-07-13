package org

import (
	"sort"
	"strings"
)

type radioPattern struct {
	parts []radioPatternPart
	key   string
}

type radioPatternPart struct {
	text       string
	whitespace bool
}

func activateRadioTargets(doc *Document) {
	var definitions []string
	collectRadioTargets(doc, &definitions)
	if len(definitions) == 0 {
		return
	}
	patterns := buildRadioPatterns(definitions)
	if len(patterns) == 0 {
		return
	}
	activateRadioTargetsInNode(doc, patterns)
}

func collectRadioTargets(node Node, definitions *[]string) {
	switch v := node.(type) {
	case *Document:
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *Heading:
		collectRadioTargetsInObjects(v.Title, definitions)
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *Section:
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *Paragraph:
		collectRadioTargetsInObjects(v.Objects, definitions)
	case *PlainList:
		for _, item := range v.Items {
			collectRadioTargets(item, definitions)
		}
	case *Item:
		collectRadioTargetsInObjects(v.Tag, definitions)
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *Table:
		for _, row := range v.Rows {
			collectRadioTargets(row, definitions)
		}
	case *TableRow:
		for _, cell := range v.Cells {
			collectRadioTargets(cell, definitions)
		}
	case *TableCell:
		collectRadioTargetsInObjects(v.Objects, definitions)
	case *FootnoteDefinition:
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *PropertyDrawer:
		for _, prop := range v.Properties {
			collectRadioTargets(prop, definitions)
		}
	case *Drawer:
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *Block:
		for _, child := range v.Children {
			collectRadioTargets(child, definitions)
		}
	case *RadioTarget:
		*definitions = append(*definitions, v.Value)
	case *Bold:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *Italic:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *Underline:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *StrikeThrough:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *Subscript:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *Superscript:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *FootnoteReference:
		collectRadioTargetsInObjects(v.Children, definitions)
	case *Link:
		collectRadioTargetsInObjects(v.Description, definitions)
	}
}

func collectRadioTargetsInObjects(objects []InlineObject, definitions *[]string) {
	for _, obj := range objects {
		collectRadioTargets(obj, definitions)
	}
}

func buildRadioPatterns(definitions []string) []radioPattern {
	seen := make(map[string]bool)
	var patterns []radioPattern
	for _, definition := range definitions {
		pattern, ok := makeRadioPattern(definition)
		if !ok || seen[pattern.key] {
			continue
		}
		seen[pattern.key] = true
		patterns = append(patterns, pattern)
	}
	sort.SliceStable(patterns, func(i, j int) bool {
		return len(patterns[i].key) > len(patterns[j].key)
	})
	return patterns
}

func makeRadioPattern(definition string) (radioPattern, bool) {
	var pattern radioPattern
	var key strings.Builder
	for i := 0; i < len(definition); {
		if isOrgWhitespace(definition[i]) {
			for i < len(definition) && isOrgWhitespace(definition[i]) {
				i++
			}
			if len(pattern.parts) > 0 && !pattern.parts[len(pattern.parts)-1].whitespace {
				pattern.parts = append(pattern.parts, radioPatternPart{whitespace: true})
				key.WriteByte(' ')
			}
			continue
		}
		start := i
		for i < len(definition) && !isOrgWhitespace(definition[i]) {
			i++
		}
		text := definition[start:i]
		pattern.parts = append(pattern.parts, radioPatternPart{text: text})
		key.WriteString(asciiLower(text))
	}
	if len(pattern.parts) == 0 || pattern.parts[len(pattern.parts)-1].whitespace {
		return radioPattern{}, false
	}
	pattern.key = key.String()
	return pattern, true
}

func activateRadioTargetsInNode(node Node, patterns []radioPattern) {
	switch v := node.(type) {
	case *Document:
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	case *Heading:
		v.Title = activateRadioTargetsInObjects(v.Title, patterns)
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	case *Section:
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	case *Paragraph:
		v.Objects = activateRadioTargetsInObjects(v.Objects, patterns)
	case *PlainList:
		for _, item := range v.Items {
			activateRadioTargetsInNode(item, patterns)
		}
	case *Item:
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	case *Table:
		for _, row := range v.Rows {
			activateRadioTargetsInNode(row, patterns)
		}
	case *TableRow:
		for _, cell := range v.Cells {
			activateRadioTargetsInNode(cell, patterns)
		}
	case *TableCell:
		v.Objects = activateRadioTargetsInObjects(v.Objects, patterns)
	case *FootnoteDefinition:
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	case *Drawer:
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	case *Block:
		for _, child := range v.Children {
			activateRadioTargetsInNode(child, patterns)
		}
	}
}

func activateRadioTargetsInObjects(objects []InlineObject, patterns []radioPattern) []InlineObject {
	var out []InlineObject
	for _, obj := range objects {
		switch v := obj.(type) {
		case *PlainText:
			out = append(out, activateRadioTargetsInPlainText(v, patterns)...)
		case *Bold:
			v.Children = activateRadioTargetsInObjects(v.Children, patterns)
			out = append(out, v)
		case *Italic:
			v.Children = activateRadioTargetsInObjects(v.Children, patterns)
			out = append(out, v)
		case *Underline:
			v.Children = activateRadioTargetsInObjects(v.Children, patterns)
			out = append(out, v)
		case *StrikeThrough:
			v.Children = activateRadioTargetsInObjects(v.Children, patterns)
			out = append(out, v)
		case *Subscript:
			v.Children = activateRadioTargetsInObjects(v.Children, patterns)
			out = append(out, v)
		case *FootnoteReference:
			v.Children = activateRadioTargetsInObjects(v.Children, patterns)
			out = append(out, v)
		default:
			out = append(out, obj)
		}
	}
	return out
}

func activateRadioTargetsInPlainText(pt *PlainText, patterns []radioPattern) []InlineObject {
	raw := plainTextRaw(pt)
	if raw == "" {
		return []InlineObject{pt}
	}
	var out []InlineObject
	segStart := 0
	matched := false
	for i := 0; i < len(raw); {
		consumed := matchRadioPatternAt(raw, i, patterns)
		if consumed == 0 {
			i++
			continue
		}
		appendPlainTextSegment(&out, raw[segStart:i], pt.Begin+segStart)
		match := raw[i : i+consumed]
		postBlank := objectPostBlankLen(raw[i+consumed:])
		out = append(out, &Link{
			Span:        spanWithContents(pt.Begin+i, pt.Begin+i, pt.Begin+i+consumed, pt.Begin+i+consumed+postBlank),
			Subtype:     LinkPlain,
			Path:        match,
			Description: []InlineObject{makePlainText(match, pt.Begin+i)},
			Raw:         match,
		})
		if postBlank > 0 {
			SpanOf(out[len(out)-1]).PostBlank = postBlank
		}
		i += consumed + postBlank
		segStart = i
		matched = true
	}
	if !matched {
		return []InlineObject{pt}
	}
	appendPlainTextSegment(&out, raw[segStart:], pt.Begin+segStart)
	return out
}

func matchRadioPatternAt(text string, start int, patterns []radioPattern) int {
	if isBoundaryWordBefore(text, start) {
		return 0
	}
	best := 0
	for _, pattern := range patterns {
		consumed := matchSingleRadioPattern(text, start, pattern)
		if consumed > best {
			best = consumed
		}
	}
	return best
}

func matchSingleRadioPattern(text string, start int, pattern radioPattern) int {
	pos := start
	for _, part := range pattern.parts {
		if part.whitespace {
			if pos >= len(text) || !isOrgWhitespace(text[pos]) {
				return 0
			}
			for pos < len(text) && isOrgWhitespace(text[pos]) {
				pos++
			}
			continue
		}
		if !matchASCIIInsensitive(text, pos, part.text) {
			return 0
		}
		pos += len(part.text)
	}
	if isBoundaryWordAt(text, pos) {
		return 0
	}
	return pos - start
}

func matchASCIIInsensitive(text string, start int, pattern string) bool {
	if start+len(pattern) > len(text) {
		return false
	}
	for i := 0; i < len(pattern); i++ {
		if asciiFold(text[start+i]) != asciiFold(pattern[i]) {
			return false
		}
	}
	return true
}

func appendPlainTextSegment(out *[]InlineObject, raw string, begin int) {
	if raw == "" || canonWhitespace(raw) == "" {
		return
	}
	*out = append(*out, makePlainText(raw, begin))
}

func plainTextRaw(pt *PlainText) string {
	if pt.Raw != "" {
		return pt.Raw
	}
	return pt.Text
}

func asciiLower(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte(asciiFold(s[i]))
	}
	return b.String()
}

func asciiFold(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}
