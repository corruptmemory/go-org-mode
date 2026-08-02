package org

const priorityNone = -1

type Node interface {
	orgNode()
	nodeSpan() *Span
}

// Span records a node's location as 0-based byte offsets into the original
// source, with org-element's exact semantics: End extends past trailing
// blank lines/spaces (tracked by PostBlank). See docs/span-conventions.md.
type Span struct {
	Begin          int // first byte of the node (includes affiliated keywords)
	End            int // one past the node, INCLUDING post-blank (Emacs :end)
	ContentsBegin  int // interior start, -1 if the node has no contents
	ContentsEnd    int // interior end, -1 if the node has no contents
	PostBlank      int // Emacs :post-blank count (see docs/span-conventions.md)
	PostAffiliated int // element proper start after affiliated keywords; == Begin otherwise
}

func (s *Span) nodeSpan() *Span { return s }

// SpanOf returns the source span of any AST node.
func SpanOf(n Node) *Span { return n.nodeSpan() }

type Element interface {
	Node
	elementNode()
}

type InlineObject interface {
	Node
	inlineObject()
}

// AttrLine is one absorbed #+ATTR_<BACKEND>: line, in source order.
// org-element stores affiliated ATTR keywords as per-backend ordered lists
// of raw value strings; plist parsing is an export-time reading (see
// AttrPlist), so the parser keeps lines, not maps.
type AttrLine struct {
	Backend string // normalized lowercase: "html", "latex", …
	Value   string // the raw line value, exactly as written
}

type Affiliated struct {
	HasName    bool
	Name       string
	HasCaption bool
	Caption    []InlineObject
	Attrs      []AttrLine // every absorbed #+ATTR_* line, in source order
}

func (a *Affiliated) affiliation() *Affiliated {
	return a
}

// Document is the root of a parsed Org document.
type Document struct {
	Span
	Children []Node
}

func (*Document) orgNode() {}

// Heading is an Org headline and its nested outline children.
type Heading struct {
	Span
	Level     int
	Todo      string
	Priority  string
	Commented bool
	Tags      []string
	Title     []InlineObject
	Children  []Node
}

func (*Heading) orgNode()     {}
func (*Heading) elementNode() {}

// Section is the body content attached to a document or heading.
type Section struct {
	Span
	Children []Node
}

func (*Section) orgNode()     {}
func (*Section) elementNode() {}

// Paragraph is a run of prose parsed into inline objects.
type Paragraph struct {
	Span
	Affiliated
	Objects []InlineObject
}

func (*Paragraph) orgNode()     {}
func (*Paragraph) elementNode() {}

type FixedWidth struct {
	Span
	Affiliated
	Value string
}

func (*FixedWidth) orgNode()     {}
func (*FixedWidth) elementNode() {}

type HorizontalRule struct {
	Span
	Affiliated
}

func (*HorizontalRule) orgNode()     {}
func (*HorizontalRule) elementNode() {}

type PlainText struct {
	Span
	Text string
	Raw  string
}

func (*PlainText) orgNode()      {}
func (*PlainText) inlineObject() {}

type Bold struct {
	Span
	Children []InlineObject
}

func (*Bold) orgNode()      {}
func (*Bold) inlineObject() {}

type Italic struct {
	Span
	Children []InlineObject
}

func (*Italic) orgNode()      {}
func (*Italic) inlineObject() {}

type Underline struct {
	Span
	Children []InlineObject
}

func (*Underline) orgNode()      {}
func (*Underline) inlineObject() {}

type StrikeThrough struct {
	Span
	Children []InlineObject
}

func (*StrikeThrough) orgNode()      {}
func (*StrikeThrough) inlineObject() {}

type Subscript struct {
	Span
	Children []InlineObject
}

func (*Subscript) orgNode()      {}
func (*Subscript) inlineObject() {}

type Superscript struct {
	Span
	Children []InlineObject
}

func (*Superscript) orgNode()      {}
func (*Superscript) inlineObject() {}

type Verbatim struct {
	Span
	Text string
}

func (*Verbatim) orgNode()      {}
func (*Verbatim) inlineObject() {}

type Code struct {
	Span
	Text string
}

func (*Code) orgNode()      {}
func (*Code) inlineObject() {}

type Keyword struct {
	Span
	Affiliated
	Key   string
	Value string
}

func (*Keyword) orgNode()     {}
func (*Keyword) elementNode() {}

type Block struct {
	Span
	Affiliated
	Type      string
	Parameter string
	Value     string
	Children  []Node
}

func (*Block) orgNode()     {}
func (*Block) elementNode() {}

