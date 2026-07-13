# AST Byte Positions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every AST node carries an org-element-faithful `Span` (0-based byte offsets), verified byte-exactly against live Emacs across all 504 goldens, plus a `LineIndex` for `file:line:col` diagnostics.

**Architecture:** A six-field `Span` struct embedded anonymously in every node (the existing `Affiliated` mixin pattern); absolute byte offsets threaded through the outline parser (which already walks them) and the object parser (which gains one `base int` parameter); both canonical dumpers extended in lockstep, with the elisp oracle emitting byte offsets via `position-bytes` so Go and Emacs dumps are numerically identical.

**Tech Stack:** Go (stdlib only), Emacs 30.2 batch (`tools/org-oracle.el`), existing golden pipeline (`tools/gen-goldens.sh`, `tools/gen-adversarial-goldens.sh`).

**Spec:** `docs/superpowers/specs/2026-07-13-ast-byte-positions-design.md` — where any code in this plan conflicts with `docs/span-conventions.md` (produced by Task 2 from live Emacs), **the conventions note wins**. The oracle is the spec.

## Global Constraints

- Build/test ONLY via `./build.sh` and `./build.sh --test` (never bare `go build` / `go test`).
- Goldens only ever come from Emacs — never bless parser output into a golden.
- Positions are 0-based byte offsets, half-open `[Begin, End)`; `-1` sentinel for absent contents.
- Plain-text nodes get NO span attributes in dumps/goldens (Go-side invariants cover them).
- Dump attribute order after each node tag: `:begin N :end N`, then `:contents-begin N :contents-end N` (only when contents exist), then `:post-blank N` (only when > 0), then `:post-affiliated N` (only when ≠ Begin), then all existing attributes unchanged.
- Work happens on branch `ast-byte-positions`; commit after every task.

---

### Task 1: Oracle span emission (`tools/org-oracle.el`)

**Files:**
- Modify: `tools/org-oracle.el` (add span helper; call it from every non-plain-text node case)

**Interfaces:**
- Produces: golden S-expressions where every element/object (NOT plain-text) carries span attrs per the Global Constraints order. Task 7's Go dumper must byte-match this output.

- [ ] **Step 1: Read the current dumper end-to-end** (236 lines) and how the gen scripts invoke Emacs (`tools/gen-goldens.sh`, `tools/gen-adversarial-goldens.sh`) — confirm the buffer holds the file's bytes as UTF-8 (needed for `position-bytes` to equal file byte offsets).

- [ ] **Step 2: Add the span-attribute helper** near the top of `org-oracle.el`:

```elisp
(defun org-oracle--byte (pos)
  "0-based byte offset for buffer character position POS."
  (1- (position-bytes pos)))

(defun org-oracle--span-attrs (n)
  "Span attributes for element/object N, or \"\" for strings/nil.
Order: :begin :end [:contents-begin :contents-end] [:post-blank] [:post-affiliated]."
  (if (or (null n) (stringp n)) ""
    (let* ((beg  (org-element-property :begin n))
           (end  (org-element-property :end n))
           (cbeg (org-element-property :contents-begin n))
           (cend (org-element-property :contents-end n))
           (pb   (or (org-element-property :post-blank n) 0))
           (pa   (org-element-property :post-affiliated n))
           (out  (format " :begin %d :end %d"
                         (org-oracle--byte beg) (org-oracle--byte end))))
      (when (and cbeg cend)
        (setq out (concat out (format " :contents-begin %d :contents-end %d"
                                      (org-oracle--byte cbeg) (org-oracle--byte cend)))))
      (when (> pb 0)
        (setq out (concat out (format " :post-blank %d" pb))))
      (when (and pa (/= pa beg))
        (setq out (concat out (format " :post-affiliated %d" (org-oracle--byte pa)))))
      out)))
```

