# AST Byte Positions — Design

**Date:** 2026-07-13
**Status:** Approved (brainstorm complete, pending implementation plan)

## Problem

The go-org-mode AST carries no source positions. Four consumers need them:

1. **Site build diagnostics** — personal-site's render/vet pipeline reporting
   errors as `file:line:col` pointing at the exact Org source span.
2. **Editor/LSP tooling** — future Org tooling needing precise spans
   (go-to-definition for targets/footnotes, folding, semantic highlighting).
3. **Deeper Emacs parity** — extend the distillation dataset: verify our spans
   against org-element's `:begin`/`:end` on the whole corpus, catching
   divergences the position-less dump cannot see.
4. **Source-mapped output** — renderers mapping output back to source (HTML
   data attributes, per-block bylines, incremental re-render).

Together these force: spans on **every** node (elements and inline objects),
**oracle-verified**, with a **line:col** conversion story.

## Decisions (made during brainstorm)

| Decision | Choice |
|---|---|
| Span semantics | **Emacs-shaped**: org-element's exact conventions, stored as 0-based byte offsets. `End` extends past trailing blanks (tracked by `PostBlank`). |
| Fields | `Begin`, `End`, `ContentsBegin`, `ContentsEnd`, `PostBlank`, `PostAffiliated` (six fields; `PostAffiliated` mirrors org-element's `:post-affiliated`). |
| Attachment | **Embedded struct** in every node (the `Affiliated` mixin pattern), not a side table — spans must survive post-parse rewrites (radio targets replace nodes). |
| Verification | **One canonical dump**: span attributes join the canonical S-expression; ALL goldens regenerated from live Emacs. No parallel golden format. |
| Units bridging | The **elisp oracle emits byte offsets** via `(1- (position-bytes pos))`; Go and Emacs dumps are numerically identical, no comparer-side conversion. |
| Plain-text in goldens | **Position-less** (the dump canonicalizes plain-text whitespace, so golden spans would fight normalization). PlainText spans exist in Go and are guarded by invariant tests, including `source[Begin:End] == Raw`. |
| Scope | Plumbing + regeneration + divergence fixes only. A span-targeted adversarial round (round 4) is a **separate follow-up effort**. |

## Design

### The `Span` type (`org/ast.go`)

```go
// Span records a node's location as 0-based byte offsets into the original
// source, with org-element's exact semantics: End extends past trailing
// blank lines/spaces (tracked by PostBlank).
type Span struct {
    Begin          int // first byte of the node (includes affiliated keywords)
    End            int // one past the node, INCLUDING post-blank (Emacs :end)
    ContentsBegin  int // interior start, -1 if the node has no contents
    ContentsEnd    int // interior end, -1 if the node has no contents
    PostBlank      int // Emacs :post-blank count (blank lines for elements, spaces for objects; exact per-type counting pinned in Phase 0)
    PostAffiliated int // where the element proper starts after #+NAME:/#+CAPTION: lines (Emacs :post-affiliated); == Begin when no affiliated keywords apply
}
```

- Embedded **anonymously** in every node struct: `Document`, all elements,
  all objects, plus `TableRow`, `TableCell`, `NodeProperty`, `Item`.
- Uniform access: `func SpanOf(n Node) *Span`, backed by an unexported
  `nodeSpan() *Span` method promoted from the embedding and added to the
  `Node` interface. One method definition serves all node types; the
  compiler forces every future node type to carry a span.
- Element `Begin` **includes** affiliated keyword lines (org-element
  convention); `PostAffiliated` marks where the element proper starts.
- Half-open interval: `source[Begin:End]` = node text + post-blank
  whitespace.

### Phase 0 — pin the spec empirically

Per-type conventions (a headline's `End` covers its whole subtree; what a
section's `PostBlank` counts; contents bounds per element type; post-blank
units for objects vs elements) are **pinned by dumping from Emacs, not from
documentation or memory**. Extend `tools/org-oracle.el` first, dump a dozen
representative corpus files, and write the observed conventions into
`docs/span-conventions.md`. That note is a durable distillation artifact and
the reference for every divergence triaged in the fix loop.

### Parser threading

- **Outline parser** (`org/outline.go`): already walks absolute byte offsets
  (`pos`, `sectionStart`, `sectionEnd`); heading/section/element spans are
  computed where those offsets already exist. `parseSectionBody` gains the
  section's base offset so element parsing inside it stays absolute.
- **Object parser** (`org/object_parser.go`):
  `parseObjectsWithOptions(text, base, opts)` — one new parameter, the
  absolute byte offset of `text` within the source. Every `tryObject` result
  converts relative match positions to absolute. All call sites (paragraph
  bodies, heading titles, captions, table cells, item tags, link
  descriptions, footnote inline content, …) are audited to pass the correct
  base. Any site that today passes *synthesized* (non-source-contiguous)
  text is surfaced by this audit and reworked to slice the source — the
  oracle rejects approximations.
- **Span-aware post-passes**:
  - `trimOrgLeft` advances the PlainText's `Begin` by the bytes it trims
    (it mutates `Text` only; `Raw` remains the contiguous source slice).
  - `activateRadioTargets` computes sub-spans arithmetically when splitting
    a PlainText: it already operates on `Raw`, so match offsets map directly
    onto the parent span.

### Dumpers (extended in lockstep)

Both dumpers emit, immediately after each node tag, in this order:

1. `:begin N :end N` — always;
2. `:contents-begin N :contents-end N` — only when contents exist;
3. `:post-blank N` — only when > 0;
4. `:post-affiliated N` — only when it differs from `Begin`;

then the existing attributes, unchanged. **Exception:** `plain-text` stays
position-less in goldens.

- Go side: `org/dump.go` (`DumpCanonical`).
- Oracle side: `tools/org-oracle.el`, converting Emacs's 1-based char
  positions to 0-based byte offsets with `(1- (position-bytes pos))`. Corpus
  files are UTF-8 with LF line endings, so buffer byte positions equal file
  byte offsets.
- Nodes the canonical dump omits (`FixedWidth`, `HorizontalRule`) still
  carry spans in Go, guarded by invariants only.

### Golden regeneration campaign

1. Rerun `tools/gen-goldens.sh` and `tools/gen-adversarial-goldens.sh`
   against the extended oracle; all 504 goldens are rewritten with span
   attributes.
2. **Structure-identity audit**: strip the span attributes from the
   regenerated goldens mechanically and confirm the result is byte-identical
   to the previous goldens. Any structural drift is an oracle-side bug fixed
   *before* the parser fix loop starts.
3. `go test ./...` goes red wherever Go span computation diverges from
   Emacs. Fix loop mirrors emacs-parity rounds 1–3: cluster failures by
   divergence class (post-blank counting, contents bounds per type,
   affiliated begin, subtree ends, …), fix per cluster, re-run to
   byte-green. Goldens only ever come from Emacs — never bless parser
   output.

### LineIndex (`org/lineindex.go`, new)

Positions stay byte offsets in the AST; conversion to human coordinates is a
separate concern (the `go/token.FileSet` split):

```go
type LineIndex struct{ lineStarts []int }

func NewLineIndex(source string) *LineIndex
func (ix *LineIndex) LineCol(offset int) (line, col int) // line 1-based; col 1-based, counted in runes
func (ix *LineIndex) LineStart(line int) int             // byte offset; raw material for LSP-style adapters
```

Built once per document by the consumer; O(log n) lookup. Rune-counted
columns serve human diagnostics; a future LSP layer (UTF-16 columns) builds
its own adapter on `LineStart` — out of scope now.

### Invariant tests (`org/span_test.go`, new; runs over the entire corpus)

Goldens verify spans against Emacs; invariants verify what goldens cannot
see (plain-text, dump-omitted nodes) and catch missed-constructor bugs. For
every corpus input, walk the tree and assert:

1. `0 ≤ Begin < End ≤ len(source)` for every node. (`End > Begin` also
   catches zero-value spans from a missed constructor — no real org-element
   node is empty. Sole permitted zero-width span: the root `Document` of an
   empty/blank source.)
2. `PostAffiliated`: `Begin ≤ PostAffiliated ≤ End`; when contents exist,
   `PostAffiliated ≤ ContentsBegin`.
3. Contents bounds: both `-1`, or `Begin ≤ ContentsBegin ≤ ContentsEnd ≤ End`.
4. Children lie within parent contents; siblings are ordered and
   non-overlapping.
5. For every `PlainText` with `Raw` set: `source[Begin:End] == Raw` — the
   round-trip guarantee, checkable without Emacs.

### Error handling

None to design: the parser remains a total function (no error paths today,
none added). The rule is *every constructor sets a span, always* — enforced
structurally by invariant #1 across the corpus, not by runtime checks.

### Performance

Six ints per node, zero extra allocations, no new passes. The golden suite's
runtime is the practical gate; no benchmark ceremony.

## Rollout order (previews the implementation plan)

1. **Phase 0 — pin the spec:** extend `org-oracle.el`; dump representative
   files; write `docs/span-conventions.md`.
2. **Phase 1 — plumbing:** `Span` type, embedding, `SpanOf`, outline
   threading, object-parser base offsets, span-aware post-passes. Verified
   by compilation + invariant suite only.
3. **Phase 2 — dumpers + regen:** extend `dump.go`; regenerate all goldens;
   structure-identity audit of the diff.
4. **Phase 3 — divergence fix loop** until byte-green
   (ringer-orchestrated, like prior parity rounds).
5. **Phase 4 — LineIndex + docs:** `lineindex.go`; README parity story
   gains the span axis.

## Non-goals

- **Adversarial round 4** (span-targeted corpus: UTF-8 boundaries,
  post-blank quirks, contents-bounds traps) — explicit follow-up effort.
- **LSP/UTF-16 column adapter** — future consumer builds on `LineStart`.
- **Incremental reparse** — spans are a prerequisite, not the feature.
- **Tight-span convenience accessors** (e.g. `TextEnd()`) — add when a
  consumer actually needs one; deriving from `End`/`PostBlank`/source is
  mechanical.
