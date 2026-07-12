package org

const priorityNone = -1

type Node interface {
	orgNode()
}

type Element interface {
	Node
	elementNode()
}

type InlineObject interface {
	Node
	inlineObject()
}

type Affiliated struct {
	HasName    bool
	Name       string
	HasCaption bool
	Caption    []InlineObject
}

func (a *Affiliated) affiliation() *Affiliated {
	return a
}

// Document is the root of a parsed Org document.
type Document struct {
	Children []Node
}

func (*Document) orgNode() {}

// Heading is an Org headline and its nested outline children.
type Heading struct {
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
	Children []Node
}

func (*Section) orgNode()     {}
func (*Section) elementNode() {}

// Paragraph is a run of prose parsed into inline objects.
type Paragraph struct {
	Affiliated
	Objects []InlineObject
}

func (*Paragraph) orgNode()     {}
func (*Paragraph) elementNode() {}

type FixedWidth struct {
	Affiliated
	Value string
}

func (*FixedWidth) orgNode()     {}
func (*FixedWidth) elementNode() {}

type HorizontalRule struct {
	Affiliated
}

func (*HorizontalRule) orgNode()     {}
func (*HorizontalRule) elementNode() {}

type PlainText struct {
	Text string
	Raw  string
}

func (*PlainText) orgNode()      {}
func (*PlainText) inlineObject() {}

type Bold struct {
	Children []InlineObject
}

func (*Bold) orgNode()      {}
func (*Bold) inlineObject() {}

type Italic struct {
	Children []InlineObject
}

func (*Italic) orgNode()      {}
func (*Italic) inlineObject() {}

type Underline struct {
	Children []InlineObject
}

func (*Underline) orgNode()      {}
func (*Underline) inlineObject() {}

type StrikeThrough struct {
	Children []InlineObject
}

func (*StrikeThrough) orgNode()      {}
func (*StrikeThrough) inlineObject() {}

type Subscript struct {
	Children []InlineObject
}

func (*Subscript) orgNode()      {}
func (*Subscript) inlineObject() {}

type Superscript struct {
	Children []InlineObject
}

func (*Superscript) orgNode()      {}
func (*Superscript) inlineObject() {}

type Verbatim struct {
	Text string
}

func (*Verbatim) orgNode()      {}
func (*Verbatim) inlineObject() {}

type Code struct {
	Text string
}

func (*Code) orgNode()      {}
func (*Code) inlineObject() {}

type Keyword struct {
	Affiliated
	Key   string
	Value string
}

func (*Keyword) orgNode()     {}
func (*Keyword) elementNode() {}

type Block struct {
	Affiliated
	Type      string
	Parameter string
	Value     string
	Children  []Node
}

func (*Block) orgNode()     {}
func (*Block) elementNode() {}

type PropertyDrawer struct {
	Affiliated
	Properties []*NodeProperty
}

func (*PropertyDrawer) orgNode()     {}
func (*PropertyDrawer) elementNode() {}

type NodeProperty struct {
	Key   string
	Value string
}

func (*NodeProperty) orgNode()     {}
func (*NodeProperty) elementNode() {}

type Drawer struct {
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
	Affiliated
	Type  ListType
	Items []*Item
}

func (*PlainList) orgNode()     {}
func (*PlainList) elementNode() {}

type Item struct {
	Bullet   string
	Counter  int
	Checkbox CheckboxKind
	Tag      []InlineObject
	Children []Node
}

func (*Item) orgNode()     {}
func (*Item) elementNode() {}

type Table struct {
	Affiliated
	Rows []*TableRow
}

func (*Table) orgNode()     {}
func (*Table) elementNode() {}

type TableRow struct {
	IsRule bool
	Cells  []*TableCell
}

func (*TableRow) orgNode() {}

type TableCell struct {
	Objects []InlineObject
}

func (*TableCell) orgNode() {}

type FootnoteReference struct {
	Label    string
	Children []InlineObject
}

func (*FootnoteReference) orgNode()      {}
func (*FootnoteReference) inlineObject() {}

type FootnoteDefinition struct {
	Affiliated
	Label    string
	Children []Node
}

func (*FootnoteDefinition) orgNode()     {}
func (*FootnoteDefinition) elementNode() {}

type Target struct {
	Value string
}

func (*Target) orgNode()      {}
func (*Target) inlineObject() {}

type RadioTarget struct {
	Value string
}

func (*RadioTarget) orgNode()      {}
func (*RadioTarget) inlineObject() {}

type ExportSnippet struct {
	Backend string
	Value   string
}

func (*ExportSnippet) orgNode()      {}
func (*ExportSnippet) inlineObject() {}

type LineBreak struct{}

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
	Type TimestampType
	Raw  string
}

func (*Timestamp) orgNode()      {}
func (*Timestamp) inlineObject() {}

type StatisticsCookie struct {
	Value string
}

func (*StatisticsCookie) orgNode()      {}
func (*StatisticsCookie) inlineObject() {}

type Entity struct {
	Name string
}

func (*Entity) orgNode()      {}
func (*Entity) inlineObject() {}

type LatexFragment struct {
	Value string
}

func (*LatexFragment) orgNode()      {}
func (*LatexFragment) inlineObject() {}

type LatexEnvironment struct {
	Affiliated
	Value string
}

func (*LatexEnvironment) orgNode()     {}
func (*LatexEnvironment) elementNode() {}

type Comment struct {
	Value string
}

func (*Comment) orgNode()     {}
func (*Comment) elementNode() {}

type Planning struct {
	Deadline  *Timestamp
	Scheduled *Timestamp
	Closed    *Timestamp
}

func (*Planning) orgNode()     {}
func (*Planning) elementNode() {}

type Clock struct{}

func (*Clock) orgNode()     {}
func (*Clock) elementNode() {}

type Macro struct {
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
