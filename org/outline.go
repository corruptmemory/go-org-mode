package org

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

var defaultTodoKeywords = []string{"TODO", "DONE"}

// Parse parses Org source into a document tree.
func Parse(source string) *Document {
	return ParseDocument(source)
}

// ParseDocument parses Org source into a document tree.
func ParseDocument(source string) *Document {
	doc := &Document{Span: spanWithContents(0, 0, len(source), len(source))}
	doc.ContentsBegin = firstNonBlankLineStart(source)
	todoKeywords := collectTodoKeywords(source)
	var stack []*Heading
	sectionStart := -1
	sectionEnd := 0

	closeHeadings := func(end int, level int) {
		for len(stack) > 0 && stack[len(stack)-1].Level >= level {
			h := stack[len(stack)-1]
			h.End = end
			if len(h.Children) > 0 {
				h.ContentsEnd = end
			} else {
				if h.ContentsBegin >= 0 {
					h.PostBlank = blankLineCount(source[h.ContentsBegin:end])
				}
				h.ContentsBegin = -1
				h.ContentsEnd = -1
			}
			stack = stack[:len(stack)-1]
		}
	}
	flushSection := func() {
		if sectionStart < 0 || !hasNonBlank(source[sectionStart:sectionEnd]) {
			sectionStart = -1
			return
		}
		sectionBegin := sectionStart + firstNonBlankLineStart(source[sectionStart:sectionEnd])
		section := &Section{Span: spanWithContents(sectionBegin, sectionBegin, sectionEnd, sectionEnd)}
		body := source[sectionBegin:sectionEnd]
		trailingNewline := sectionEnd < len(source) && source[sectionEnd] == '\n'
		parseSectionBody(&section.Children, body, sectionBegin, source, len(stack) > 0 && sectionBegin == sectionStart, trailingNewline)
		if len(stack) == 0 {
			doc.Children = append(doc.Children, section)
		} else {
			h := stack[len(stack)-1]
			if len(h.Children) == 0 {
				h.ContentsBegin = section.Begin
			}
			h.Children = append(h.Children, section)
		}
		sectionStart = -1
	}

	for pos := 0; pos < len(source); {
		line, next := nextLine(source, pos)
		level, after, ok := parseHeadingStart(line)
		if ok {
			flushSection()
			closeHeadings(pos, level)
			heading := parseHeadline(line, pos, next, level, after, todoKeywords)
			if len(stack) == 0 {
				doc.Children = append(doc.Children, heading)
			} else {
				parent := stack[len(stack)-1]
				parent.Children = append(parent.Children, heading)
			}
			stack = append(stack, heading)
		} else {
			if sectionStart < 0 {
				sectionStart = pos
			}
			sectionEnd = next
		}
		pos = next
	}
	flushSection()
	closeHeadings(len(source), 0)
	activateRadioTargets(doc)
	return doc
}

func parseHeadingStart(line string) (level int, after int, ok bool) {
	for level < len(line) && line[level] == '*' {
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return 0, 0, false
	}
	return level, level + 1, true
}

func collectTodoKeywords(source string) []string {
	var out []string
	inBlock := false
	blockType := ""
	for pos := 0; pos < len(source); {
		line, next := nextLine(source, pos)
		if inBlock {
			if isBlockEnd(line, blockType) {
				inBlock = false
			}
			pos = next
			continue
		}
		if ok, typ, _ := parseBlockBegin(line); ok {
			inBlock = true
			blockType = typ
			pos = next
			continue
		}
		if ok, key, value := parseKeywordLine(line); ok && (equalCI(key, "TODO") || equalCI(key, "SEQ_TODO") || equalCI(key, "TYP_TODO")) {
			addTodoWords(&out, value)
		}
		pos = next
	}
	if len(out) == 0 {
		out = append(out, defaultTodoKeywords...)
	}
	return out
}

func addTodoWords(out *[]string, value string) {
	for _, word := range strings.Fields(value) {
		if word == "|" {
			continue
		}
		if idx := strings.IndexByte(word, '('); idx >= 0 {
			word = word[:idx]
		}
		if word != "" {
			*out = append(*out, word)
		}
	}
}

func parseHeadline(line string, lineStart int, nextLineStart int, level int, after int, todoKeywords []string) *Heading {
	lineEnd := lineStart + len(line)
	h := &Heading{Level: level}
	h.Span = noContentSpan(lineStart, lineEnd)
	h.ContentsBegin = -1
	h.ContentsEnd = -1
	restStart := lineStart + after
	rest := trimOrgRight(line[after:])
	rest = takeTrailingTags(rest, &h.Tags)
	word, wordEnd := firstWord(rest)
	for _, todo := range todoKeywords {
		if word == todo {
			h.Todo = todo
			left := leadingOrgWhitespaceBytes(rest[wordEnd:])
			restStart += wordEnd + left
			rest = rest[wordEnd+left:]
			break
		}
	}
	if pr, prEnd, ok := parsePriority(rest); ok {
		h.Priority = pr
		left := leadingOrgWhitespaceBytes(rest[prEnd:])
		restStart += prEnd + left
		rest = rest[prEnd+left:]
	}
	commentWord, commentEnd := firstWord(rest)
	if commentWord == "COMMENT" {
		h.Commented = true
		left := leadingOrgWhitespaceBytes(rest[commentEnd:])
		restStart += commentEnd + left
		rest = rest[commentEnd+left:]
	}
	title := trimOrgRight(rest)
	if title != "" {
		h.Title = parseHeadingTitleObjects(title, restStart)
	}
	h.ContentsBegin = nextLineStart
	h.ContentsEnd = h.ContentsBegin
	return h
}

func firstWord(s string) (string, int) {
	i := 0
	for i < len(s) && s[i] != ' ' && s[i] != '\t' {
		i++
	}
	return s[:i], i
}