- [ ] **Step 3: Wire it into every node case.** In `org-oracle--node`'s `pcase` (and the helpers `org-oracle--headline`, `org-oracle--link`, `org-oracle--item`), insert `(org-oracle--span-attrs n)` immediately after the opening tag string, before existing attributes. Example — `('section (concat "(section" (org-oracle--contents n) ")"))` becomes `('section (concat "(section" (org-oracle--span-attrs n) (org-oracle--contents n) ")"))`. The `stringp` branch (plain-text) is untouched. `org-data` (document) gets span attrs too.

- [ ] **Step 4: Smoke-test on one file.** Run the single-file dump path (`emacs --batch` per gen-script invocation) on `testdata/cases/affiliated.org`; verify output contains `:begin 0 :end`, that a `#+NAME:`-affiliated table shows `:post-affiliated` ≠ `:begin`, and that plain-text still has no positions.

- [ ] **Step 5: Commit** — `git commit -m "tools: oracle emits byte-offset span attributes"`.

### Task 2: Pin conventions empirically (`docs/span-conventions.md`)

**Files:**
- Create: `docs/span-conventions.md`
- Create: `scratch/span-probe/` (throwaway probe inputs; not committed)

**Interfaces:**
- Produces: the written per-type span conventions that Tasks 4–6 implement and Task 8 triages against.

- [ ] **Step 1: Author ~10 probe inputs** in `scratch/span-probe/` covering: nested headlines with trailing blank lines; a paragraph with `#+NAME:` + `#+CAPTION:`; indented paragraph inside a list item; inline markup with trailing spaces (`*b*   tail`); a quote block with interior blanks; a table; a footnote definition; UTF-8 multibyte text around markup (`héllo *wörld* ✓`); plain list with nested items; keyword + comment + fixed-width runs.

- [ ] **Step 2: Dump each with the extended oracle** and read off the conventions. Answer AT MINIMUM, with byte-offset examples pasted from real dumps: (a) headline `End` = end of entire subtree? what is headline `PostBlank`? (b) section `Begin`/`End`/`PostBlank`; (c) element `Begin` at line start vs after indentation; (d) object `End` extension over trailing spaces and what `PostBlank` counts (spaces? tabs?); (e) `ContentsBegin/End` for each markup kind (inside markers) and for blocks/drawers/items; (f) `PostAffiliated` exact placement; (g) multibyte: confirm offsets are true byte offsets; (h) paragraph `End` vs following element `Begin` (who owns blank lines).

- [ ] **Step 3: Write `docs/span-conventions.md`** — one section per question above, each with the convention stated in one sentence + a real dump excerpt as proof. This file is the arbiter for all Go-side span code.

- [ ] **Step 4: Commit** — `git commit -m "docs: pin org-element span conventions from live Emacs probes"`.

### Task 3: Span type, embedding, SpanOf, invariant suite (red)

**Files:**
- Modify: `org/ast.go` (Span type + embed in every node struct + Node interface method)
- Create: `org/span_test.go` (invariant walker over the full corpus)

**Interfaces:**
- Produces: `type Span struct { Begin, End, ContentsBegin, ContentsEnd, PostBlank, PostAffiliated int }`; `func SpanOf(n Node) *Span`; `Node` interface gains unexported `nodeSpan() *Span`. All later tasks set spans through the embedded field, e.g. `h.Span = Span{...}`.

- [ ] **Step 1: Add the Span type + accessor to `org/ast.go`:**

```go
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
```

- [ ] **Step 2: Embed `Span` anonymously in EVERY node struct** in `org/ast.go` (Document, Heading, Section, Paragraph, FixedWidth, HorizontalRule, PlainText, Bold, Italic, Underline, StrikeThrough, Subscript, Superscript, Verbatim, Code, Keyword, Block, PropertyDrawer, NodeProperty, Drawer, PlainList, Item, Table, TableRow, TableCell, FootnoteReference, FootnoteDefinition, Target, RadioTarget, ExportSnippet, LineBreak, Timestamp, StatisticsCookie, Entity, LatexFragment, LatexEnvironment, Comment, Planning, Clock, Macro, Link), and add `nodeSpan() *Span` to the `Node` interface. `LineBreak struct{}` becomes `LineBreak struct{ Span }`. Compile: `./build.sh` — the interface method forces completeness.

- [ ] **Step 3: Write the invariant walker** in `org/span_test.go`. It must parse every corpus input (same glob logic as `golden_test.go`) and assert, for every node reached via a full-tree walk (write a `walkNodes(doc, func(parent, n Node))` helper covering Children/Objects/Title/Tag/Caption/Items/Rows/Cells/Properties/Description):
  1. `0 <= Begin < End <= len(source)` (root Document of blank source exempt);
  2. `Begin <= PostAffiliated <= End`; when contents exist `PostAffiliated <= ContentsBegin`;
  3. contents both `-1` or `Begin <= ContentsBegin <= ContentsEnd <= End`;
  4. each child within parent: `parent.Begin <= child.Begin && child.End <= parent.End`;
  5. siblings ordered: `next.Begin >= cur.Begin`, and `next.Begin >= cur.End - wsSuffixLen(source[cur.Begin:cur.End])` where `wsSuffixLen` counts trailing `' '`, `'\t'`, `'\n'` bytes (tolerates the post-blank tail that Emacs assigns to `cur` while our scanner leaves it in the next PlainText);
  6. for every `PlainText` with `Raw != ""`: `source[Begin:End] == Raw`.

- [ ] **Step 4: Run and verify RED.** `./build.sh --test` → `span_test.go` fails everywhere with zero-value spans (invariant 1). Golden tests still green (dump untouched).

- [ ] **Step 5: Commit** — `git commit -m "org: Span type embedded in every node + corpus-wide span invariants (red)"`.

### Task 4: Outline/element span threading

**Files:**
- Modify: `org/outline.go` (ParseDocument, parseHeadline, parseHeadingTitleObjects, parseSectionBody, buildBlock, buildDrawer, buildFootnoteDef, parsePlainList, parseTable, collectPendingAffiliated, attach helpers)

**Interfaces:**
- Consumes: `Span` from Task 3; conventions from `docs/span-conventions.md`.
- Produces: `parseSectionBody(children *[]Node, body string, base int, source string, planningAllowed bool, bodyTrailingNewline bool)` — new `base` = absolute offset of `body` in source. All element constructors set spans. `parseHeadline(line string, lineStart int, ...)` tracks absolute offsets for Todo/Priority/Title.

- [ ] **Step 1: ParseDocument.** Headings: record each heading's start offset when pushed; a heading's `End` (whole subtree, per conventions note) is set when it is popped (next same-or-higher heading) or at EOF; `ContentsBegin/End` cover its section + child headlines; `PostBlank` per conventions. Sections: `Span{Begin: sectionStart, End: ..., ...}` set in `flushSection` (blank-line ownership per conventions note). Document: span over the whole source.

- [ ] **Step 2: parseHeadline offset tracking.** Replace progressive re-slicing with an explicit cursor: every `rest = rest[k:]` / `trimOrgLeft` advances a `restStart` absolute offset. Title objects: `parseHeadingTitleObjects(s, base)` passes absolute base per segment (it splits around statistics cookies — each `parseObjects(s[seg:i])` call becomes `parseObjects(s[seg:i], base+seg)`).

- [ ] **Step 3: parseSectionBody threading.** Every `pos`-relative construction adds `base`: paragraphs (`Begin: base+paraStart` adjusted for `trimOrgSpace`'s left trim; `PostAffiliated`/`Begin` pulled back to the first pending affiliated keyword line — track the affiliated run's start offset in `pendingAffiliatedStack`), fixed-width, horizontal rule, blocks (`ContentsBegin/End` = contentStart/contentEnd + base), drawers, latex environments, comments, keywords, clock/planning lines, footnote definitions, lists (item spans from item header offsets; `PlainList` spans item extents), tables (row = line span; cell = between-pipes span; cell objects via base). Recursive `parseSectionBody` calls (quote/center blocks, drawers, footnote defs, items) pass `base + contentStart`. `PostBlank` for elements = trailing blank lines per conventions note, computed where each element's extent is known.

- [ ] **Step 4: Affiliated keywords.** `collectPendingAffiliated` gains the absolute offset of each line: records the run's `Begin` (first affiliated line) and parses Caption via `parseObjects(value, base+valueOffsetInLine)` (add an offset-returning variant of `parseKeywordLine` for the value position). `attachAffiliated` sets the element's `Begin` to the affiliated run start and `PostAffiliated` to the element-proper start.

- [ ] **Step 5: Run `./build.sh --test`.** Expect: element-level invariants pass; object-level nodes still zero-valued and red. Goldens still green. Commit — `git commit -m "org: thread absolute spans through the outline parser"`.

### Task 5: Object parser span threading

**Files:**
- Modify: `org/object_parser.go` (parseObjects* gain `base int`; every try*/make* sets spans), `org/outline.go` call sites, `org/radio_targets.go` call sites if they call parseObjects.

**Interfaces:**
- Consumes: conventions note (object `End`/`PostBlank`, markup `ContentsBegin/End`).
- Produces: `parseObjects(text string, base int) []InlineObject`; `parseObjectsWithOptions(text string, base int, opts objectParseOptions)`; `parseLinkDescriptionObjects(text string, base int)`; `parseTableCellObjects(text string, base int)`; `makePlainText(raw string, begin int)`.

- [ ] **Step 1: Signatures.** Add `base int` to the four entry points and update every call site (compiler finds them all). Inside the scan loop, plain runs become `makePlainText(text[runStart:i], base+runStart)` with `Span{Begin: base+runStart, End: base+i, PostAffiliated: base+runStart, ContentsBegin: -1, ContentsEnd: -1}`.

- [ ] **Step 2: Per-object spans.** `tryObject(text, i, base, opts)`: each successful match sets `Begin = base+i`, tight end `= base+i+consumed`, then extends: `pb := countPostBlank(text[i+consumed:])` (spaces/tabs per conventions note); `End = base+i+consumed+pbBytes`, `PostBlank = pbCount`. **The scan cursor still advances by `consumed` only** — the whitespace stays in the following plain run (invariant 5 tolerates this by design). Container markup (bold/italic/underline/strike — NOT verbatim/code, which Emacs gives no contents bounds; see docs/span-conventions.md) sets `ContentsBegin/End` inside the markers and recurses with `parseObjectsWithOptions(inner, base+innerStart, opts)`. Links: description objects via `parseLinkDescriptionObjects(desc, base+descStart)`. Non-container objects (entity, target, timestamp, …) keep contents `-1`.

- [ ] **Step 3: trimOrgLeft adjustment.** The post-parse first-PlainText trim in `parseObjectsWithOptions` advances that node's `Begin` by the trimmed byte count (`Raw` keeps the untrimmed slice — invariant 6 checks `source[Begin:End] == Raw`, so `Raw` must be re-sliced to match the trimmed extent, or Begin advanced and Raw re-sliced together; keep `Raw == source[Begin:End]` true).

- [ ] **Step 4: Run `./build.sh --test`.** Invariants green except radio-target corpus inputs (post-pass still span-less). Goldens green. Commit — `git commit -m "org: thread absolute spans through the object parser"`.

### Task 6: Span-aware post-passes (invariants fully green)

**Files:**
- Modify: `org/radio_targets.go` (`activateRadioTargetsInPlainText`, `appendPlainTextSegment`)

**Interfaces:**
- Consumes: PlainText spans + `Raw` contiguity from Task 5.

- [ ] **Step 1:** In `activateRadioTargetsInPlainText`, all offsets are indices into `plainTextRaw(pt)`, which equals `source[pt.Begin:pt.End]`. Every emitted segment (plain or radio link) gets `Span{Begin: pt.Begin + segStart, End: pt.Begin + segEnd, ...}`; `appendPlainTextSegment` gains the absolute begin parameter.

- [ ] **Step 2: Run `./build.sh --test`** — the ENTIRE invariant suite over all 504 corpus inputs must be green, goldens untouched and green. Fix any stragglers surfaced by the walker (this step is the sweep that catches missed constructors). Commit — `git commit -m "org: span-aware radio-target activation; span invariants green corpus-wide"`.

### Task 7: Go dump emission + full golden regeneration + structure audit

**Files:**
- Modify: `org/dump.go` (span attrs per Global Constraints order; helper `writeSpanAttrs(b *strings.Builder, s *Span)`)
- Create: `tools/strip-span-attrs.sh` (audit helper)
- Regenerate: all 504 `testdata/**/*.sexp`

- [ ] **Step 1: `writeSpanAttrs`** in `dump.go`, called immediately after each node tag for every case EXCEPT `PlainText` (and the already-omitted FixedWidth/HorizontalRule):

```go
func writeSpanAttrs(b *strings.Builder, s *Span) {
	b.WriteString(" :begin ")
	b.WriteString(strconv.Itoa(s.Begin))
	b.WriteString(" :end ")
	b.WriteString(strconv.Itoa(s.End))
	if s.ContentsBegin >= 0 {
		b.WriteString(" :contents-begin ")
		b.WriteString(strconv.Itoa(s.ContentsBegin))
		b.WriteString(" :contents-end ")
		b.WriteString(strconv.Itoa(s.ContentsEnd))
	}
	if s.PostBlank > 0 {
		b.WriteString(" :post-blank ")
		b.WriteString(strconv.Itoa(s.PostBlank))
	}
	if s.PostAffiliated != s.Begin {
		b.WriteString(" :post-affiliated ")
		b.WriteString(strconv.Itoa(s.PostAffiliated))
	}
}
```

- [ ] **Step 2: Regenerate all goldens** via `tools/gen-goldens.sh` and `tools/gen-adversarial-goldens.sh` (Emacs is the only writer of goldens).

- [ ] **Step 3: Structure-identity audit.** `tools/strip-span-attrs.sh`: sed-strip ` :begin N :end N`, ` :contents-begin N :contents-end N`, ` :post-blank N`, ` :post-affiliated N` from a dump; run over every regenerated golden and byte-compare against `git show master:<golden>`. ZERO structural diffs allowed — any drift is an oracle-side bug to fix before proceeding.

- [ ] **Step 4: Commit** goldens + dumper — `git commit -m "org+testdata: span attrs in canonical dump; regenerate all 504 goldens from Emacs (structure-identical)"`. `./build.sh --test` is now the honest red: every span divergence is visible.

### Task 8: Divergence fix loop (to byte-green)

**Files:**
- Modify: `org/outline.go`, `org/object_parser.go` (wherever divergences point); `docs/span-conventions.md` (append newly-pinned conventions)

**Protocol (mirrors emacs-parity rounds 1–3):**

- [ ] **Step 1:** `./build.sh --test 2>&1 | <failure lister>` → cluster failing inputs by divergence class (post-blank counting, contents bounds per type, affiliated begins, subtree ends, multibyte arithmetic, …). Record the cluster list in the FIXLOG.
- [ ] **Step 2:** Per cluster: read the golden's expected span attrs vs ours on the smallest failing input; consult/extend `docs/span-conventions.md`; fix the Go computation; re-run the affected inputs; never edit a golden.
- [ ] **Step 3:** Repeat until `./build.sh --test` is fully green (goldens byte-exact + invariants). Create `FIXLOG-spans.md` documenting each cluster → fix, matching the house FIXLOG style.
- [ ] **Step 4:** Commit per cluster or per few clusters — `git commit -m "org: match Emacs span semantics on <cluster> (N inputs)"`.

### Task 9: LineIndex

**Files:**
- Create: `org/lineindex.go`, `org/lineindex_test.go`

**Interfaces:**
- Produces: `NewLineIndex(source string) *LineIndex`; `(ix *LineIndex) LineCol(offset int) (line, col int)` (line 1-based; col 1-based in runes); `(ix *LineIndex) LineStart(line int) int`.

- [ ] **Step 1: Failing tests first** (`lineindex_test.go`): table-driven over a fixture with LF lines, a UTF-8 line (`"héllo ✓ wörld"`), an empty line, and no trailing newline. Cases: offset 0 → (1,1); offset of line 2 start → (2,1); offset inside the UTF-8 line lands on rune-counted col (byte offset of `✓` → its rune column); offset == len(source) → last line, col past end; `LineStart` round-trips. Run `./build.sh --test`, expect compile failure (type undefined).
- [ ] **Step 2: Implement** — `lineStarts` built with one pass over the source (`lineStarts[0] = 0`, append after every `'\n'`); `LineCol` binary-searches (`sort.SearchInts`) then rune-counts `source[lineStart:offset]`... note: rune counting needs the source; store it: `type LineIndex struct { source string; lineStarts []int }`.
- [ ] **Step 3:** `./build.sh --test` green. Commit — `git commit -m "org: LineIndex for byte-offset -> line:col diagnostics"`.

### Task 10: Docs + finish

- [ ] **Step 1:** README: add the span-parity axis to the Emacs-distillation story (positions now oracle-verified on every golden; plain-text guarded by invariants).
- [ ] **Step 2:** Full `./build.sh --test` green; review `git log` tells the story; branch ready for Jim's review/PR (do NOT merge — Jim reviews the spec, plan, and diff).

## Self-Review Notes

- Spec coverage: Span type+PostAffiliated (T3), Phase-0 pinning (T1–2), outline threading (T4), object threading+trim+post-blank overlap (T5), radio pass (T6), dumpers+regen+structure audit (T7), fix loop (T8), LineIndex (T9), README (T10), error handling (none — total function, invariant-enforced), non-goals untouched.
- Types consistent: `Span` fields and `parseObjects(text, base)` signatures used identically across T3–T7.
- Known open point: exact `PostBlank` units and blank-line ownership are deliberately deferred to `docs/span-conventions.md` (T2) — this is the oracle-first discipline, not a placeholder.
