package org

import "strings"

// Parse parses Org source into a heading-only outline document.
func Parse(source string) *Document {
	return ParseOutline(source)
}

// ParseDocument parses Org source into a heading-only outline document.
func ParseDocument(source string) *Document {
	return ParseOutline(source)
}

// ParseOutline parses Org headings and their standard outline nesting.
func ParseOutline(source string) *Document {
	doc := &Document{}
	var stack []*Heading

	for pos := 0; pos < len(source); {
		line, next := nextLine(source, pos)
		level, title, ok := parseHeadingLine(line)
		if ok {
			heading := &Heading{Level: level}
			if title != "" {
				heading.Title = []InlineObject{&PlainText{Text: title}}
			}

			for len(stack) > 0 && stack[len(stack)-1].Level >= level {
				stack = stack[:len(stack)-1]
			}
			if len(stack) == 0 {
				doc.Headings = append(doc.Headings, heading)
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, heading)
			}
			stack = append(stack, heading)
		}
		pos = next
	}

	return doc
}

func nextLine(source string, pos int) (line string, next int) {
	end := pos
	for end < len(source) && source[end] != '\n' {
		end++
	}
	if end < len(source) {
		return source[pos:end], end + 1
	}
	return source[pos:end], end
}

func parseHeadingLine(line string) (level int, title string, ok bool) {
	for level < len(line) && line[level] == '*' {
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return 0, "", false
	}
	return level, collapseWhitespace(line[level+1:]), true
}

func collapseWhitespace(s string) string {
	var b strings.Builder
	pendingSpace := false
	wrote := false

	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\r':
			if wrote {
				pendingSpace = true
			}
		default:
			if pendingSpace {
				b.WriteByte(' ')
				pendingSpace = false
			}
			b.WriteByte(s[i])
			wrote = true
		}
	}

	return b.String()
}