func parsePriority(s string) (string, int, bool) {
	if len(s) < 4 || s[0] != '[' || s[1] != '#' {
		return "", 0, false
	}
	i := 2
	if i+1 < len(s) && s[i] >= 'A' && s[i] <= 'Z' && s[i+1] == ']' {
		return string(s[i]), i + 2, true
	}
	n := 0
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
		digits++
	}
	if digits > 0 && i < len(s) && s[i] == ']' && n <= 64 {
		return strconv.Itoa(n), i + 1, true
	}
	return "", 0, false
}

func parseHeadingTitleObjects(s string, base int) []InlineObject {
	var out []InlineObject
	seg := 0
	found := false
	for i := 0; i < len(s); i++ {
		if s[i] != '[' || (i > 0 && !isOrgWhitespace(s[i-1])) {
			continue
		}
		end, ok := headingStatisticsCookieEnd(s, i)
		if !ok || (end < len(s) && !isOrgWhitespace(s[end])) {
			continue
		}
		out = append(out, parseObjects(s[seg:i], base+seg)...)
		seg = end
		found = true
		i = end - 1
	}
	if !found {
		return parseObjects(s, base)
	}
	out = append(out, parseObjects(s[seg:], base+seg)...)
	return out
}

func headingStatisticsCookieEnd(s string, i int) (int, bool) {
	p := i + 1
	if p >= len(s) || !isDigit(s[p]) {
		return 0, false
	}
	for p < len(s) && isDigit(s[p]) {
		p++
	}
	if p >= len(s) {
		return 0, false
	}
	if s[p] == '%' {
		p++
		return p + 1, p < len(s) && s[p] == ']'
	}
	if s[p] != '/' {
		return 0, false
	}
	p++
	if p >= len(s) || !isDigit(s[p]) {
		return 0, false
	}
	for p < len(s) && isDigit(s[p]) {
		p++
	}
	return p + 1, p < len(s) && s[p] == ']'
}

func takeTrailingTags(s string, tags *[]string) string {
	end := len(s)
	for end > 0 && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	if end == 0 || s[end-1] != ':' {
		return s
	}
	j := end - 1
	valid := false
	for j > 0 {
		r, size := lastRuneBefore(s, j)
		if r == ':' {
			valid = true
			j -= size
			continue
		}
		if isTagCharRune(r) {
			j -= size
			continue
		}
		break
	}
	if !valid {
		return s
	}
	tagRegion := s[j:end]
	var parsed []string
	seg := 1
	for k := 1; k < len(tagRegion); k++ {
		if tagRegion[k] == ':' {
			if k > seg {
				parsed = append(parsed, tagRegion[seg:k])
			}
			seg = k + 1
		}
	}
	*tags = parsed
	return trimOrgRight(s[:j])
}

