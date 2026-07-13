package org

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpanInvariants(t *testing.T) {
	inputs := spanInvariantInputs(t)
	for _, input := range inputs {
		input := input
		t.Run(input, func(t *testing.T) {
			src, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			source := string(src)
			doc := Parse(source)
			checkSpanNode(t, input, source, nil, doc)
		})
	}
}

func spanInvariantInputs(t *testing.T) []string {
	t.Helper()
	var inputs []string

	cases, err := filepath.Glob("../testdata/cases/*.org")
	if err != nil {
		t.Fatal(err)
	}
	inputs = append(inputs, cases...)

	if err := filepath.WalkDir("../testdata/adversarial", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".org") {
			inputs = append(inputs, p)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if len(inputs) == 0 {
		t.Fatal("no .org inputs found under testdata/")
	}
	return inputs
}

func checkSpanNode(t *testing.T, input string, source string, parent Node, n Node) {
	t.Helper()
	if n == nil {
		return
	}

	span := SpanOf(n)
	checkSpanBounds(t, input, source, n, span)
	if parent != nil {
		parentSpan := SpanOf(parent)
		if parentSpan.Begin > span.Begin || span.End > parentSpan.End {
			t.Errorf("%s: child %T span %+v outside parent %T span %+v", input, n, *span, parent, *parentSpan)
		}
	}
	if text, ok := n.(*PlainText); ok && text.Raw != "" && spanInSource(source, span) && source[span.Begin:span.End] != text.Raw {
		t.Errorf("%s: %T span %+v raw mismatch: source slice %q, Raw %q", input, n, *span, source[span.Begin:span.End], text.Raw)
	}

	walkSpanChildren(t, input, source, n)
}

func checkSpanBounds(t *testing.T, input string, source string, n Node, span *Span) {
	t.Helper()
	blankRootDocument := false
	if _, ok := n.(*Document); ok {
		blankRootDocument = strings.Trim(string(source), " \t\r\n") == ""
	}
	if blankRootDocument {
		if span.Begin < 0 || span.Begin > span.End || span.End > len(source) {
			t.Errorf("%s: %T span %+v violates blank document bounds", input, n, *span)
		}
	} else if span.Begin < 0 || span.Begin >= span.End || span.End > len(source) {
		t.Errorf("%s: %T span %+v violates bounds 0 <= Begin < End <= %d", input, n, *span, len(source))
	}

	if span.Begin > span.PostAffiliated || span.PostAffiliated > span.End {
		t.Errorf("%s: %T span %+v violates Begin <= PostAffiliated <= End", input, n, *span)
	}
	if span.ContentsBegin >= 0 && span.PostAffiliated > span.ContentsBegin {
		t.Errorf("%s: %T span %+v violates PostAffiliated <= ContentsBegin", input, n, *span)
	}

	if !((span.ContentsBegin == -1 && span.ContentsEnd == -1) ||
		(span.Begin <= span.ContentsBegin && span.ContentsBegin <= span.ContentsEnd && span.ContentsEnd <= span.End)) {
		t.Errorf("%s: %T span %+v violates contents bounds", input, n, *span)
	}
}

func walkSpanChildren(t *testing.T, input string, source string, n Node) {
	t.Helper()
	switch v := n.(type) {
	case *Document:
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *Heading:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Title))
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *Section:
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *Paragraph:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Objects))
	case *FixedWidth:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
	case *HorizontalRule:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
	case *Keyword:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
	case *Block:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *PropertyDrawer:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, nodePropertySlice(v.Properties))
	case *Drawer:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *PlainList:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, itemSlice(v.Items))
	case *Item:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Tag))
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *Table:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, tableRowSlice(v.Rows))
	case *TableRow:
		checkSpanSiblings(t, input, source, n, tableCellSlice(v.Cells))
	case *TableCell:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Objects))
	case *FootnoteReference:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *FootnoteDefinition:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
		checkSpanSiblings(t, input, source, n, nodeSlice(v.Children))
	case *Bold:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *Italic:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *Underline:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *StrikeThrough:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *Subscript:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *Superscript:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Children))
	case *LatexEnvironment:
		checkSpanAffiliated(t, input, source, n, &v.Affiliated)
	case *Planning:
		checkSpanPlanningTimestamp(t, input, source, n, v.Deadline)
		checkSpanPlanningTimestamp(t, input, source, n, v.Scheduled)
		checkSpanPlanningTimestamp(t, input, source, n, v.Closed)
	case *Link:
		checkSpanSiblings(t, input, source, n, inlineNodeSlice(v.Description))
	}
}

func checkSpanAffiliated(t *testing.T, input string, source string, parent Node, affiliated *Affiliated) {
	t.Helper()
	checkSpanSiblings(t, input, source, parent, inlineNodeSlice(affiliated.Caption))
}

func checkSpanPlanningTimestamp(t *testing.T, input string, source string, parent Node, ts *Timestamp) {
	t.Helper()
	if ts != nil {
		checkSpanNode(t, input, source, parent, ts)
	}
}

func checkSpanSiblings(t *testing.T, input string, source string, parent Node, nodes []Node) {
	t.Helper()
	var prev Node
	for _, child := range nodes {
		if child == nil {
			continue
		}
		if prev != nil {
			prevSpan := SpanOf(prev)
			childSpan := SpanOf(child)
			if childSpan.Begin < prevSpan.Begin {
				t.Errorf("%s: sibling %T span %+v begins before previous %T span %+v", input, child, *childSpan, prev, *prevSpan)
			}
			minBegin := prevSpan.End
			if spanInSource(source, prevSpan) {
				minBegin -= wsSuffixLen(source[prevSpan.Begin:prevSpan.End])
			}
			if childSpan.Begin < minBegin {
				t.Errorf("%s: sibling %T span %+v overlaps previous %T span %+v beyond whitespace suffix", input, child, *childSpan, prev, *prevSpan)
			}
		}
		checkSpanNode(t, input, source, parent, child)
		prev = child
	}
}

func wsSuffixLen(s string) int {
	n := 0
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case ' ', '\t', '\n':
			n++
		default:
			return n
		}
	}
	return n
}

func spanInSource(source string, span *Span) bool {
	return span.Begin >= 0 && span.Begin <= span.End && span.End <= len(source)
}

func nodeSlice(nodes []Node) []Node {
	return nodes
}

func inlineNodeSlice(nodes []InlineObject) []Node {
	out := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

func nodePropertySlice(nodes []*NodeProperty) []Node {
	out := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

func itemSlice(nodes []*Item) []Node {
	out := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

func tableRowSlice(nodes []*TableRow) []Node {
	out := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

func tableCellSlice(nodes []*TableCell) []Node {
	out := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}
