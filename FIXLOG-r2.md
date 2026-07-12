# Emacs Adversarial Parser Fixlog: Round 2

Final adversarial result: 254/254 inputs under `testdata/adversarial/` match live Emacs `org-element`.

## Cluster A: Dollar LaTeX Fragments

- Root cause: single-dollar LaTeX fragments were recognized only when the closing `$` was followed by the existing punctuation/space post-character set.
- Changed: `org/object_parser.go`, `dollarPostOK`.
- Fix: allow `^` after a single-dollar fragment so constructs such as `$m$^{n}` and `$x$^2` parse as `latex-fragment` plus superscript. `_` remains disallowed, matching Emacs for `$m$_n`.

## Cluster B: Balanced Braced Sub/Superscripts

- Root cause: braced scripts rejected any nested `{`, so balanced payloads such as `x_{a{b}c}` and `y^{\sqrt{z}}` stayed plain.
- Changed: `org/object_parser.go`, `trySubsuperscript`, `findBalancedScriptBrace`.
- Fix: use depth-counted brace matching for braced script payloads, while still rejecting macro brace groups beginning with `{{{` so the round-1 macro interaction remains aligned with Emacs.

## Cluster C: Headline Statistics Cookies

- Root cause: `[N/M]` and `[P%]` statistics cookies were parsed as headline title text.
- Changed: `org/outline.go`, `parseHeadline`, `parseHeadingTitleObjects`.
- Fix: omit headline statistics cookies and parse the title segments around them separately, preserving Emacs's object boundaries in canonical output.

## Cluster D: CLOCK Lines

- Root cause: `CLOCK:` lines were folded into surrounding paragraph text, including inside drawers.
- Changed: `org/ast.go`, `org/outline.go`, `org/dump.go`.
- Fix: add a `Clock` element, recognize `CLOCK:` lines in section parsing, and omit clocks from canonical dumps like the oracle.

## Cluster E: Table-Adjacent TBLFM

- Root cause: `#+TBLFM:` immediately following a table was emitted as a standalone keyword.
- Changed: `org/outline.go`, `parseTable`, `isTblfmLine`.
- Fix: consume immediate table formula lines as table-affiliated metadata rather than section children.

## Cluster F: Radio Targets In Table Cells

- Root cause: radio-style `<<<target>>>` text in table cells was left as plain text.
- Changed: `org/object_parser.go`, `parseTableCellObjects`, `tryRadioTargetSpan`; `org/outline.go`, `parseTableCells`.
- Fix: table-cell object parsing now omits radio targets while preserving simple `<<target>>` targets, matching the live oracle.

## Cluster G: Footnote References In Link Descriptions

- Root cause: link descriptions still parsed `[fn:label]` as a footnote reference.
- Changed: `org/object_parser.go`, `objectParseOptions`, `parseLinkDescriptionObjects`.
- Fix: disable footnote-reference parsing in regular link descriptions while keeping entities, macros, LaTeX, markup, links, and scripts enabled.

## Cluster H: Plain URL Balanced Parentheses

- Root cause: plain-link scanning stopped before `(`, so balanced trailing parenthesized URL path segments were excluded.
- Changed: `org/object_parser.go`, `tryPlainLink`, `scanPlainLinkEnd`.
- Fix: include balanced parentheses in plain links and roll back before unmatched opening parentheses.

## Cluster I: Tab-Indented Lists

- Root cause: list item detection counted only spaces for indentation.
- Changed: `org/outline.go`, `parseItemHeader`, `leadingListIndentOffset`, `findListRegionEnd`.
- Fix: accept tabs in list indentation and count each tab as eight columns for list nesting, without changing table byte-offset parsing.

## Cluster J: Boundary Edges

- Root cause: unterminated `#+begin_*` lines were emitted as empty blocks, and same-line footnote payloads beginning with `-` were parsed as lists.
- Changed: `org/outline.go`, `parseSectionBody`, `buildFootnoteDef`.
- Fix: require a matching `#+end_*` line before emitting a block, and keep list-looking same-line footnote payload text as paragraph content before parsing later lines normally.

## Tier-1 Goldens

No Tier-1 goldens under `testdata/oracle/` were regenerated. `./build.sh --test` passed after the parser changes.