func parseSectionBody(children *[]Node, body string, base int, source string, planningAllowed bool, bodyTrailingNewline bool) {
	pos := 0
	paraStart := -1
	paraEnd := 0
	pendingAffiliated := pendingAffiliatedStack{}
	propertyDrawerAllowed := planningAllowed

	clearPending := func() {
		pendingAffiliated = pendingAffiliatedStack{}
	}
	flushPara := func() {
		if paraStart < 0 {
			return
		}
		raw := body[paraStart:paraEnd]
		spanLeft := leadingBlankLineBytes(raw)
		objectLeft := leadingOrgWhitespaceBytes(raw)
		objectRight := trailingLineBreakBytes(raw)
		begin := base + paraStart + spanLeft
		end := base + paraEnd
		paragraph := &Paragraph{
			Span:    spanWithContents(begin, begin, end, end),
			Objects: parseObjects(raw[objectLeft:len(raw)-objectRight], base+paraStart+objectLeft),
		}
		attachAffiliated(paragraph, pendingAffiliated)
		*children = append(*children, paragraph)
		paraStart = -1
		clearPending()
	}

	if planningAllowed && len(body) > 0 {
		line0, next0 := nextLine(body, 0)
		if isPlanningLine(line0) {
			*children = append(*children, parsePlanningLine(line0, base))
			pos = next0
		}
	}

	for pos < len(body) {
		line, next := nextLine(body, pos)
		if parseItemHeader(line).ok {
			propertyDrawerAllowed = false
			flushPara()
			pos = parsePlainList(children, body, base, source, pos)
			attachAffiliatedToLast(children, pendingAffiliated)
			clearPending()
			continue
		}
		if isTableLine(line) {
			propertyDrawerAllowed = false
			flushPara()
			pos = parseTable(children, body, base, source, pos)
			attachAffiliatedToLast(children, pendingAffiliated)
			clearPending()
			continue
		}
		if ok, label, contentOff := parseFootnoteDefStart(line); ok {
			propertyDrawerAllowed = false
			flushPara()
			pos = buildFootnoteDef(children, body, base, source, label, pos, pos+contentOff)
			attachAffiliatedToLast(children, pendingAffiliated)
			clearPending()
			continue
		}
		if isClockLine(line) {
			propertyDrawerAllowed = false
			flushPara()
			*children = append(*children, &Clock{Span: noContentSpan(base+pos, base+pos+len(line))})
			pos = next
			clearPending()
			continue
		}
		if isFixedWidthLine(line) {
			propertyDrawerAllowed = false
			flushPara()
			start := pos
			p := pos
			for p < len(body) {
				l2, n2 := nextLine(body, p)
				if !isFixedWidthLine(l2) {
					break
				}
				p = n2
			}
			fixed := &FixedWidth{Span: noContentSpan(base+start, base+p), Value: body[start:p]}
			attachAffiliated(fixed, pendingAffiliated)
			*children = append(*children, fixed)
			pos = p
			clearPending()
			continue
		}
		if isHorizontalRuleLine(line) {
			propertyDrawerAllowed = false
			flushPara()
			rule := &HorizontalRule{Span: noContentSpan(base+pos, base+pos+len(line))}
			attachAffiliated(rule, pendingAffiliated)
			*children = append(*children, rule)
			pos = next
			clearPending()
			continue
		}
		if ok, btype, bparams := parseBlockBegin(line); ok {
			propertyDrawerAllowed = false
			contentStart := next
			contentEnd := -1
			afterEnd := -1
			for p := next; p < len(body); {
				l2, n2 := nextLine(body, p)
				if isBlockEnd(l2, btype) {
					contentEnd = p
					afterEnd = n2
					break
				}
				p = n2
			}
			if afterEnd >= 0 {
				flushPara()
				block := buildBlock(body, base, source, btype, bparams, pos, contentStart, contentEnd, afterEnd)
				attachAffiliated(block, pendingAffiliated)
				*children = append(*children, block)
				pos = afterEnd
				clearPending()
				continue
			}
		}
		if ok, dname := parseDrawerStart(line); ok {
			contentStart := next
			contentEnd := -1
			afterEnd := -1
			for p := next; p < len(body); {
				l2, n2 := nextLine(body, p)
				if isDrawerEnd(l2) {
					contentEnd = p
					afterEnd = n2
					break
				}
				p = n2
			}
			if contentEnd >= 0 {
				isPropertyDrawer := propertyDrawerAllowed && equalCI(dname, "PROPERTIES")
				propertyDrawerAllowed = false
				flushPara()
				drawer := buildDrawer(body, base, source, dname, pos, contentStart, contentEnd, afterEnd, isPropertyDrawer)
				attachAffiliated(drawer, pendingAffiliated)
				*children = append(*children, drawer)
				pos = afterEnd
				clearPending()
				continue
			}
		}
		if name := latexEnvBeginName(line); name != "" {
			propertyDrawerAllowed = false
			afterEnd := -1
			for p := next; p < len(body); {
				l2, n2 := nextLine(body, p)
				if latexEnvEndMatches(l2, name) {
					afterEnd = n2
					break
				}
				p = n2
			}
			if afterEnd >= 0 {
				flushPara()
				value := body[pos:afterEnd]
				if afterEnd == len(body) && bodyTrailingNewline {
					value += "\n"
				}
				latex := &LatexEnvironment{Span: noContentSpan(base+pos, base+afterEnd), Value: value}
				attachAffiliated(latex, pendingAffiliated)
				*children = append(*children, latex)
				pos = afterEnd
				clearPending()
				continue
			}
		}
		if ok, _ := isCommentLine(line); ok {
			propertyDrawerAllowed = false
			flushPara()
			var parts []string
			start := pos
			for p := pos; p < len(body); {
				l2, n2 := nextLine(body, p)
				ok2, off := isCommentLine(l2)
				if !ok2 {
					break
				}
				parts = append(parts, l2[off:])
				p = n2
				pos = p
			}
			*children = append(*children, &Comment{Span: noContentSpan(base+start, base+pos), Value: strings.Join(parts, "\n")})
			continue
		}
		if isBlankLine(line) {
			propertyDrawerAllowed = false
			flushPara()
			extendPostBlankOnLast(children, base+next, 1)
			pos = next
			continue
		}
		if ok, key, value := parseKeywordLine(line); ok {
			propertyDrawerAllowed = false
			if isAffiliatedKeyword(key) {
				flushPara()
				p := pos
				absorbed := false
				for p < len(body) {
					l2, n2 := nextLine(body, p)
					ok2, k2, _ := parseKeywordLine(l2)
					if !(ok2 && isAffiliatedKeyword(k2)) {
						break
					}
					p = n2
				}
				if p < len(body) {
					la, _ := nextLine(body, p)
					absorbed = affiliatedStackCanAttachToLine(la)
				}
				if absorbed {
					pendingAffiliated = collectPendingAffiliated(body, pos, p, base)
				} else {
					if affiliatedStackShouldBeParagraph(body, pos, p) {
						raw := body[pos:p]
						spanLeft := leadingBlankLineBytes(raw)
						objectLeft := leadingOrgWhitespaceBytes(raw)
						objectRight := trailingLineBreakBytes(raw)
						begin := base + pos + spanLeft
						end := base + p
						*children = append(*children, &Paragraph{
							Span:    spanWithContents(begin, begin, end, end),
							Objects: parseObjects(raw[objectLeft:len(raw)-objectRight], base+pos+objectLeft),
						})
					} else {
						for q := pos; q < p; {
							l2, n2 := nextLine(body, q)
							_, k2, v2 := parseKeywordLine(l2)
							*children = append(*children, &Keyword{Span: noContentSpan(base+q, base+n2), Key: strings.ToUpper(k2), Value: v2})
							q = n2
						}
					}
					clearPending()
				}
				pos = p
				continue
			}
			flushPara()
			keyword := &Keyword{Span: noContentSpan(base+pos, base+next), Key: strings.ToUpper(key), Value: value}
			attachAffiliated(keyword, pendingAffiliated)
			*children = append(*children, keyword)
			clearPending()
			pos = next
			continue
		}
		if pendingAffiliated.active {
			// The metadata is canonical-invisible; the next real element consumes it.
		}
		propertyDrawerAllowed = false
		if paraStart < 0 {
			paraStart = pos
		}
		paraEnd = next
		pos = next
	}
	flushPara()
}

type pendingAffiliatedStack struct {
	active bool
	begin  int
	Affiliated
}

type affiliatedNode interface {
	affiliation() *Affiliated
}

