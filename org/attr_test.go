package org

import (
	"reflect"
	"testing"
)

// firstAffiliated returns the Affiliated of the first top-level element in
// source that carries one (document → children walk, depth 1 is enough for
// these fixtures).
func firstAffiliated(t *testing.T, source string) Affiliated {
	t.Helper()
	doc := Parse(source)
	for _, child := range doc.Children {
		if an, ok := child.(affiliatedNode); ok {
			return *an.affiliation()
		}
		// If this is a Section, check its children
		if sec, ok := child.(*Section); ok {
			for _, schild := range sec.Children {
				if an, ok := schild.(affiliatedNode); ok {
					return *an.affiliation()
				}
			}
		}
	}
	t.Fatalf("no affiliated-carrying element in %q", source)
	return Affiliated{}
}

func TestAttrLinesRecordedInSourceOrder(t *testing.T) {
	aff := firstAffiliated(t, "#+ATTR_HTML: :width 600\n#+ATTR_LATEX: :placement [H]\n#+ATTR_HTML: :height 400\n| a |\n")
	want := []AttrLine{
		{Backend: "html", Value: ":width 600"},
		{Backend: "latex", Value: ":placement [H]"},
		{Backend: "html", Value: ":height 400"},
	}
	if !reflect.DeepEqual(aff.Attrs, want) {
		t.Errorf("Attrs = %+v, want %+v", aff.Attrs, want)
	}
}

func TestAttrBackendIsLowercasedFromAnyCase(t *testing.T) {
	aff := firstAffiliated(t, "#+attr_html: :class low\n#+Attr_HTML: :id x\nBody text.\n")
	want := []AttrLine{
		{Backend: "html", Value: ":class low"},
		{Backend: "html", Value: ":id x"},
	}
	if !reflect.DeepEqual(aff.Attrs, want) {
		t.Errorf("Attrs = %+v, want %+v", aff.Attrs, want)
	}
}

func TestAttrCoexistsWithNameAndCaption(t *testing.T) {
	aff := firstAffiliated(t, "#+CAPTION: cap\n#+NAME: nm\n#+ATTR_HTML: :width 1\n| a |\n")
	if !aff.HasName || aff.Name != "nm" || !aff.HasCaption {
		t.Fatalf("name/caption lost: %+v", aff)
	}
	if len(aff.Attrs) != 1 || aff.Attrs[0] != (AttrLine{Backend: "html", Value: ":width 1"}) {
		t.Errorf("Attrs = %+v", aff.Attrs)
	}
}

func TestBareAttrUnderscoreRecordsNothing(t *testing.T) {
	// #+ATTR_: has an empty backend — org-element does not treat it as an
	// ATTR keyword, and the collector must not record it. (Run-forming is
	// out of scope: whatever absorbed/standalone shape it has today stands.)
	doc := Parse("#+ATTR_: :width 1\nBody text.\n")
	var children []Node
	for _, child := range doc.Children {
		children = append(children, child)
		if sec, ok := child.(*Section); ok {
			children = append(children, sec.Children...)
		}
	}
	for _, child := range children {
		if an, ok := child.(affiliatedNode); ok {
			if got := an.affiliation().Attrs; len(got) != 0 {
				t.Errorf("bare ATTR_ recorded: %+v", got)
			}
		}
	}
}

func TestStandaloneAttrRunStaysKeywordNodes(t *testing.T) {
	// An ATTR run followed by a blank line does not attach — it stays
	// Keyword nodes exactly as today (spec: absorbed/standalone UNCHANGED).
	doc := Parse("#+ATTR_HTML: :width 1\n\nSeparated paragraph.\n")
	var sawKeyword bool
	var children []Node
	for _, child := range doc.Children {
		children = append(children, child)
		if sec, ok := child.(*Section); ok {
			children = append(children, sec.Children...)
		}
	}
	for _, child := range children {
		if kw, ok := child.(*Keyword); ok && kw.Key == "ATTR_HTML" {
			sawKeyword = true
		}
		if an, ok := child.(affiliatedNode); ok && len(an.affiliation().Attrs) != 0 {
			t.Errorf("standalone ATTR attached: %+v", an.affiliation().Attrs)
		}
	}
	if !sawKeyword {
		t.Error("standalone ATTR_HTML keyword node missing")
	}
}

