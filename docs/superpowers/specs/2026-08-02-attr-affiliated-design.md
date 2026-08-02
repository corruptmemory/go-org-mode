# ATTR affiliated keywords — design

**Date:** 2026-08-02
**Branch:** attr-affiliated
**Status:** draft for review

## Goal

Stop dropping `#+ATTR_*` affiliated keywords. The run-former already
recognizes them (`isAffiliatedKeyword`) and absorbs their lines into the
element's affiliated span — the `affiliated.org` fixture's `#+ATTR_LATEX`
line sits inside its table's span today, provably (`post-affiliated`) — but
`collectPendingAffiliated` records only NAME and CAPTION, so ATTR values
vanish from the AST. This spec records them, org-element-faithfully, and
proves the shape against Emacs via the oracle.

Downstream driver (context, not a requirement of this repo): the
personal-site renderer needs `#+ATTR_HTML: :width 600 :height 400`-style
image attributes. This spec deliberately delivers the *generic* org-element
mechanism, not an HTML-specific one.

## AST shape (org-element-faithful)

org-element stores affiliated ATTR keywords as per-backend **ordered lists
of raw value strings** (`:attr_html ("line1" "line2")`); plist parsing
happens only at export time (`org-export-read-attribute`). Mirror that:

```go
// AttrLine is one #+ATTR_<BACKEND>: line's value, in source order.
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
```

- Backend = the key segment after `ATTR_`, lowercased
  (`#+ATTR_HTML:` → `"html"`). A bare `#+ATTR_:` (empty backend) is not an
  ATTR keyword — it stays whatever it is today.
- Values keep their raw text (no plist parsing, no whitespace collapsing
  beyond the existing keyword-value trim).
- Every element that carries `Affiliated` gets this for free; no new node
  kinds, so `Walk`'s exhaustiveness guard is untouched.
- `collectPendingAffiliated` gains one arm: keys matching org-element's
  exact affiliated-ATTR shape — `ATTR_` followed by one or more of
  `[-_A-Za-z0-9]` (`isAttrKeywordKey`, checked on the ORIGINAL key). A
  dual-value suffix (`#+ATTR_X[…]:`) or any other character makes the line
  an ordinary keyword, NOT affiliated — Emacs-verified at final review
  (adv-attr-nonaffiliated-shapes fixture); `isAffiliatedKeyword` uses the
  same predicate, so absorption and recording agree.

## Export-side helpers

Consumers want the ox-html reading without re-implementing it:

```go
// AttrValues returns the raw value lines for backend, in source order.
func (a *Affiliated) AttrValues(backend string) []string

// AttrPlist merges backend's lines with a deliberately consumer-friendly
// reading of org-export-read-attribute (deviations enumerated in the
// AttrPlist doc comment — quotes unquoted, quote-aware tokenization,
// later-wins matching the ox-html pipeline): lines joined by a single
// space, tokenized into :key value… pairs; a token starting with ':'
// begins a new key; the value is the space-joined tokens until the next
// key; double-quoted values are unquoted (quotes may contain spaces); a
// key with no value maps to ""; a later occurrence of a key wins.
func (a *Affiliated) AttrPlist(backend string) map[string]string
```

Backend matching is case-insensitive (`AttrValues("HTML")` ==
`AttrValues("html")`). These are pure helpers over `Attrs`; the parser
layer stays representation-only.

## Oracle and dump

Emacs is the reference implementation; the new field is proven, not
asserted:

- `tools/org-oracle.el` — `org-oracle--affiliated-attrs` grows attr
  emission: for each `:attr_<backend>` property present, emit
  ` :attr_<backend> ("v1" "v2" …)` with the same canonicalization/quoting
  the existing name emission uses. **Backend order is alphabetical, values
  in source order within a backend** — stated here once, implemented
  identically in both the oracle and dump.go; byte equality is the point,
  so the rule is fixed rather than inherited from org-element's incidental
  property order.
- `org/dump.go` — `writeAffiliated` emits the identical form from
  `Affiliated.Attrs` (alphabetical backends, source-ordered values).
- Goldens regenerate from actual Emacs via the existing `tools/` scripts
  (`gen-goldens.sh`, `gen-adversarial-goldens.sh`, `oracle-diff.sh`).

## Fixtures

- Extend `testdata/cases/affiliated.org`: the existing `tbl-attr` table
  finally asserts the `#+ATTR_LATEX: :placement [H]` it always contained.
- New case `testdata/cases/attr-keywords.org` covering: multi-line
  accumulation (two `#+ATTR_HTML:` lines on one element); mixed backends
  on one element; quoted values with spaces (`:alt "a b c"`); an ATTR run
  before a paragraph, a table, and a block; a trailing ATTR run before a
  blank line (stays standalone keyword nodes — existing absorbed/standalone
  logic is UNCHANGED by this spec); case-insensitivity
  (`#+attr_html:` lowercase in source).
- Unit tests for `AttrPlist`: quoting, later-wins, valueless keys, empty
  and missing backends, multi-line joins.

## Behavioral deltas (expected, deliberate)

- Absorbed ATTR lines: spans do not move (already absorbed today); the
  dump/oracle output for any fixture containing attrs changes — a golden
  wave in this repo.
- Final-review correction (ruled): `#+ATTR_HTML[x]:`-style non-affiliated
  shapes previously absorbed are now standalone keywords, matching Emacs —
  run-forming changed for exactly those malformed shapes.
- Standalone (non-absorbed) keyword handling is untouched: an ATTR run not
  followed by an attachable line still becomes `Keyword` nodes exactly as
  today.

## Out of scope

- Any HTML-specific interpretation of attr keys (`:width`, `:align`, …) —
  that is the consumer's business (personal-site Spec B).
- CAPTION dual-value (`#+CAPTION[short]:`) capture — pre-existing behavior,
  unchanged.
- Secondary-string parsing of attr values (org-element keeps them raw;
  so do we).