func collectPendingAffiliated(body string, start int, end int, base int) pendingAffiliatedStack {
	pending := pendingAffiliatedStack{active: true, begin: base + start}
	for q := start; q < end; {
		line, next := nextLine(body, q)
		ok, key, value, valueOff := parseKeywordLineWithValueOffset(line)
		if !ok {
			q = next
			continue
		}
		switch keyBase := affiliatedKeywordBase(key); {
		case isAffiliatedNameKeyword(keyBase):
			pending.HasName = true
			pending.Name = value
		case equalCI(keyBase, "CAPTION"):
			if !pending.HasCaption {
				pending.HasCaption = true
				pending.Caption = parseObjects(value, base+q+valueOff)
			}
		case isAttrKeywordKey(key):
			pending.Attrs = append(pending.Attrs, AttrLine{
				Backend: strings.ToLower(key[len("ATTR_"):]),
				Value:   value,
			})
		}
		q = next
	}
	return pending
}

func isAffiliatedNameKeyword(key string) bool {
	for _, nameKey := range []string{"DATA", "LABEL", "NAME", "RESNAME", "SOURCE", "SRCNAME", "TBLNAME"} {
		if equalCI(key, nameKey) {
			return true
		}
	}
	return false
}

func attachAffiliated(node Node, pending pendingAffiliatedStack) {
	if !pending.active {
		return
	}
	span := SpanOf(node)
	if pending.begin < span.Begin {
		span.PostAffiliated = span.Begin
		span.Begin = pending.begin
	}
	affiliated, ok := node.(affiliatedNode)
	if !ok {
		return
	}
	*affiliated.affiliation() = pending.Affiliated
}

func attachAffiliatedToLast(children *[]Node, pending pendingAffiliatedStack) {
	if len(*children) == 0 {
		return
	}
	attachAffiliated((*children)[len(*children)-1], pending)
}

func extendPostBlankOnLast(children *[]Node, end int, blankLines int) {
	if len(*children) == 0 {
		return
	}
	span := SpanOf((*children)[len(*children)-1])
	if end > span.End {
		span.End = end
	}
	span.PostBlank += blankLines
}

func affiliatedStackCanAttachToLine(line string) bool {
	if isBlankLine(line) {
		return false
	}
	if ok, _ := isCommentLine(line); ok {
		return false
	}
	return !isClockLine(line)
}

func buildBlock(body string, base int, source string, btype string, params string, blockStart int, contentStart int, contentEnd int, afterEnd int) *Block {
	block := &Block{
		Span: spanWithContents(base+blockStart, base+contentStart, base+contentEnd, base+afterEnd),
		Type: strings.ToLower(btype),
	}
	content := body[contentStart:contentEnd]
	switch block.Type {
	case "src":
		block.Span = noContentSpan(base+blockStart, base+afterEnd)
		block.Parameter = firstToken(params)
		block.Value = unescapeLiteralBlockContent(content)
	case "example":
		block.Span = noContentSpan(base+blockStart, base+afterEnd)
		block.Value = unescapeLiteralBlockContent(content)
	case "export":
		block.Span = noContentSpan(base+blockStart, base+afterEnd)
		block.Parameter = strings.ToUpper(firstToken(params))
		block.Value = content
	case "comment":
		block.Span = noContentSpan(base+blockStart, base+afterEnd)
		block.Value = content
	case "verse":
		for _, obj := range parseObjects(content, base+contentStart) {
			block.Children = append(block.Children, obj)
		}
	case "quote", "center":
		parseSectionBody(&block.Children, content, base+contentStart, source, false, false)
	default:
		parseSectionBody(&block.Children, content, base+contentStart, source, false, false)
	}
	return block
}

func buildDrawer(body string, base int, source string, name string, drawerStart int, contentStart int, contentEnd int, afterEnd int, propertyDrawer bool) Node {
	if propertyDrawer {
		pd := &PropertyDrawer{Span: spanWithContents(base+drawerStart, base+contentStart, base+contentEnd, base+afterEnd)}
		for p := contentStart; p < contentEnd; {
			line, next := nextLine(body, p)
			if ok, key, value := parseNodeProperty(line); ok {
				pd.Properties = append(pd.Properties, &NodeProperty{Span: noContentSpan(base+p, base+next), Key: key, Value: value})
			}
			p = next
		}
		if len(pd.Properties) == 0 {
			pd.ContentsBegin = -1
			pd.ContentsEnd = -1
		}
		return pd
	}
	dr := &Drawer{Name: name, Span: spanWithContents(base+drawerStart, base+contentStart, base+contentEnd, base+afterEnd)}
	parseSectionBody(&dr.Children, body[contentStart:contentEnd], base+contentStart, source, false, false)
	if len(dr.Children) == 0 {
		dr.ContentsBegin = -1
		dr.ContentsEnd = -1
	}
	return dr
}

func unescapeLiteralBlockContent(content string) string {
	var b strings.Builder
	for pos := 0; pos < len(content); {
		line, next := nextLine(content, pos)
		hadNewline := next > pos+len(line)
		if isCommaEscapedBlockLine(line) {
			line = line[1:]
		}
		b.WriteString(line)
		if hadNewline {
			b.WriteByte('\n')
		}
		pos = next
	}
	return b.String()
}

func isCommaEscapedBlockLine(line string) bool {
	if len(line) == 0 || line[0] != ',' {
		return false
	}
	i := 1
	for i < len(line) && line[i] == ',' {
		i++
	}
	return i < len(line) && (line[i] == '*' || (line[i] == '#' && i+1 < len(line) && line[i+1] == '+'))
}

type itemHeader struct {
	ok         bool
	indent     int
	bullet     string
	ordered    bool
	counter    int
	checkbox   CheckboxKind
	hasTag     bool
	tagText    string
	tagOff     int
	contentOff int
}