type PropertyDrawer struct {
	Span
	Affiliated
	Properties []*NodeProperty
}

func (*PropertyDrawer) orgNode()     {}
func (*PropertyDrawer) elementNode() {}

type NodeProperty struct {
	Span
	Key   string
	Value string
}

func (*NodeProperty) orgNode()     {}
func (*NodeProperty) elementNode() {}

type Drawer struct {
	Span
	Affiliated
	Name     string
	Children []Node
}

func (*Drawer) orgNode()     {}
func (*Drawer) elementNode() {}

type ListType int

const (
	ListTypeUnordered ListType = iota
	ListTypeOrdered
	ListTypeDescriptive
)

type CheckboxKind int

const (
	CheckboxNone CheckboxKind = iota
	CheckboxOn
	CheckboxOff
	CheckboxTrans
)

type PlainList struct {
	Span
	Affiliated
	Type  ListType
	Items []*Item
}

func (*PlainList) orgNode()     {}
func (*PlainList) elementNode() {}

type Item struct {
	Span
	Bullet   string
	Counter  int
	Checkbox CheckboxKind
	Tag      []InlineObject
	Children []Node
}

func (*Item) orgNode()     {}
func (*Item) elementNode() {}

type Table struct {
	Span
	Affiliated
	Rows []*TableRow
}

func (*Table) orgNode()     {}
func (*Table) elementNode() {}

type TableRow struct {
	Span
	IsRule bool
	Cells  []*TableCell
}

func (*TableRow) orgNode() {}

type TableCell struct {
	Span
	Objects []InlineObject
}

func (*TableCell) orgNode() {}

type FootnoteReference struct {
	Span
	Label    string
	Children []InlineObject
}

func (*FootnoteReference) orgNode()      {}
func (*FootnoteReference) inlineObject() {}

type FootnoteDefinition struct {
	Span
	Affiliated
	Label    string
	Children []Node
}

func (*FootnoteDefinition) orgNode()     {}
func (*FootnoteDefinition) elementNode() {}

type Target struct {
	Span
	Value string
}

func (*Target) orgNode()      {}
func (*Target) inlineObject() {}

type RadioTarget struct {
	Span
	Value string
}

func (*RadioTarget) orgNode()      {}
func (*RadioTarget) inlineObject() {}

type ExportSnippet struct {
	Span
	Backend string
	Value   string
}

func (*ExportSnippet) orgNode()      {}
func (*ExportSnippet) inlineObject() {}

type LineBreak struct {
	Span
}

func (*LineBreak) orgNode()      {}
func (*LineBreak) inlineObject() {}

type TimestampType int

const (
	TimestampActive TimestampType = iota
	TimestampInactive
	TimestampActiveRange
	TimestampInactiveRange
	TimestampDiary
)

type Timestamp struct {
	Span
	Type TimestampType
	Raw  string
}

func (*Timestamp) orgNode()      {}
func (*Timestamp) inlineObject() {}

type StatisticsCookie struct {
	Span
	Value string
}

func (*StatisticsCookie) orgNode()      {}
func (*StatisticsCookie) inlineObject() {}

type Entity struct {
	Span
	Name string
}

func (*Entity) orgNode()      {}
func (*Entity) inlineObject() {}

type LatexFragment struct {
	Span
	Value string
}

func (*LatexFragment) orgNode()      {}
func (*LatexFragment) inlineObject() {}

type LatexEnvironment struct {
	Span
	Affiliated
	Value string
}

func (*LatexEnvironment) orgNode()     {}
func (*LatexEnvironment) elementNode() {}

type Comment struct {
	Span
	Value string
}

func (*Comment) orgNode()     {}
func (*Comment) elementNode() {}

type Planning struct {
	Span
	Deadline  *Timestamp
	Scheduled *Timestamp
	Closed    *Timestamp
}

func (*Planning) orgNode()     {}
func (*Planning) elementNode() {}

type Clock struct {
	Span
}

func (*Clock) orgNode()     {}
func (*Clock) elementNode() {}

type Macro struct {
	Span
	Key   string
	Args  []string
	Value string
}

func (*Macro) orgNode()      {}
func (*Macro) inlineObject() {}

type LinkSubtype int

const (
	LinkRegular LinkSubtype = iota
	LinkPlain
	LinkAngle
)

type Link struct {
	Span
	Subtype         LinkSubtype
	Type            string
	Path            string
	SearchOption    string
	HasSearchOption bool
	Description     []InlineObject
	HasDescription  bool
	Raw             string
}

func (*Link) orgNode()      {}
func (*Link) inlineObject() {}
