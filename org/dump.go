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
	for i, obj := range heading.Title {
		if i > 0 {
			b.WriteByte(' ')
		}
		writeInlineObject(b, obj)
	}
	b.WriteByte(')')
	for _, child := range heading.Children {
		b.WriteByte(' ')
		writeHeading(b, child)
	}
	b.WriteByte(')')
}

func writeInlineObject(b *strings.Builder, obj InlineObject) {
	switch v := obj.(type) {
	case *PlainText:
		writePlainText(b, v.Text)
	case PlainText:
		writePlainText(b, v.Text)
	}
}

func writePlainText(b *strings.Builder, text string) {
	b.WriteString("(plain-text ")
	writeQuoted(b, text)
	b.WriteByte(')')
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
