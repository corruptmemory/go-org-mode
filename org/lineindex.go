package org

import (
	"sort"
	"unicode/utf8"
)

// LineIndex converts 0-based byte offsets into 1-based line/column positions.
type LineIndex struct {
	source     string
	lineStarts []int
}

// NewLineIndex builds the index in one pass over source.
func NewLineIndex(source string) *LineIndex {
	lineStarts := []int{0}
	for i := 0; i < len(source); i++ {
		if source[i] == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}
	return &LineIndex{
		source:     source,
		lineStarts: lineStarts,
	}
}

// LineCol returns the 1-based line and 1-based column of the byte offset.
// Columns count RUNES from the line start, not bytes. offset == len(source)
// is valid and reports the position one past the end.
func (ix *LineIndex) LineCol(offset int) (line, col int) {
	lineIndex := sort.SearchInts(ix.lineStarts, offset+1) - 1
	lineStart := ix.lineStarts[lineIndex]
	return lineIndex + 1, utf8.RuneCountInString(ix.source[lineStart:offset]) + 1
}

// LineStart returns the byte offset where 1-based line begins.
func (ix *LineIndex) LineStart(line int) int {
	return ix.lineStarts[line-1]
}