func TestAttrValuesFiltersAndOrders(t *testing.T) {
	a := &Affiliated{Attrs: []AttrLine{
		{Backend: "html", Value: ":width 600"},
		{Backend: "latex", Value: ":placement [H]"},
		{Backend: "html", Value: ":height 400"},
	}}
	if got := a.AttrValues("html"); !reflect.DeepEqual(got, []string{":width 600", ":height 400"}) {
		t.Errorf("html = %v", got)
	}
	if got := a.AttrValues("HTML"); !reflect.DeepEqual(got, []string{":width 600", ":height 400"}) {
		t.Errorf("backend match must be case-insensitive, got %v", got)
	}
	if got := a.AttrValues("org"); got != nil {
		t.Errorf("missing backend = %v, want nil", got)
	}
}

func TestIsAttrKeywordKey(t *testing.T) {
	for _, tc := range []struct {
		key  string
		want bool
	}{
		{"ATTR_HTML", true},
		{"attr_html", true},
		{"ATTR_HTML-5", true},
		{"ATTR_a_b", true},
		{"ATTR_", false},
		{"ATTR_HTML[x]", false},
		{"ATTR_FOO.BAR", false},
		{"CAPTION", false},
	} {
		if got := isAttrKeywordKey(tc.key); got != tc.want {
			t.Errorf("isAttrKeywordKey(%q) = %v, want %v", tc.key, got, tc.want)
		}
	}
}

func TestAttrPlistReadingSemantics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		attrs []AttrLine
		want  map[string]string
	}{
		{"basic pairs", []AttrLine{{Backend: "html", Value: ":width 600 :height 400"}},
			map[string]string{"width": "600", "height": "400"}},
		{"lines join with a space", []AttrLine{
			{Backend: "html", Value: ":width 600"},
			{Backend: "html", Value: ":height 400"}},
			map[string]string{"width": "600", "height": "400"}},
		{"quoted value keeps spaces, quotes stripped", []AttrLine{
			{Backend: "html", Value: `:alt "a b c" :width 1`}},
			map[string]string{"alt": "a b c", "width": "1"}},
		{"multi-token unquoted value space-joins", []AttrLine{
			{Backend: "html", Value: ":style border: none; margin: 0"}},
			map[string]string{"style": "border: none; margin: 0"}},
		{"later same key wins", []AttrLine{
			{Backend: "html", Value: ":width 600"},
			{Backend: "html", Value: ":width 800"}},
			map[string]string{"width": "800"}},
		{"valueless key maps to empty", []AttrLine{
			{Backend: "html", Value: ":controls :width 9"}},
			map[string]string{"controls": "", "width": "9"}},
		{"trailing valueless key", []AttrLine{{Backend: "html", Value: ":width 9 :controls"}},
			map[string]string{"width": "9", "controls": ""}},
		{"leading junk before first key is ignored", []AttrLine{
			{Backend: "html", Value: "stray :width 9"}},
			map[string]string{"width": "9"}},
		{"unterminated quote falls back to plain fields", []AttrLine{
			{Backend: "html", Value: `:alt "a b :width 1`}},
			map[string]string{"alt": `"a b`, "width": "1"}},
		{"non-key-charset colon token is not a key boundary", []AttrLine{
			{Backend: "html", Value: ":a.b 1 :width 2"}},
			map[string]string{"width": "2"}},
		{"missing backend is empty map", nil, map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &Affiliated{Attrs: tc.attrs}
			if got := a.AttrPlist("html"); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("AttrPlist = %v, want %v", got, tc.want)
			}
		})
	}
}
