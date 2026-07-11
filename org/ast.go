package org

// Document is the root of a parsed Org document.
type Document struct {
	Section  *Section
	Headings []*Heading
}

// Heading is an Org headline and its nested outline children.
type Heading struct {
	Level    int
	Title    []InlineObject
	Section  *Section
	Children []*Heading
}

// Section is the body content attached to a document or heading.
type Section struct {
	Paragraphs []*Paragraph
}

// Paragraph is a run of non-blank section lines parsed into inline objects.
type Paragraph struct {
	Objects []InlineObject
}

// InlineObject is an object inside paragraph or heading-title text.
type InlineObject interface {
	inlineObject()
}

// PlainText is unmarked title text.
type PlainText struct {
	Text string
}

func (PlainText) inlineObject() {}

// Bold is *...* text markup with recursively parsed children.
type Bold struct {
	Children []InlineObject
}

func (Bold) inlineObject() {}

// Italic is /.../ text markup with recursively parsed children.
type Italic struct {
	Children []InlineObject
}

func (Italic) inlineObject() {}

// Underline is _..._ text markup with recursively parsed children.
type Underline struct {
	Children []InlineObject
}

func (Underline) inlineObject() {}

// StrikeThrough is +...+ text markup with recursively parsed children.
type StrikeThrough struct {
	Children []InlineObject
}

func (StrikeThrough) inlineObject() {}

// Verbatim is =...= literal markup. Its text is raw and not recursively parsed.
type Verbatim struct {
	Text string
}

func (Verbatim) inlineObject() {}

// Code is ~...~ literal markup. Its text is raw and not recursively parsed.
type Code struct {
	Text string
}

func (Code) inlineObject() {}
