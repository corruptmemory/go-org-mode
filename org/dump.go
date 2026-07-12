package org

import (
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
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *Section:
		b.WriteString("(section")
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *Paragraph:
		b.WriteString("(paragraph")
		writeAffiliated(b, v.Affiliated)
		writeInlineChildren(b, v.Objects)
		b.WriteByte(')')
	case *FixedWidth, *HorizontalRule:
		// Canonical dumps omit fixed-width lines and horizontal rules.
	case *Heading:
		b.WriteString("(heading :level ")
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
		writeAffiliated(b, v.Affiliated)
		for _, prop := range v.Properties {
			b.WriteByte(' ')
			writeNode(b, prop)
		}
		b.WriteByte(')')
	case *NodeProperty:
		b.WriteString("(node-property :key ")
		writeQuoted(b, v.Key)
		b.WriteString(" :value ")
		writeQuoted(b, canonWhitespace(v.Value))
		b.WriteByte(')')
	case *Drawer:
		b.WriteString("(drawer")
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :drawer-name ")
		writeQuoted(b, v.Name)
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *PlainList:
		b.WriteString("(plain-list")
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
		b.WriteString("(item :bullet ")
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
		writeAffiliated(b, v.Affiliated)
		for _, row := range v.Rows {
			b.WriteByte(' ')
			writeNode(b, row)
		}
		b.WriteByte(')')
	case *TableRow:
		if v.IsRule {
			b.WriteString("(table-row :type rule)")
		} else {
			b.WriteString("(table-row")
			for _, cell := range v.Cells {
				b.WriteByte(' ')
				writeNode(b, cell)
			}
			b.WriteByte(')')
		}
	case *TableCell:
		b.WriteString("(table-cell")
		writeInlineChildren(b, v.Objects)
		b.WriteByte(')')
	case *FootnoteDefinition:
		b.WriteString("(footnote-definition")
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :label ")
		writeQuoted(b, v.Label)
		for _, child := range v.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case *FootnoteReference:
		b.WriteString("(footnote-reference")
		if v.Label != "" {
			b.WriteString(" :label ")
			writeQuoted(b, v.Label)
		}
		writeInlineChildren(b, v.Children)
		b.WriteByte(')')
	case *Target:
		b.WriteString("(target :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *RadioTarget:
		// Canonical dumps omit radio target definitions.
	case *ExportSnippet:
		b.WriteString("(export-snippet :back-end ")
		writeQuoted(b, v.Backend)
		b.WriteString(" :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *LineBreak:
		b.WriteString("(line-break)")
	case *Timestamp:
		b.WriteString("(timestamp :type ")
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
		b.WriteString("(entity :name ")
		writeQuoted(b, v.Name)
		b.WriteByte(')')
	case *LatexFragment:
		b.WriteString("(latex-fragment :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *LatexEnvironment:
		b.WriteString("(latex-environment")
		writeAffiliated(b, v.Affiliated)
		b.WriteString(" :value ")
		writeQuoted(b, v.Value)
		b.WriteByte(')')
	case *Macro:
		b.WriteString("(macro :key ")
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
		writeContainerMarkup(b, "bold", v.Children)
	case *Italic:
		writeContainerMarkup(b, "italic", v.Children)
	case *Underline:
		writeContainerMarkup(b, "underline", v.Children)
	case *StrikeThrough:
		writeContainerMarkup(b, "strike-through", v.Children)
	case *Subscript:
		writeContainerMarkup(b, "subscript", v.Children)
	case *Superscript:
		writeContainerMarkup(b, "superscript", v.Children)
	case *Verbatim:
		writeLiteralMarkup(b, "verbatim", v.Text)
	case *Code:
		writeLiteralMarkup(b, "code", v.Text)
	case *Comment, *Planning, *Clock:
		// Canonical dumps omit comments, planning, and clocks.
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
}

func writeBlock(b *strings.Builder, block *Block) {
	switch block.Type {
	case "src":
		b.WriteString("(src-block")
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
		writeAffiliated(b, block.Affiliated)
		b.WriteString(" :value ")
		writeQuoted(b, block.Value)
		b.WriteByte(')')
	case "export":
		b.WriteString("(export-block")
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
		writeAffiliated(b, block.Affiliated)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case "center":
		b.WriteString("(center-block")
		writeAffiliated(b, block.Affiliated)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	case "verse":
		b.WriteString("(verse-block")
		writeAffiliated(b, block.Affiliated)
		for _, child := range block.Children {
			writeChild(b, child)
		}
		b.WriteByte(')')
	default:
		b.WriteString("(special-block")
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
	b.WriteString("(link :subtype ")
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

func writeContainerMarkup(b *strings.Builder, name string, children []InlineObject) {
	b.WriteByte('(')
	b.WriteString(name)
	for _, child := range children {
		if isCanonicalEmpty(child) {
			continue
		}
		b.WriteByte(' ')
		writeNode(b, child)
	}
	b.WriteByte(')')
}

func writeLiteralMarkup(b *strings.Builder, name string, text string) {
	b.WriteByte('(')
	b.WriteString(name)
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
