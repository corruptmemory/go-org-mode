# ATTR Affiliated Keywords Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Record `#+ATTR_*` affiliated keywords in the AST (org-element-faithfully), expose the ox-html plist reading as helpers, and prove the dump shape against live Emacs via the oracle.

**Architecture:** The run-former already absorbs ATTR lines (`isAffiliatedKeyword` matches `ATTR_*`); only `collectPendingAffiliated` drops them. `Affiliated` gains `Attrs []AttrLine` (per-backend ordered raw lines — org-element's representation; plists are an export-time reading). `dump.go` and `tools/org-oracle.el` emit the identical form (alphabetical backends, source-ordered values), goldens regenerate from actual Emacs.

**Tech Stack:** Go stdlib only; Emacs batch (`tools/gen-goldens.sh`) at golden-freeze time only.

**Spec:** `docs/superpowers/specs/2026-08-02-attr-affiliated-design.md`

## Global Constraints

- Build/test: `./build.sh --test` (this repo's script — vet, build, test). Emacs is required only at golden-freeze time, never by `go test`.
- No new Go dependencies.
- Backend normalization: lowercase (`#+ATTR_HTML:` → `"html"`). A bare `#+ATTR_:` (empty backend) is recorded NOWHERE — the collector requires a non-empty backend; run-forming behavior for it is untouched.
- Values stay raw in the AST; whitespace canonicalization (`canonWhitespace`/`org-oracle--canon`) happens only at dump/oracle time, exactly as `:name` does.
- Dump/oracle byte-equality rule (fixed by the spec): **backends alphabetical, values in source order within a backend**, emitted as ` :attr_<backend> ("v1" "v2")`.
- The absorbed-vs-standalone decision logic is UNTOUCHED — an ATTR run not followed by an attachable line still becomes `Keyword` nodes.
- Golden regeneration is deliberate: re-run the gen scripts and verify the diff is confined to fixtures that contain ATTR lines. **Unrelated golden drift (Emacs/org version skew) = STOP and report; never commit it silently, never bless a regression by refreshing** (golden_test.go's own rule).
- `gofmt -w` changed Go files before each commit.
- Commit trailers: `Co-Authored-By: Claude Fable 5 <noreply@anthropic.com>` and `Claude-Session: https://claude.ai/code/session_01BY9K6f19kv4Z4VzrvnyzHE`.

## File structure

| File | Change |
|---|---|
| `org/ast.go` | `AttrLine`, `Affiliated.Attrs` |
| `org/outline.go:583-605` | `collectPendingAffiliated` gains the ATTR arm |
| `org/attr_test.go` | new — collector + helper tests |
| `org/ast.go` (or new `org/attr.go`) | `AttrValues`, `AttrPlist`, `splitAttrTokens` |
| `org/dump.go:362-372` | `writeAffiliated` + new `writeAttrKeywords` |
| `tools/org-oracle.el:74-83` | attr emission in `org-oracle--affiliated-attrs` |
| `testdata/cases/attr-keywords.org` | new fixture |
| `testdata/oracle/*.sexp`, `testdata/adversarial/**/*.sexp` | regenerated where ATTR lines exist |

---

### Task 1: AST field + collector arm

**Files:**
- Modify: `org/ast.go:37-46` (`Affiliated`)
- Modify: `org/outline.go:583-605` (`collectPendingAffiliated`)
- Test: `org/attr_test.go` (new)

**Interfaces:**
- Consumes: `Parse(source string) *Document` (org/outline.go:12), `startsWithCI`, `affiliatedKeywordBase`, the `affiliatedNode` plumbing (all existing).
- Produces: `type AttrLine struct { Backend, Value string }`; `Affiliated.Attrs []AttrLine`. Tasks 2-3 rely on these names exactly.

- [ ] **Step 1: Write the failing tests** — create `org/attr_test.go`:

```go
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
	for _, child := range doc.Children {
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
	for _, child := range doc.Children {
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
```

- [ ] **Step 2: Run to verify failure**

Run: `./build.sh --test`
Expected: FAIL — `AttrLine` undefined / `Attrs` unknown field.

- [ ] **Step 3: Implement.** In `org/ast.go`, above `Affiliated`:

```go
// AttrLine is one absorbed #+ATTR_<BACKEND>: line, in source order.
// org-element stores affiliated ATTR keywords as per-backend ordered lists
// of raw value strings; plist parsing is an export-time reading (see
// AttrPlist), so the parser keeps lines, not maps.
type AttrLine struct {
	Backend string // normalized lowercase: "html", "latex", …
	Value   string // the raw line value, exactly as written
}
```

and extend the struct:

```go
type Affiliated struct {
	HasName    bool
	Name       string
	HasCaption bool
	Caption    []InlineObject
	Attrs      []AttrLine // every absorbed #+ATTR_* line, in source order
}
```

In `org/outline.go` `collectPendingAffiliated`, add a third arm to the switch:

```go
		case startsWithCI(keyBase, "ATTR_") && len(keyBase) > len("ATTR_"):
			pending.Attrs = append(pending.Attrs, AttrLine{
				Backend: strings.ToLower(keyBase[len("ATTR_"):]),
				Value:   value,
			})
```

- [ ] **Step 4: Run to verify pass**

Run: `./build.sh --test`
Expected: PASS — including every existing golden (dump.go does not emit `Attrs` yet, so no golden moves in this task).

- [ ] **Step 5: gofmt and commit**

```bash
gofmt -w org/ast.go org/outline.go org/attr_test.go
git add org/ast.go org/outline.go org/attr_test.go
git commit -m "org: record absorbed #+ATTR_* lines on Affiliated"
```

---

### Task 2: AttrValues + AttrPlist helpers

**Files:**
- Create: `org/attr.go`
- Test: `org/attr_test.go` (append)

**Interfaces:**
- Consumes (Task 1): `AttrLine`, `Affiliated.Attrs`.
- Produces: `func (a *Affiliated) AttrValues(backend string) []string`; `func (a *Affiliated) AttrPlist(backend string) map[string]string`. Spec B (personal-site) consumes both.

- [ ] **Step 1: Write the failing tests** — append to `org/attr_test.go`:

```go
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
```

- [ ] **Step 2: Run to verify failure**

Run: `./build.sh --test`
Expected: FAIL — `AttrValues`/`AttrPlist` undefined.

- [ ] **Step 3: Implement** — create `org/attr.go`:

```go
package org

import "strings"

// AttrValues returns backend's raw #+ATTR_<backend>: value lines, in source
// order. Backend matching is case-insensitive; a missing backend is nil.
func (a *Affiliated) AttrValues(backend string) []string {
	var out []string
	for _, line := range a.Attrs {
		if strings.EqualFold(line.Backend, backend) {
			out = append(out, line.Value)
		}
	}
	return out
}

// AttrPlist merges backend's lines with org-export-read-attribute's reading
// semantics: lines joined by a single space, tokenized into :key value…
// pairs — a token starting with ':' begins a new key, the value is the
// space-joined tokens until the next key, a double-quoted value is unquoted
// and may contain spaces, a key with no value maps to "", and a later
// occurrence of a key wins. Values are passed through literally ("nil" is
// not special here — that conversion is ox's business, not the reader's).
func (a *Affiliated) AttrPlist(backend string) map[string]string {
	tokens := splitAttrTokens(strings.Join(a.AttrValues(backend), " "))
	plist := map[string]string{}
	for i := 0; i < len(tokens); {
		if !strings.HasPrefix(tokens[i], ":") || len(tokens[i]) < 2 {
			i++ // stray token before any key: ignored, like ox
			continue
		}
		key := tokens[i][1:]
		i++
		var vals []string
		for i < len(tokens) && !strings.HasPrefix(tokens[i], ":") {
			vals = append(vals, tokens[i])
			i++
		}
		plist[key] = strings.Join(vals, " ")
	}
	return plist
}

// splitAttrTokens space-splits s, re-joining a double-quoted run (a token
// opening with '"' absorbs following tokens until one closes with '"') and
// stripping the outer quotes — token-level quoting, exactly ox's reading;
// inner quotes are not escaped or unescaped.
func splitAttrTokens(s string) []string {
	fields := strings.Fields(s)
	var out []string
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if strings.HasPrefix(f, `"`) && !(len(f) >= 2 && strings.HasSuffix(f, `"`)) {
			for i+1 < len(fields) {
				i++
				f += " " + fields[i]
				if strings.HasSuffix(fields[i], `"`) {
					break
				}
			}
		}
		if len(f) >= 2 && strings.HasPrefix(f, `"`) && strings.HasSuffix(f, `"`) {
			f = f[1 : len(f)-1]
		}
		out = append(out, f)
	}
	return out
}
```

- [ ] **Step 4: Run to verify pass**

Run: `./build.sh --test`
Expected: PASS.

- [ ] **Step 5: gofmt and commit**

```bash
gofmt -w org/attr.go org/attr_test.go
git add org/attr.go org/attr_test.go
git commit -m "org: AttrValues + AttrPlist — the ox-side reading of ATTR lines"
```

---

### Task 3: Dump + oracle emission, fixtures, golden freeze

**Files:**
- Modify: `org/dump.go:362-372` (`writeAffiliated`, new `writeAttrKeywords`)
- Modify: `tools/org-oracle.el:74-83` (`org-oracle--affiliated-attrs`, new `org-oracle--attr-keywords`)
- Create: `testdata/cases/attr-keywords.org`
- Regenerate: `testdata/oracle/*.sexp` (tier-1), `testdata/adversarial/**/*.sexp` (only if ATTR-bearing)

**Interfaces:**
- Consumes (Task 1): `Affiliated.Attrs`, `AttrLine`.
- Produces: the frozen dump form ` :attr_<backend> ("v1" "v2")` — alphabetical backends, source-ordered values, `canonWhitespace`-canonicalized, `writeQuoted`-quoted.

- [ ] **Step 1: Create the fixture** — `testdata/cases/attr-keywords.org`:

```org
#+ATTR_HTML: :width 600 :height 400
#+CAPTION: A sized image
[[file:pic.png]]