func parseItemHeader(line string) itemHeader {
	h := itemHeader{counter: -1}
	var i int
	h.indent, i = leadingListIndentOffset(line)
	if i >= len(line) {
		return h
	}
	bulletStart := i
	c := line[i]
	if c == '-' || c == '+' || c == '*' {
		if c == '*' && h.indent == 0 {
			return h
		}
		if i+1 < len(line) && !isOrgHorizontalWhitespace(line[i+1]) {
			return h
		}
		i++
	} else if c >= '0' && c <= '9' {
		for i < len(line) && line[i] >= '0' && line[i] <= '9' {
			i++
		}
		if i >= len(line) || (line[i] != '.' && line[i] != ')') {
			return h
		}
		i++
		if i < len(line) && !isOrgHorizontalWhitespace(line[i]) {
			return h
		}
		h.ordered = true
	} else {
		return h
	}
	if i < len(line) && isOrgHorizontalWhitespace(line[i]) {
		i++
	}
	h.bullet = line[bulletStart:i]
	h.ok = true

	k := i
	for k < len(line) && isOrgHorizontalWhitespace(line[k]) {
		k++
	}
	if k+2 < len(line) && line[k] == '[' && line[k+1] == '@' {
		m := k + 2
		n := 0
		digits := 0
		for m < len(line) && line[m] >= '0' && line[m] <= '9' {
			n = n*10 + int(line[m]-'0')
			m++
			digits++
		}
		if digits > 0 && m < len(line) && line[m] == ']' {
			h.counter = n
			i = m + 1
			if i < len(line) && isOrgHorizontalWhitespace(line[i]) {
				i++
			}
		}
	}

	k = i
	for k < len(line) && isOrgHorizontalWhitespace(line[k]) {
		k++
	}
	if k+2 < len(line) && line[k] == '[' && line[k+2] == ']' {
		switch line[k+1] {
		case ' ':
			h.checkbox = CheckboxOff
			i = k + 3
		case 'X', 'x':
			h.checkbox = CheckboxOn
			i = k + 3
		case '-':
			h.checkbox = CheckboxTrans
			i = k + 3
		}
		if i == k+3 && i < len(line) && isOrgHorizontalWhitespace(line[i]) {
			i++
		}
	}

	if !h.ordered {
		if found, tagEnd, contentOff := findTagSep(line[i:]); found {
			h.hasTag = true
			h.tagOff = i
			h.tagText = line[i : i+tagEnd]
			i += contentOff
		}
	}
	h.contentOff = i
	return h
}

func leadingListIndentOffset(line string) (int, int) {
	indent := 0
	i := 0
	for i < len(line) {
		switch line[i] {
		case ' ':
			indent++
		case '\t':
			indent += 8
		default:
			return indent, i
		}
		i++
	}
	return indent, i
}

func leadingListIndent(line string) int {
	indent, _ := leadingListIndentOffset(line)
	return indent
}

func isOrgHorizontalWhitespace(c byte) bool {
	return c == ' ' || c == '\t'
}

func findTagSep(s string) (bool, int, int) {
	for i := 1; i+1 < len(s); i++ {
		if s[i] == ':' && s[i+1] == ':' && s[i-1] == ' ' {
			if i+2 >= len(s) {
				return true, i - 1, len(s)
			}
			if s[i+2] == ' ' {
				return true, i - 1, i + 3
			}
		}
	}
	return false, 0, 0
}

func leadingSpaces(line string) int {
	i := 0
	for i < len(line) && line[i] == ' ' {
		i++
	}
	return i
}

func findListRegionEnd(body string, start int, baseIndent int) int {
	pos := start
	lastEnd := start
	for pos < len(body) {
		line, next := nextLine(body, pos)
		if isBlankLine(line) {
			blanks := 1
			p := next
			for p < len(body) {
				l2, n2 := nextLine(body, p)
				if !isBlankLine(l2) {
					break
				}
				blanks++
				p = n2
			}
			if blanks >= 2 || p >= len(body) {
				return lastEnd
			}
			after, _ := nextLine(body, p)
			ah := parseItemHeader(after)
			if !(leadingListIndent(after) > baseIndent || (ah.ok && ah.indent == baseIndent)) {
				return lastEnd
			}
			pos = next
			continue
		}
		indent := leadingListIndent(line)
		if indent < baseIndent {
			return lastEnd
		}
		if indent == baseIndent && !parseItemHeader(line).ok {
			return lastEnd
		}
		lastEnd = next
		pos = next
	}
	return lastEnd
}

func trimTrailingBlankLines(body string, start int, end int) int {
	last := start
	for p := start; p < end; {
		line, next := nextLine(body, p)
		if !isBlankLine(line) {
			last = next
		}
		p = next
	}
	return last
}

