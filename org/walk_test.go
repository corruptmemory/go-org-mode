package org

import (
	goast "go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWalkReachesTableCellLink(t *testing.T) {
	doc := ParseDocument("| [[https://example.com][site]] |\n")

	var sawRoot bool
	var links []*Link
	Walk(doc, func(n Node) bool {
		if n == Node(doc) {
			sawRoot = true
		}
		if l, ok := n.(*Link); ok {
			links = append(links, l)
		}
		return true
	})

	if !sawRoot {
		t.Error("Walk did not visit the root node itself")
	}
	if len(links) != 1 {
		t.Fatalf("Walk found %d links inside the table cell, want 1", len(links))
	}
	if links[0].Type != "https" || links[0].Path != "//example.com" {
		t.Errorf("link = %q %q, want \"https\" \"//example.com\"", links[0].Type, links[0].Path)
	}
}

func TestWalkPruneSkipsHeadingChildren(t *testing.T) {
	// Every link sits beneath a heading; pruning at headings must hide all of
	// them while still visiting the headings themselves and the zeroth section.
	src := "top text\n\n" +
		"* One\n\nbody [[https://one.example][a]]\n\n" +
		"* Two\n\n| [[https://two.example][b]] |\n"
	doc := ParseDocument(src)

	headings := 0
	var topText bool
	Walk(doc, func(n Node) bool {
		switch v := n.(type) {
		case *Heading:
			headings++
			return false
		case *Link:
			t.Errorf("visited link %q beneath a pruned heading", v.Path)
		case *PlainText:
			if v.Text == "top text" {
				topText = true
			}
		}
		return true
	})

	if headings != 2 {
		t.Errorf("visited %d headings, want 2 (false prunes children, not the node itself)", headings)
	}
	if !topText {
		t.Error("pruning at headings must not hide the zeroth section")
	}
}

// TestWalkExhaustive pins the anti-drift property: every node type the package
// declares is reached by Walk somewhere in the corpus, or its author has
// consciously allowlisted it with a reason. The declared set is derived from
// the source with go/parser — no hand-written list — so a new node type
// either shows up in the corpus and must be walkable, or this test fails
// until someone decides otherwise. Silence is not an option.
func TestWalkExhaustive(t *testing.T) {
	declared := declaredNodeTypes(t)

	// Node types with no representative in the corpus, with the reason why.
	// An entry here that IS visited is stale and fails the test.
	notInCorpus := map[string]string{}

	visited := make(map[string]bool)
	for _, orgPath := range corpusOrgFiles(t) {
		src, err := os.ReadFile(orgPath)
		if err != nil {
			t.Fatal(err)
		}
		Walk(ParseDocument(string(src)), func(n Node) bool {
			visited[reflect.TypeOf(n).Elem().Name()] = true
			return true
		})
	}

	for name := range declared {
		reason, allowlisted := notInCorpus[name]
		switch {
		case visited[name] && allowlisted:
			t.Errorf("%s is allowlisted (%q) but IS visited in the corpus — remove the stale entry", name, reason)
		case !visited[name] && !allowlisted:
			t.Errorf("declared node type %s is never visited by Walk across the corpus and is not allowlisted", name)
		}
	}
	for name := range visited {
		if !declared[name] {
			t.Errorf("Walk visited %s, which declares no orgNode() — not a node type", name)
		}
	}
}

// mapHolder is a test-only node holding children in a map — the one
// node-bearing field shape ast.go does not currently use. Declared in a test
// file, so declaredNodeTypes never sees it.
type mapHolder struct {
	Span
	Children map[string]*Link
}

func (*mapHolder) orgNode() {}

// TestWalkDescendsNodeBearingKinds pins the descent's structural completeness,
// which TestWalkExhaustive cannot: that test proves every node TYPE is
// reachable, so a type stored ONLY in an uncovered kind would be caught — but
// an already-reachable type additionally stored there vanishes silently.
// Kills a descent switch missing reflect.Map.
func TestWalkDescendsNodeBearingKinds(t *testing.T) {
	link := &Link{Path: "in-a-map"}
	holder := &mapHolder{Children: map[string]*Link{"k": link}}

	var found bool
	Walk(holder, func(n Node) bool {
		if l, ok := n.(*Link); ok && l == link {
			found = true
		}
		return true
	})
	if !found {
		t.Fatal("Walk did not reach a node stored in a map field — a node-bearing kind is missing from the descent")
	}
}

// declaredNodeTypes parses this package's source and returns every receiver
// type that declares orgNode() — the definitive node set, however it grows.
func declaredNodeTypes(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	declared := make(map[string]bool)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fset, f, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			fd, ok := decl.(*goast.FuncDecl)
			if !ok || fd.Name.Name != "orgNode" || fd.Recv == nil || len(fd.Recv.List) != 1 {
				continue
			}
			star, ok := fd.Recv.List[0].Type.(*goast.StarExpr)
			if !ok {
				// Walk visits each node once at its concrete *T, which holds
				// only while every node declares orgNode() on the pointer
				// receiver. A value receiver would be visited twice and would
				// slip past this scan — fail rather than skip it silently.
				t.Fatalf("%s: orgNode() declared on a value receiver; Walk assumes pointer receivers", f)
			}
			if ident, ok := star.X.(*goast.Ident); ok {
				declared[ident.Name] = true
			}
		}
	}
	if len(declared) == 0 {
		t.Fatal("found no orgNode() receivers in package source")
	}
	return declared
}

// corpusOrgFiles returns every .org input under the shared corpus, mirroring
// the golden test's globbing (Tier-1 cases plus the nested adversarial tree).
func corpusOrgFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../testdata/cases/*.org")
	if err != nil {
		t.Fatal(err)
	}
	if err := filepath.WalkDir("../testdata/adversarial", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".org") {
			files = append(files, p)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no .org files found under testdata/")
	}
	return files
}