#+ATTR_HTML: :width 600
#+ATTR_HTML: :height 400 :alt "a b c"
#+NAME: two-lines
| a | b |

#+attr_html: :class low
#+ATTR_LATEX: :placement [H]
#+begin_quote
Mixed backends on one element.
#+end_quote

#+ATTR_HTML: :width 1

The keyword above is followed by a blank line, so it stays standalone.
```

- [ ] **Step 2: Extend the Go dump** — in `org/dump.go`, replace `writeAffiliated` and add the helper (add `"sort"` to imports if absent):

```go
func writeAffiliated(b *strings.Builder, affiliated Affiliated) {
	if affiliated.HasName {
		b.WriteString(" :name ")
		writeQuoted(b, canonWhitespace(affiliated.Name))
	}
	if affiliated.HasCaption {
		b.WriteString(" :caption (")
		writeInlineObjects(b, affiliated.Caption)
		b.WriteByte(')')
	}
	writeAttrKeywords(b, affiliated.Attrs)
}

// writeAttrKeywords emits " :attr_<backend> (\"v1\" \"v2\")" — backends
// alphabetical, values in source order within a backend, canonicalized
// like :name. The byte-equality rule is fixed by the attr-affiliated spec
// and mirrored in tools/org-oracle.el; change both or neither.
func writeAttrKeywords(b *strings.Builder, attrs []AttrLine) {
	if len(attrs) == 0 {
		return
	}
	byBackend := map[string][]string{}
	var backends []string
	for _, line := range attrs {
		if _, seen := byBackend[line.Backend]; !seen {
			backends = append(backends, line.Backend)
		}
		byBackend[line.Backend] = append(byBackend[line.Backend], line.Value)
	}
	sort.Strings(backends)
	for _, backend := range backends {
		b.WriteString(" :attr_" + backend + " (")
		for i, v := range byBackend[backend] {
			if i > 0 {
				b.WriteByte(' ')
			}
			writeQuoted(b, canonWhitespace(v))
		}
		b.WriteByte(')')
	}
}
```

- [ ] **Step 3: Extend the oracle** — in `tools/org-oracle.el`, add below `org-oracle--affiliated-attrs` and call it from there:

```elisp
(defun org-oracle--attr-keywords (n)
  "Emit \" :attr_<backend> (\\\"v1\\\" ...)\" pairs for element N.
Backends alphabetical, values in source order, canonicalized+quoted like
:name — the byte-equality rule fixed in the attr-affiliated spec (mirrored
by writeAttrKeywords in dump.go; change both or neither). Scans the node's
raw property plist for :attr_* keys; skips values that are not lists of
strings (e.g. org 9.7's :standard-properties vector cannot match, but be
conservative)."
  (let ((ps (and (consp n) (nth 1 n)))
        (pairs nil)
        (out ""))
    (while ps
      (let ((k (car ps)) (v (cadr ps)))
        (when (and (symbolp k)
                   (string-prefix-p ":attr_" (symbol-name k))
                   (listp v) v
                   (seq-every-p #'stringp v))
          (push (cons (symbol-name k) v) pairs)))
      (setq ps (cddr ps)))
    (dolist (pair (sort pairs (lambda (a b) (string< (car a) (car b)))))
      (setq out (concat out " " (car pair) " ("
                        (mapconcat (lambda (s)
                                     (org-oracle--quote (org-oracle--canon s)))
                                   (cdr pair) " ")
                        ")")))
    out))
```

and change `org-oracle--affiliated-attrs`'s final form from `out` to:

```elisp
    (concat out (org-oracle--attr-keywords n))
```

- [ ] **Step 4: Freeze goldens and verify confinement**

```bash
tools/gen-goldens.sh
tools/gen-adversarial-goldens.sh
git status --short testdata/
git diff --stat testdata/
```

Expected: `testdata/oracle/attr-keywords.sexp` is NEW; `affiliated.sexp` changes (the `tbl-attr` table finally shows `:attr_latex (":placement [H]")`); any adversarial `.sexp` that changes must belong to a fixture whose `.org` contains an `ATTR_` line (verify with `grep -l 'ATTR_'` over the changed fixtures' sources). **Any OTHER golden changing = Emacs/org version drift: STOP, restore with `git checkout -- <those files>`… no — STOP entirely and report BLOCKED with the diff; do not pick and choose.**

- [ ] **Step 5: Run to verify pass**

Run: `./build.sh --test`
Expected: PASS — the Go dump byte-matches every regenerated golden. A mismatch on an attr fixture means dump.go and the oracle disagree on the emission rule; fix the Go side to match Emacs (Emacs is the reference), and if Emacs emits something the spec's rule cannot express, report BLOCKED with both byte sequences.

- [ ] **Step 6: gofmt and commit**

```bash
gofmt -w org/dump.go
git add org/dump.go tools/org-oracle.el testdata/cases/attr-keywords.org \
        testdata/oracle/ testdata/adversarial/
git commit -m "org: dump + oracle emit :attr_* affiliated keywords; goldens refrozen"
```

(The `testdata/` adds pick up exactly the regenerated `.sexp` files plus the new fixture; `git status` in Step 4 already confirmed nothing else moved.)

---

## Self-review notes (already applied)

- Spec coverage: AST shape + collector (T1), helpers with ox reading semantics incl. quoting/later-wins/valueless (T2), dump + oracle + alphabetical-backend rule + fixtures + Emacs-frozen goldens (T3), absorbed/standalone untouched (T1 test + T3 fixture's standalone case), bare `ATTR_` exclusion (T1 test), case-insensitivity (T1 test + T3 fixture), `tbl-attr` finally asserted (T3 golden regen).
- Placeholder scan: clean.
- Type consistency: `AttrLine{Backend, Value}`, `Affiliated.Attrs`, `AttrValues(backend) []string`, `AttrPlist(backend) map[string]string`, `writeAttrKeywords`, `org-oracle--attr-keywords` — names match across tasks.
- Known judgment call recorded: `AttrPlist` does not nil-convert `"nil"` (ox does downstream); the helper doc says so, per spec.