func parsePlainList(children *[]Node, body string, base int, source string, start int) int {
	firstLine, _ := nextLine(body, start)
	baseIndent := parseItemHeader(firstLine).indent
	regionEnd := findListRegionEnd(body, start, baseIndent)
	pl := &PlainList{Span: spanWithContents(base+start, base+start, base+regionEnd, base+regionEnd)}
	pos := start
	for pos < regionEnd {
		line, next := nextLine(body, pos)
		h := parseItemHeader(line)
		itemEnd := next
		for p := next; p < regionEnd; {
			l2, n2 := nextLine(body, p)
			h2 := parseItemHeader(l2)
			if h2.ok && h2.indent == baseIndent {
				break
			}
			itemEnd = n2
			p = n2
		}
		contentEnd := trimTrailingBlankLines(body, pos, itemEnd)
		contentStart := pos + h.contentOff
		headerHasContent := hasNonBlank(line[h.contentOff:])
		if !headerHasContent {
			contentStart = next
		}
		item := &Item{
			Span:     spanWithContents(base+pos, base+contentStart, base+contentEnd, base+itemEnd),
			Bullet:   h.bullet,
			Counter:  h.counter,
			Checkbox: h.checkbox,
		}
		item.PostBlank = blankLineCount(body[contentEnd:itemEnd])
		if h.hasTag {
			left := leadingOrgWhitespaceBytes(h.tagText)
			right := trailingOrgWhitespaceBytes(h.tagText)
			tagBegin := base + pos + h.tagOff + left
			item.Tag = parseObjects(h.tagText[left:len(h.tagText)-right], tagBegin)
		}
		if contentStart < contentEnd {
			parseSectionBody(&item.Children, body[contentStart:contentEnd], base+contentStart, source, false, false)
		}
		if len(item.Children) == 0 && !headerHasContent {
			item.ContentsBegin = -1
			item.ContentsEnd = -1
			if next > pos+len(line) {
				item.PostBlank = 1
			}
		}
		pl.Items = append(pl.Items, item)
		pos = itemEnd
	}
	if len(pl.Items) > 0 {
		first := pl.Items[0]
		if len(first.Tag) > 0 {
			pl.Type = ListTypeDescriptive
		} else if len(first.Bullet) > 0 && first.Bullet[0] >= '0' && first.Bullet[0] <= '9' {
			pl.Type = ListTypeOrdered
		} else {
			pl.Type = ListTypeUnordered
		}
	}
	*children = append(*children, pl)
	return regionEnd
}

func isTableLine(line string) bool {
	i := leadingSpaces(line)
	return i < len(line) && line[i] == '|'
}

func isTableRuleLine(line string) bool {
	i := leadingSpaces(line)
	return i+1 < len(line) && line[i] == '|' && line[i+1] == '-'
}

func parseTable(children *[]Node, body string, base int, source string, start int) int {
	regionEnd := start
	for p := start; p < len(body); {
		line, next := nextLine(body, p)
		if !isTableLine(line) {
			break
		}
		regionEnd = next
		p = next
	}
	table := &Table{Span: spanWithContents(base+start, base+start, base+regionEnd, base+regionEnd)}
	for pos := start; pos < regionEnd; {
		line, next := nextLine(body, pos)
		rowEnd := next
		row := &TableRow{Span: noContentSpan(base+pos, base+rowEnd), IsRule: isTableRuleLine(line)}
		if !row.IsRule {
			parseTableCells(row, line, base+pos)
			if len(row.Cells) > 0 {
				row.ContentsBegin = row.Cells[0].Begin
				row.ContentsEnd = row.Cells[len(row.Cells)-1].End
			} else if singleBarOffset(line) >= 0 {
				off := singleBarOffset(line)
				row.ContentsBegin = base + pos + off
				row.ContentsEnd = row.ContentsBegin
			}
		}
		table.Rows = append(table.Rows, row)
		pos = next
	}
	contentsEnd := regionEnd
	for p := regionEnd; p < len(body); {
		line, next := nextLine(body, p)
		if !isTblfmLine(line) {
			break
		}
		regionEnd = next
		p = next
	}
	table.ContentsEnd = base + contentsEnd
	table.End = base + regionEnd
	*children = append(*children, table)
	return regionEnd
}

func parseTableCells(row *TableRow, line string, lineBase int) {
	i := leadingSpaces(line)
	if i >= len(line) || line[i] != '|' {
		return
	}
	if trimOrgSpace(line[i:]) == "|" {
		return
	}
	segStart := i + 1
	e := len(line)
	for e > segStart && (line[e-1] == ' ' || line[e-1] == '\t') {
		e--
	}
	end := len(line)
	if e > segStart && line[e-1] == '|' {
		end = e - 1
	}
	cs := segStart
	for k := segStart; k <= end; k++ {
		if k == end || line[k] == '|' {
			raw := line[cs:k]
			cellBegin := lineBase + cs
			cellEnd := lineBase + k
			if k < len(line) && line[k] == '|' {
				cellEnd++
			}
			if cellEnd <= cellBegin {
				if k < len(line) {
					cellEnd = lineBase + k + 1
				} else if cs > 0 {
					cellBegin = lineBase + cs - 1
				}
			}
			left := leadingOrgWhitespaceBytes(raw)
			cell := &TableCell{Span: noContentSpan(cellBegin, cellEnd)}
			if left < len(raw) {
				right := trailingOrgWhitespaceBytes(raw)
				contentBegin := lineBase + cs + left
				contentEnd := lineBase + k - right
				cell.Span = spanWithContents(cellBegin, contentBegin, contentEnd, cellEnd)
				cell.Objects = parseTableCellObjects(raw[left:len(raw)-right], contentBegin)
			} else {
				content := cellEnd - 1
				if content < cellBegin {
					content = cellBegin
				}
				cell.Span = spanWithContents(cellBegin, content, content, cellEnd)
			}
			row.Cells = append(row.Cells, cell)
			cs = k + 1
		}
	}
}

func singleBarOffset(line string) int {
	i := leadingSpaces(line)
	if trimOrgSpace(line[i:]) != "|" {
		return -1
	}
	return i + 1
}

func isTblfmLine(line string) bool {
	ok, key, _ := parseKeywordLine(line)
	return ok && equalCI(key, "TBLFM")
}

func parseFootnoteDefStart(line string) (bool, string, int) {
	if len(line) < 5 || !strings.HasPrefix(line, "[fn:") {
		return false, "", 0
	}
	p := 4
	labelStart := p
	p = scanFootnoteLabel(line, p)
	if p == labelStart || p >= len(line) || line[p] != ']' {
		return false, "", 0
	}
	label := line[labelStart:p]
	p++
	for p < len(line) && isOrgHorizontalWhitespace(line[p]) {
		p++
	}
	return true, label, p
}

