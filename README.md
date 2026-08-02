# go-org-mode

A from-scratch Go parser for Emacs [Org Mode](https://orgmode.org/) documents. It
reads `.org` into a typed AST and emits a **canonical S-expression** that is
verified **byte-for-byte against live Emacs `org-element`**.

```sh
$ jorg dump --canonical file.org
(document (section (paragraph (bold (plain-text "hello")) (plain-text "world"))))
```

## Why "byte-exact against Emacs" is the whole point

Org Mode has no authoritative written grammar. The [worg syntax
description](https://orgmode.org/worg/org-syntax.html) is a best-effort document,
but the **only complete specification of Org is the Emacs Lisp implementation**
(`org-element.el` and the parsing code around it). Behaviors live in that code
that no document captures — which is why every third-party Org reimplementation
has struggled to reach parity with real Emacs.

So this parser is built by **differential distillation** against Emacs itself:
Emacs is the teacher, `jorg` is the student, and
[`tools/org-oracle.el`](tools/org-oracle.el) is the query interface. Adversarial
`.org` inputs are run through both parsers and compared; wherever they differ,
`jorg` is the one that gets fixed. The output *is* Emacs's output — verified, not
guessed.

## Status

The parser is **complete and byte-exact against live Emacs on 474 adversarial
inputs** covering the full construct surface: headings, sections, paragraphs, the
six inline markups, lists, tables, drawers, blocks, keywords, comments, planning,
TODO, links (all forms), timestamps, footnotes, entities, LaTeX fragments,
sub/superscripts, macros, custom-id, affiliated keywords, fixed-width areas,
horizontal rules, statistics cookies, radio targets, and unicode/non-ASCII text.

In several places it now goes **past** the
[`jai-org-mode`](https://gitlab.com/corruptmemory/jai-org-mode) parser it was
ported from — e.g. document-wide radio-target activation and rune-aware
boundaries — because Emacs, not the Jai source, is the ground truth.

Since 2026-08 `#+ATTR_*` affiliated keywords are **recorded, not dropped**:
`Affiliated.Attrs` carries per-backend ordered raw lines (org-element's exact
representation, dual-suffix/charset rules Emacs-verified), and
`AttrValues`/`AttrPlist` give consumers the export-side reading — a
deliberately consumer-friendly variant of `org-export-read-attribute` whose
deviations are enumerated in the `AttrPlist` doc comment.

Since 2026-07 the parity axis includes **source positions**: every AST node
carries a `Span` (0-based byte offsets with org-element's exact
`:begin`/`:end`/`:contents-begin`/`:contents-end`/`:post-blank`/`:post-affiliated`
semantics), verified byte-for-byte against Emacs on every golden — the oracle
emits byte offsets via `position-bytes`, so the numbers in the goldens are
directly usable by Go consumers. Plain-text spans (canonicalized in dumps) are
guarded corpus-wide by `org/span_test.go` invariants instead, including
`source[Begin:End] == Raw`. The empirical position rules live in
[`docs/span-conventions.md`](docs/span-conventions.md) with proof excerpts from
live dumps (probe corpus under `testdata/span-probe/`), plus
[`FIXLOG-spans.md`](FIXLOG-spans.md) for the rules pinned during the parity fix
loop. `org.LineIndex` converts byte offsets to 1-based line / rune-counted
column for diagnostics.

A `.org` → HTML site generator is a planned later cycle.

## The conformance corpus

The distinctive artifact here is not only the parser but
[`testdata/adversarial/`](testdata/adversarial/): **474 `(input.org,
Emacs-canonical .sexp)` pairs** frozen from live Emacs `org-element`. It is a
portable, executable characterization of Emacs Org behavior — a distillation
dataset any Org reimplementation (not just this one) can train and test against.

- `tools/org-oracle.el` — the Emacs query harness (maps `org-element` to the
  canonical S-expression).
- `tools/gen-adversarial-goldens.sh` — freezes a golden `.sexp` beside each input
  from live Emacs.
- `org/golden_test.go` — the regression guard: dumps every input and byte-compares
  it to its frozen golden. It **needs no Emacs at test time** (it compares frozen
  bytes), so `./build.sh --test` guards parser behavior on any machine.

## Build & test

```sh
./build.sh          # build
./build.sh --test   # full suite, including the 474-input golden guard
go build -o jorg ./cmd/jorg
```

## Layout

| Path | What |
|------|------|
| `org/` | the parser, AST, and canonical dumper |
| `cmd/jorg/` | the `jorg dump --canonical` CLI |
| `testdata/cases/` + `testdata/oracle/` | feature-slice inputs + goldens |
| `testdata/adversarial/` | the 474-input Emacs conformance corpus + goldens |
| `tools/` | the Emacs oracle harness + golden generators |
| `FIXLOG*.md` | per-round record of every divergence found and fixed |

## Provenance

A Go port of [`jai-org-mode`](https://gitlab.com/corruptmemory/jai-org-mode) (a
from-scratch Jai Org parser), re-verified against live Emacs. The port and its
adversarial hardening were orchestrated with
[`ringer`](https://github.com/corruptmemory/ringer).

## License

[MIT](LICENSE) © 2026 Jim Powers
