package org

import (
	"strconv"
	"strings"
)

// DumpCanonical emits the canonical heading-outline S-expression.
func DumpCanonical(doc *Document) string {
	var b strings.Builder
	writeDocument(&b, doc)
	return b.String()
}

func writeDocument(b *strings.Builder, doc *Document) {
	b.WriteString("(document")
	if doc != nil {
		if doc.Section != nil {
			b.WriteByte(' ')
			writeSection(b, doc.Section)
		}
		for _, heading := range doc.Headings {
			b.WriteByte(' ')
			writeHeading(b, heading)
		}
	}
	b.WriteByte(')')
}

func writeHeading(b *strings.Builder, heading *Heading) {
	b.WriteString("(heading :level ")
	b.WriteString(strconv.Itoa(heading.Level))
	b.WriteString(" :title (")
	writeInlineObjects(b, heading.Title)
	b.WriteByte(')')
	if heading.Section != nil {
		b.WriteByte(' ')
		writeSection(b, heading.Section)
	}
	for _, child := range heading.Children {
		b.WriteByte(' ')
		writeHeading(b, child)
	}
	b.WriteByte(')')
}

func writeSection(b *strings.Builder, section *Section) {
	b.WriteString("(section")
	if section != nil {
		for _, paragraph := range section.Paragraphs {
			b.WriteByte(' ')
			writeParagraph(b, paragraph)
		}
	}
	b.WriteByte(')')
}

func writeParagraph(b *strings.Builder, paragraph *Paragraph) {
	b.WriteString("(paragraph")
	if paragraph != nil {
		if len(paragraph.Objects) > 0 {
			b.WriteByte(' ')
			writeInlineObjects(b, paragraph.Objects)
		}
	}
	b.WriteByte(')')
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
		if writeInlineObject(b, obj) {
			wrote = true
		}
	}
}

func writeInlineObject(b *strings.Builder, obj InlineObject) bool {
	switch v := obj.(type) {
	case *PlainText:
		writePlainText(b, v.Text)
		return true
	case PlainText:
		writePlainText(b, v.Text)
		return true
	case *Bold:
		writeContainerMarkup(b, "bold", v.Children)
		return true
	case Bold:
		writeContainerMarkup(b, "bold", v.Children)
		return true
	case *Italic:
		writeContainerMarkup(b, "italic", v.Children)
		return true
	case Italic:
		writeContainerMarkup(b, "italic", v.Children)
		return true
	case *Underline:
		writeContainerMarkup(b, "underline", v.Children)
		return true
	case Underline:
		writeContainerMarkup(b, "underline", v.Children)
		return true
	case *StrikeThrough:
		writeContainerMarkup(b, "strike-through", v.Children)
		return true
	case StrikeThrough:
		writeContainerMarkup(b, "strike-through", v.Children)
		return true
	case *Verbatim:
		writeLiteralMarkup(b, "verbatim", v.Text)
		return true
	case Verbatim:
		writeLiteralMarkup(b, "verbatim", v.Text)
		return true
	case *Code:
		writeLiteralMarkup(b, "code", v.Text)
		return true
	case Code:
		writeLiteralMarkup(b, "code", v.Text)
		return true
	}
	return false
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
		writeInlineObject(b, child)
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

func isCanonicalEmpty(obj InlineObject) bool {
	switch v := obj.(type) {
	case *PlainText:
		return canonWhitespace(v.Text) == ""
	case PlainText:
		return canonWhitespace(v.Text) == ""
	default:
		return false
	}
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