func buildFootnoteDef(children *[]Node, body string, base int, source string, label string, beginPos int, contentStart int) int {
	regionEnd := findFootnoteDefRegionEnd(body, beginPos)
	fd := &FootnoteDefinition{
		Span:  spanWithContents(base+beginPos, base+contentStart, base+regionEnd, base+regionEnd),
		Label: label,
	}
	if contentStart < regionEnd {
		firstLine, afterFirst := nextLine(body, beginPos)
		firstLineEnd := beginPos + len(firstLine)
		if contentStart < firstLineEnd {
			firstContent := body[contentStart:firstLineEnd]
			if parseItemHeader(firstContent).ok {
				if hasNonBlank(firstContent) {
					left := leadingOrgWhitespaceBytes(firstContent)
					right := trailingLineBreakBytes(firstContent)
					begin := base + contentStart + left
					end := base + afterFirst
					fd.Children = append(fd.Children, &Paragraph{
						Span:    spanWithContents(begin, begin, end, end),
						Objects: parseObjects(firstContent[left:len(firstContent)-right], begin),
					})
				}
				if afterFirst < regionEnd {
					parseSectionBody(&fd.Children, body[afterFirst:regionEnd], base+afterFirst, source, false, false)
				}
				*children = append(*children, fd)
				return regionEnd
			}
		}
		parseSectionBody(&fd.Children, body[contentStart:regionEnd], base+contentStart, source, false, false)
	}
	if len(fd.Children) == 0 {
		fd.ContentsBegin = -1
		fd.ContentsEnd = -1
	}
	*children = append(*children, fd)
	return regionEnd
}

func findFootnoteDefRegionEnd(body string, start int) int {
	_, afterFirst := nextLine(body, start)
	pos := afterFirst
	lastEnd := afterFirst
	for pos < len(body) {
		line, next := nextLine(body, pos)
		if isBlankLine(line) {
			blanks := 1
			p := next
			for p < len(body) {
				l2, n2 := nextLine(body, p)
				if !isBlankLine(l2) {
					break
				}
				blanks++
				p = n2
			}
			if blanks >= 2 || p >= len(body) {
				return lastEnd
			}
			after, _ := nextLine(body, p)
			if ok, _, _ := parseFootnoteDefStart(after); ok {
				return lastEnd
			}
			pos = next
			continue
		}
		if ok, _, _ := parseFootnoteDefStart(line); ok {
			return lastEnd
		}
		lastEnd = next
		pos = next
	}
	return lastEnd
}

func parseDrawerStart(line string) (bool, string) {
	s := trimOrgSpace(line)
	if len(s) < 2 || s[0] != ':' || s[len(s)-1] != ':' {
		return false, ""
	}
	name := s[1 : len(s)-1]
	if name == "" || equalCI(name, "END") {
		return false, ""
	}
	for i := 0; i < len(name); {
		r, size := utf8.DecodeRuneInString(name[i:])
		if !isDrawerNameRune(r) {
			return false, ""
		}
		i += size
	}
	return true, name
}

func isDrawerEnd(line string) bool {
	return equalCI(trimOrgSpace(line), ":END:")
}

func parseNodeProperty(line string) (bool, string, string) {
	s := trimOrgLeft(line)
	if len(s) < 2 || s[0] != ':' {
		return false, "", ""
	}
	i := 1
	for i < len(s) && s[i] != ':' {
		i++
	}
	if i >= len(s) || i == 1 {
		return false, "", ""
	}
	return true, s[1:i], trimOrgSpace(s[i+1:])
}

func parseBlockBegin(line string) (bool, string, string) {
	s := trimOrgLeft(line)
	if !startsWithCI(s, "#+begin_") {
		return false, "", ""
	}
	rest := s[8:]
	i := 0
	for i < len(rest) && !isOrgWhitespace(rest[i]) {
		i++
	}
	if i == 0 {
		return false, "", ""
	}
	return true, rest[:i], trimOrgSpace(rest[i:])
}

func isBlockEnd(line string, typ string) bool {
	s := trimOrgSpace(line)
	return startsWithCI(s, "#+end_") && equalCI(s[6:], typ)
}

func firstToken(s string) string {
	i := 0
	for i < len(s) && !isOrgWhitespace(s[i]) {
		i++
	}
	return s[:i]
}

func parseKeywordLine(line string) (bool, string, string) {
	ok, key, value, _ := parseKeywordLineWithValueOffset(line)
	return ok, key, value
}

func parseKeywordLineWithValueOffset(line string) (bool, string, string, int) {
	lineOff := leadingOrgWhitespaceBytes(line)
	s := trimOrgLeft(line)
	if len(s) < 3 || s[0] != '#' || s[1] != '+' {
		return false, "", "", 0
	}
	i := 2
	for i < len(s) && s[i] != ':' && s[i] != '[' && !isOrgWhitespace(s[i]) {
		i++
	}
	if i < len(s) && s[i] == '[' && i > 2 {
		i++
		for i < len(s) && s[i] != ']' {
			i++
		}
		if i >= len(s) || s[i] != ']' {
			return false, "", "", 0
		}
		i++
	}
	if i >= len(s) || s[i] != ':' || i == 2 {
		return false, "", "", 0
	}
	valueRawStart := i + 1
	valueRaw := s[valueRawStart:]
	left := leadingOrgWhitespaceBytes(valueRaw)
	if left == len(valueRaw) {
		return true, s[2:i], "", lineOff + valueRawStart + left
	}
	right := trailingOrgWhitespaceBytes(valueRaw)
	return true, s[2:i], valueRaw[left : len(valueRaw)-right], lineOff + valueRawStart + left
}

func affiliatedStackShouldBeParagraph(body string, start int, end int) bool {
	for q := start; q < end; {
		line, next := nextLine(body, q)
		if ok, key, _ := parseKeywordLine(line); ok && keyOptionalSuffixHasWhitespace(key) {
			return true
		}
		q = next
	}
	return false
}

