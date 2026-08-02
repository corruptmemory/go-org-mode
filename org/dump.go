package org

import (
	"sort"
	"strconv"
	"strings"
)

// DumpCanonical emits the oracle-compatible canonical S-expression.
func DumpCanonical(doc *Document) string {
	var b strings.Builder
	writeNode(&b, doc)
	return b.String()
}

func writeNode(b *strings.Builder, node Node) {
	switch v := node.(type) {
	case *Document:
		b.WriteString("(document")
		writeSpanAttrs(b, &v.Span)
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *Section:
		b.WriteString("(section")
		writeSpanAttrs(b, &v.Span)
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *Paragraph:
		b.WriteString("(paragraph")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		writeInlineChildren(b, v.Objects)
		b.WriteByte(')')
	case *FixedWidth, *HorizontalRule:
		// Canonical dumps omit fixed-width lines and horizontal rules.
	case *Heading:
		b.WriteString("(heading")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :level ")
		b.WriteString(strconv.Itoa(v.Level))
		if v.Todo != "" {
			b.WriteString(" :todo ")
			writeQuoted(b, v.Todo)
		}
		if v.Priority != "" {
			b.WriteString(" :priority ")
			b.WriteString(v.Priority)
		}
		if v.Commented {
			b.WriteString(" :commented")
		}
		b.WriteString(" :title (")
		writeInlineObjects(b, v.Title)
		b.WriteByte(')')
		if len(v.Tags) > 0 {
			b.WriteString(" :tags (")
			for i, tag := range v.Tags {
				if i > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(tag)
			}
			b.WriteByte(')')
		}
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *PlainText:
		writePlainText(b, v.Text)
	case *Keyword:
		b.WriteString("(keyword")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :key ")
		writeQuoted(b, v.Key)
		b.WriteString(" :value ")
		writeQuoted(b, canonWhitespace(v.Value))
		b.WriteByte(')')
	case *Block:
		writeBlock(b, v)
	case *PropertyDrawer:
		b.WriteString("(property-drawer")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		for _, prop := range v.Properties {
			b.WriteByte(' ')
			writeNode(b, prop)
		}
		b.WriteByte(')')
	case *NodeProperty:
		b.WriteString("(node-property")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :key ")
		writeQuoted(b, v.Key)
		b.WriteString(" :value ")
		writeQuoted(b, canonWhitespace(v.Value))
		b.WriteByte(')')
	case *Drawer:
		b.WriteString("(drawer")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :drawer-name ")
		writeQuoted(b, v.Name)
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *PlainList:
		b.WriteString("(plain-list")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :type ")
		switch v.Type {
		case ListTypeOrdered:
			b.WriteString("ordered")
		case ListTypeDescriptive:
			b.WriteString("descriptive")
		default:
			b.WriteString("unordered")
		}
		for _, item := range v.Items {
			b.WriteByte(' ')
			writeNode(b, item)
		}
		b.WriteByte(')')
	case *Item:
		b.WriteString("(item")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :bullet ")
		writeQuoted(b, v.Bullet)
		if v.Checkbox != CheckboxNone {
			b.WriteString(" :checkbox ")
			switch v.Checkbox {
			case CheckboxOn:
				b.WriteString("on")
			case CheckboxOff:
				b.WriteString("off")
			case CheckboxTrans:
				b.WriteString("trans")
			}
		}
		if v.Counter >= 0 {
			b.WriteString(" :counter ")
			b.WriteString(strconv.Itoa(v.Counter))
		}
		if len(v.Tag) > 0 {
			b.WriteString(" :tag (")
			writeInlineObjects(b, v.Tag)
			b.WriteByte(')')
		}
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *Table:
		b.WriteString("(table")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		for _, row := range v.Rows {
			b.WriteByte(' ')
			writeNode(b, row)
		}
		b.WriteByte(')')
	case *TableRow:
		b.WriteString("(table-row")
		writeSpanAttrs(b, &v.Span)
		if v.IsRule {
			b.WriteString(" :type rule)")
		} else {
			for _, cell := range v.Cells {
				b.WriteByte(' ')
				writeNode(b, cell)
			}
			b.WriteByte(')')
		}
	case *TableCell:
		b.WriteString("(table-cell")
		writeSpanAttrs(b, &v.Span)
		writeInlineChildren(b, v.Objects)
		b.WriteByte(')')
	case *FootnoteDefinition:
		b.WriteString("(footnote-definition")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :label ")
		writeQuoted(b, v.Label)
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *FootnoteReference:
		b.WriteString("(footnote-reference")
		writeSpanAttrs(b, &v.Span)
		if v.Label != "" {
			b.WriteString(" :label ")
			writeQuoted(b, v.Label)
		}
		writeInlineChildren(b, v.Children)
		b.WriteByte(')')
	case *Target:
		b.WriteString("(target")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *RadioTarget:
		// Canonical dumps omit radio target definitions.
	case *ExportSnippet:
		b.WriteString("(export-snippet")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :back-end ")
		writeQuoted(b, v.Backend)
		b.WriteString(" :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *LineBreak:
		b.WriteString("(line-break")
		writeSpanAttrs(b, &v.Span)
		b.WriteByte(')')
	case *Timestamp:
		b.WriteString("(timestamp")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :type ")
		switch v.Type {
		case TimestampInactive:
			b.WriteString("inactive")
		case TimestampActiveRange:
			b.WriteString("active-range")
		case TimestampInactiveRange:
			b.WriteString("inactive-range")
		case TimestampDiary:
			b.WriteString("diary")
		default:
			b.WriteString("active")
		}
		b.WriteString(" :raw-value ")
		writeQuoted(b, v.Raw)
		b.WriteByte(')')
	case *StatisticsCookie:
		// Canonical dumps omit statistics cookies.
	case *Entity:
		b.WriteString("(entity")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :name ")
		writeQuoted(b, v.Name)
		b.WriteByte(')')
	case *LatexFragment:
		b.WriteString("(latex-fragment")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *LatexEnvironment:
		b.WriteString("(latex-environment")
		writeSpanAttrs(b, &v.Span)
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *Macro:
		b.WriteString("(macro")
		writeSpanAttrs(b, &v.Span)
		b.WriteString(" :key ")
		writeQuoted(b, v.Key)
		if len(v.Args) > 0 {
			b.WriteString(" :args (")
			for i, arg := range v.Args {
				if i > 0 {
					b.WriteByte(' ')
				}
				writeQuoted(b, arg)
			}
			b.WriteByte(')')
		}
		b.WriteByte(')')
	case *Link:
		writeLink(b, v)
	case *Bold:
		writeContainerMarkup(b, "bold", &v.Span, v.Children)
	case *Italic:
		writeContainerMarkup(b, "italic", &v.Span, v.Children)
	case *Underline:
		writeContainerMarkup(b, "underline", &v.Span, v.Children)
	case *StrikeThrough:
		writeContainerMarkup(b, "strike-through", &v.Span, v.Children)
	case *Subscript:
		writeContainerMarkup(b, "subscript", &v.Span, v.Children)
	case *Superscript:
		writeContainerMarkup(b, "superscript", &v.Span, v.Children)
	case *Verbatim:
		writeLiteralMarkup(b, "verbatim", &v.Span, v.Text)
	case *Code:
		writeLiteralMarkup(b, "code", &v.Span, v.Text)
	case *Comment, *Planning, *Clock:
		// Canonical dumps omit comments, planning, and clocks.
	}
}

func writeSpanAttrs(b *strings.Builder, s *Span) {
	b.WriteString(" :begin ")
	b.WriteString(strconv.Itoa(s.Begin))
	b.WriteString(" :end ")
	b.WriteString(strconv.Itoa(s.End))
	if s.ContentsBegin >= 0 {
		b.WriteString(" :contents-begin ")
		b.WriteString(strconv.Itoa(s.ContentsBegin))
		b.WriteString(" :contents-end ")
		b.WriteString(strconv.Itoa(s.ContentsEnd))
	}
	if s.PostBlank > 0 {
		b.WriteString(" :post-blank ")
		b.WriteString(strconv.Itoa(s.PostBlank))
	}
	if s.PostAffiliated != s.Begin {
		b.WriteString(" :post-affiliated ")
		b.WriteString(strconv.Itoa(s.PostAffiliated))
	}
}

func writeChild(b *strings.Builder, child Node) {
	if isCanonicalOmitted(child) {
		return
	}
	b.WriteByte(' ')
	writeNode(b, child)
}

func writeInlineChildren(b *strings.Builder, objects []InlineObject) {
	wrote := false
	for _, obj := range objects {
		if isCanonicalEmpty(obj) {
			continue
		}
		if !wrote {
			b.WriteByte(' ')
		} else {
			b.WriteByte(' ')
		}
		writeNode(b, obj)
		wrote = true
	}
}

func writeInlineObjects(b *strings.Builder, objects []InlineObject) {
	wrote := false
	for _, obj := range objects {
		if isCanonicalEmpty(obj) {
			continue
		}
		if wrote {
			b.WriteByte(' ')
		}
		writeNode(b, obj)
		wrote = true
	}
}

func writeAffiliated(b *strings.Builder, affiliated Affiliated) {
	if affiliated.HasName {
		b.WriteString(" :name ")
		writeQuoted(b, canonWhitespace(affiliated.Name))
	}
	if affiliated.HasCaption {
		b.WriteString(" :caption (")
		writeInlineObjects(b, affiliated.Caption)
		b.WriteByte(')')
	}
	writeAttrKeywords(b, affiliated.Attrs)
}

// writeAttrKeywords emits " :attr_<backend> (\"v1\" \"v2\")" — backends
// alphabetical, values in source order within a backend, canonicalized
// like :name. The byte-equality rule is fixed by the attr-affiliated spec
// and mirrored in tools/org-oracle.el; change both or neither.
func writeAttrKeywords(b *strings.Builder, attrs []AttrLine) {
	if len(attrs) == 0 {
		return
	}
	byBackend := map[string][]string{}
	var backends []string
	for _, line := range attrs {
		if _, seen := byBackend[line.Backend]; !seen {
			backends = append(backends, line.Backend)
		}
		byBackend[line.Backend] = append(byBackend[line.Backend], line.Value)
	}
	sort.Strings(backends)
	for _, backend := range backends {
		b.WriteString(" :attr_")
		b.WriteString(backend)
		b.WriteString(" (")
		for i, v := range byBackend[backend] {
			if i > 0 {
				b.WriteByte(' ')
			}
			writeQuoted(b, canonWhitespace(v))
		}
		b.WriteByte(')')
	}
}

func writeBlock(b *strings.Builder, block *Block) {
	switch block.Type {
	case "src":
		b.WriteString("(src-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		if block.Parameter != "" {
			b.WriteString(" :language ")
			writeQuoted(b, block.Parameter)
		}
		b.WriteString(" :value ")
		writeQuoted(b, block.Value)
		b.WriteByte(')')
	case "example":
		b.WriteString("(example-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		b.WriteString(" :value ")
		writeQuoted(b, block.Value)
		b.WriteByte(')')
	case "export":
		b.WriteString("(export-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		if block.Parameter != "" {
			b.WriteString(" :type ")
			writeQuoted(b, block.Parameter)
		}
		b.WriteString(" :value ")
		writeQuoted(b, block.Value)
		b.WriteByte(')')
	case "quote":
		b.WriteString("(quote-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case "center":
		b.WriteString("(center-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case "verse":
		b.WriteString("(verse-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	default:
		b.WriteString("(special-block")
		writeSpanAttrs(b, &block.Span)
		writeAffiliated(b, block.Affiliated)
		b.WriteString(" :type ")
		writeQuoted(b, block.Type)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	}
}

func writeLink(b *strings.Builder, link *Link) {
	b.WriteString("(link")
	writeSpanAttrs(b, &link.Span)
	b.WriteString(" :subtype ")
	switch link.Subtype {
	case LinkPlain:
		b.WriteString("plain")
	case LinkAngle:
		b.WriteString("angle")
	default:
		b.WriteString("regular")
	}
	if link.Type != "" {
		b.WriteString(" :type ")
		b.WriteString(link.Type)
	}
	b.WriteString(" :path ")
	writeQuoted(b, link.Path)
	if link.HasSearchOption {
		b.WriteString(" :search-option ")
		writeQuoted(b, link.SearchOption)
	}
	if link.HasDescription || len(link.Description) > 0 {
		b.WriteString(" :desc (")
		writeInlineObjects(b, link.Description)
		b.WriteByte(')')
	}
	b.WriteByte(')')
}

func writePlainText(b *strings.Builder, text string) {
	b.WriteString("(plain-text ")
	writeQuoted(b, canonWhitespace(text))
	b.WriteByte(')')
}

func writeContainerMarkup(b *strings.Builder, name string, span *Span, children []InlineObject) {
	b.WriteByte('(')
	b.WriteString(name)
	writeSpanAttrs(b, span)
	for _, child := range children {
		if isCanonicalEmpty(child) {
			continue
		}
		b.WriteByte(' ')
		writeNode(b, child)
	}
	b.WriteByte(')')
}

func writeLiteralMarkup(b *strings.Builder, name string, span *Span, text string) {
	b.WriteByte('(')
	b.WriteString(name)
	writeSpanAttrs(b, span)
	b.WriteByte(' ')
	writeQuoted(b, text)
	b.WriteByte(')')
}

func isCanonicalOmitted(node Node) bool {
	if obj, ok := node.(InlineObject); ok && isCanonicalEmpty(obj) {
		return true
	}
	switch v := node.(type) {
	case *Comment, *Planning, *Clock, *FixedWidth, *HorizontalRule:
		return true
	case *Block:
		return v.Type == "comment"
	default:
		return false
	}
}

func isCanonicalEmpty(obj InlineObject) bool {
	switch obj.(type) {
	case *RadioTarget, *StatisticsCookie:
		return true
	}
	pt, ok := obj.(*PlainText)
	return ok && canonWhitespace(pt.Text) == ""
}

func writeQuoted(b *strings.Builder, text string) {
	b.WriteByte('"')
	for _, r := range text {
		if r == '\\' || r == '"' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
}
