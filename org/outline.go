package org

// Parse parses Org source into a document tree.
func Parse(source string) *Document {
	return ParseDocument(source)
}

// ParseDocument parses Org source into a document tree.
func ParseDocument(source string) *Document {
	return ParseOutline(source)
}

// ParseOutline parses Org headings with standard outline nesting plus section
// bodies under the document or their owning heading.
func ParseOutline(source string) *Document {
	doc := &Document{}
	var stack []*Heading
	sectionStart := -1
	sectionEnd := 0

	flushSection := func() {
		if sectionStart < 0 {
			return
		}
		if !hasNonBlank(source[sectionStart:sectionEnd]) {
			sectionStart = -1
			return
		}
		section := parseSectionBody(source[sectionStart:sectionEnd])
		if len(stack) == 0 {
			doc.Section = section
		} else {
			stack[len(stack)-1].Section = section
		}
		sectionStart = -1
	}

	for pos := 0; pos < len(source); {
		line, next := nextLine(source, pos)
		level, title, ok := parseHeadingLine(line)
		if ok {
			flushSection()
			heading := &Heading{Level: level}
			if title != "" {
				heading.Title = parseObjects(title)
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
		} else {
			if sectionStart < 0 {
				sectionStart = pos
			}
			sectionEnd = pos + len(line)
		}
		pos = next
	}
	flushSection()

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
	return level, trimOrgRight(line[level+1:]), true
}

func parseSectionBody(body string) *Section {
	section := &Section{}
	paragraphStart := -1
	paragraphEnd := 0

	flushParagraph := func() {
		if paragraphStart < 0 {
			return
		}
		text := trimOrgSpace(body[paragraphStart:paragraphEnd])
		section.Paragraphs = append(section.Paragraphs, &Paragraph{
			Objects: parseObjects(text),
		})
		paragraphStart = -1
	}

	for pos := 0; pos < len(body); {
		line, next := nextLine(body, pos)
		if isBlankLine(line) {
			flushParagraph()
		} else {
			if paragraphStart < 0 {
				paragraphStart = pos
			}
			paragraphEnd = pos + len(line)
		}
		pos = next
	}
	flushParagraph()

	return section
}

func isBlankLine(line string) bool {
	for i := 0; i < len(line); i++ {
		if !isOrgWhitespace(line[i]) {
			return false
		}
	}
	return true
}

func hasNonBlank(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isOrgWhitespace(s[i]) {
			return true
		}
	}
	return false
}