func keyOptionalSuffixHasWhitespace(key string) bool {
	open := strings.IndexByte(key, '[')
	if open < 0 {
		return false
	}
	close := strings.LastIndexByte(key, ']')
	if close < open {
		return false
	}
	for i := open + 1; i < close; i++ {
		if isOrgWhitespace(key[i]) {
			return true
		}
	}
	return false
}

func isFixedWidthLine(line string) bool {
	s := trimOrgLeft(line)
	return len(s) > 0 && s[0] == ':' && (len(s) == 1 || s[1] == ' ' || s[1] == '\t')
}

func isHorizontalRuleLine(line string) bool {
	s := trimOrgSpace(line)
	if len(s) < 5 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '-' {
			return false
		}
	}
	return true
}

func isAffiliatedKeyword(key string) bool {
	if isAttrKeywordKey(key) {
		return true
	}
	k := affiliatedKeywordBase(key)
	for _, aff := range []string{"CAPTION", "DATA", "HEADER", "HEADERS", "LABEL", "NAME", "PLOT", "RESNAME", "RESULT", "RESULTS", "SOURCE", "SRCNAME", "TBLNAME"} {
		if equalCI(k, aff) {
			return true
		}
	}
	return false
}

// isAttrKeywordKey reports whether key is an org affiliated ATTR keyword:
// ATTR_ followed by one or more of [-_A-Za-z0-9] — org-element's exact
// charset; a dual-value suffix ("ATTR_X[…]") or any other character makes
// the line an ordinary keyword, NOT affiliated (Emacs-verified, final
// review 2026-08-02).
func isAttrKeywordKey(key string) bool {
	if !startsWithCI(key, "ATTR_") || len(key) == len("ATTR_") {
		return false
	}
	for i := len("ATTR_"); i < len(key); i++ {
		c := key[i]
		if !(c == '-' || c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func affiliatedKeywordBase(key string) string {
	if idx := strings.IndexByte(key, '['); idx >= 0 {
		return key[:idx]
	}
	return key
}

func latexEnvBeginName(line string) string {
	s := trimOrgLeft(line)
	if !strings.HasPrefix(s, `\begin{`) {
		return ""
	}
	start := len(`\begin{`)
	p := start
	for p < len(s) && s[p] != '}' {
		c := s[p]
		if !(isASCIILetter(c) || isDigit(c) || c == '*') {
			return ""
		}
		p++
	}
	if p >= len(s) || p == start {
		return ""
	}
	return s[start:p]
}

func latexEnvEndMatches(line string, name string) bool {
	s := trimOrgLeft(line)
	if !strings.HasPrefix(s, `\end{`) {
		return false
	}
	p := len(`\end{`)
	return p+len(name) < len(s) && s[p:p+len(name)] == name && s[p+len(name)] == '}'
}

func isCommentLine(line string) (bool, int) {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	if i >= len(line) || line[i] != '#' {
		return false, 0
	}
	j := i + 1
	if j >= len(line) {
		return true, j
	}
	if line[j] == ' ' || line[j] == '\t' {
		return true, j + 1
	}
	return false, 0
}

func isPlanningLine(line string) bool {
	s := trimOrgLeft(line)
	return strings.HasPrefix(s, "DEADLINE:") || strings.HasPrefix(s, "SCHEDULED:") || strings.HasPrefix(s, "CLOSED:")
}

func isClockLine(line string) bool {
	return strings.HasPrefix(trimOrgLeft(line), "CLOCK:")
}

func parsePlanningLine(line string, base int) *Planning {
	pl := &Planning{Span: noContentSpan(base, base+len(line))}
	for i := 0; i < len(line); {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		which := ""
		switch {
		case strings.HasPrefix(line[i:], "DEADLINE:"):
			which = "deadline"
			i += len("DEADLINE:")
		case strings.HasPrefix(line[i:], "SCHEDULED:"):
			which = "scheduled"
			i += len("SCHEDULED:")
		case strings.HasPrefix(line[i:], "CLOSED:"):
			which = "closed"
			i += len("CLOSED:")
		default:
			i++
			continue
		}
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i < len(line) {
			if consumed, ts := tryTimestamp(line, i); consumed > 0 {
				ts.Span = noContentSpan(base+i, base+i+consumed)
				switch which {
				case "deadline":
					pl.Deadline = ts
				case "scheduled":
					pl.Scheduled = ts
				case "closed":
					pl.Closed = ts
				}
				i += consumed
			}
		}
	}
	return pl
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

func isBlankLine(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] != ' ' && line[i] != '\t' && line[i] != '\r' {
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

func firstNonBlankLineStart(source string) int {
	for pos := 0; pos < len(source); {
		line, next := nextLine(source, pos)
		if !isBlankLine(line) {
			return pos
		}
		pos = next
	}
	return len(source)
}

func leadingBlankLineBytes(s string) int {
	for pos := 0; pos < len(s); {
		line, next := nextLine(s, pos)
		if !isBlankLine(line) {
			return pos
		}
		pos = next
	}
	return len(s)
}

func trailingLineBreakBytes(s string) int {
	if len(s) == 0 || s[len(s)-1] != '\n' {
		return 0
	}
	if len(s) >= 2 && s[len(s)-2] == '\r' {
		return 2
	}
	return 1
}

func blankLineCount(s string) int {
	count := 0
	for pos := 0; pos < len(s); {
		line, next := nextLine(s, pos)
		if !isBlankLine(line) {
			return count
		}
		count++
		pos = next
	}
	return count
}

func startsWithCI(s string, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if toLowerByte(s[i]) != toLowerByte(prefix[i]) {
			return false
		}
	}
	return true
}

func equalCI(a string, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if toLowerByte(a[i]) != toLowerByte(b[i]) {
			return false
		}
	}
	return true
}

func toLowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}
