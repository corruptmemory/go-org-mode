package org

// Document is the root of a parsed Org outline.
type Document struct {
	Headings []*Heading
}

// Heading is an Org headline and its nested outline children.
type Heading struct {
	Level    int
	Title    []InlineObject
	Children []*Heading
}

// InlineObject is an object inside heading title text.
type InlineObject interface {
	inlineObject()
}

// PlainText is unmarked title text.
type PlainText struct {
	Text string
}

func (PlainText) inlineObject() {}
