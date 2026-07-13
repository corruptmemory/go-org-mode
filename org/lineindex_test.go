package org

import (
	"strings"
	"testing"
)

func TestLineIndex(t *testing.T) {
	source := "alpha\nbeta\n\nhéllo ✓ wörld\nomega"
	ix := NewLineIndex(source)
	line2Start := strings.Index(source, "beta")
	emptyLineStart := strings.Index(source, "\n\n") + 1
	multibyteLineStart := strings.Index(source, "héllo")
	checkmarkOffset := strings.Index(source, "✓")
	finalLineStart := strings.Index(source, "omega")

	tests := []struct {
		name   string
		offset int
		line   int
		col    int
	}{
		{
			name:   "start of source",
			offset: 0,
			line:   1,
			col:    1,
		},
		{
			name:   "first byte of line 2",
			offset: line2Start,
			line:   2,
			col:    1,
		},
		{
			name:   "empty line",
			offset: emptyLineStart,
			line:   3,
			col:    1,
		},
		{
			name:   "multibyte column counts runes",
			offset: checkmarkOffset,
			line:   4,
			col:    7,
		},
		{
			name:   "end of source without trailing newline",
			offset: len(source),
			line:   5,
			col:    6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line, col := ix.LineCol(tt.offset)
			if line != tt.line || col != tt.col {
				t.Fatalf("LineCol(%d) = (%d, %d), want (%d, %d)", tt.offset, line, col, tt.line, tt.col)
			}
		})
	}

	lineStarts := []int{0, line2Start, emptyLineStart, multibyteLineStart, finalLineStart}
	for i, wantStart := range lineStarts {
		line := i + 1
		start := ix.LineStart(line)
		if start != wantStart {
			t.Fatalf("LineStart(%d) = %d, want %d", line, start, wantStart)
		}
		gotLine, gotCol := ix.LineCol(start)
		if gotLine != line || gotCol != 1 {
			t.Fatalf("LineStart(%d) = %d; LineCol(start) = (%d, %d), want (%d, 1)", line, start, gotLine, gotCol, line)
		}
	}
}
