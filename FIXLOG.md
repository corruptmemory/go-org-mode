# Emacs Adversarial Parser Fixlog

Final adversarial result: 108/108 inputs match live Emacs `org-element`.

## Class 1: Sub/Superscript Preceding Character

- Root cause: `trySubsuperscript` required the previous byte to be an ASCII word character, while Emacs accepts scripts after any non-whitespace byte when the payload is otherwise valid.
- Changed: `org/object_parser.go`, `trySubsuperscript`, `tryObject`, `tryMarkup`.
- Fix: allow script parsing after any non-whitespace previous byte, add the single `*` payload case, and give underline markup precedence when `_..._` is valid markup. This preserves existing underline behavior while enabling scripts after punctuation, closed markup wrappers, heading titles, table cells, list items, and link descriptions.

## Class 2: Node Property Key Casing

- Root cause: `buildDrawer` uppercased every parsed node-property key before storing it.
- Changed: `org/outline.go`, `buildDrawer`.
- Fix: preserve the original property key spelling from the source line.

## Class 3: Link Description Object Set

- Root cause: regular link descriptions reused the full inline object parser, so targets and timestamps were parsed inside descriptions.
- Changed: `org/object_parser.go`, `parseObjectsWithOptions`, `parseLinkDescriptionObjects`, `tryObject`, `tryRegularLink`.
- Fix: add inline parse options and parse link descriptions with targets and timestamps disabled, while retaining entities, macros, LaTeX, markup, links, and sub/superscripts.

## Class 4: Entity Trailing Boundary

- Root cause: digit-suffixed entities such as `frac12` were accepted even when a following letter continued the token.
- Changed: `org/object_parser.go`, `tryEntity`.
- Fix: reject a known digit-extended entity when it is immediately followed by an ASCII letter, then fall back to the shorter alphabetic entity when Emacs does so.

## Class 5: Affiliated Caption Across Comment

- Root cause: affiliated keyword lookahead treated a following comment line as an attachable element, so the caption became invisible metadata for the later table.
- Changed: `org/outline.go`, `parseSectionBody`.
- Fix: require the next line after affiliated keyword lines to be immediately non-blank and non-comment before absorbing the keywords.

## Class 6: Literal Block Comma Escapes

- Root cause: source and example block values kept Org's protective leading comma on lines such as `,*` and `,#+`.
- Changed: `org/outline.go`, `buildBlock`, `unescapeLiteralBlockContent`, `isCommaEscapedBlockLine`.
- Fix: strip one protective leading comma from raw src/example block content lines whose comma-shielded form starts with `*` or `#+`.

## Class 7: Braced Script Versus Macro Braces

- Root cause: braced sub/superscript parsing stopped at the first `}`, even when the braced region contained nested `{` from a macro.
- Changed: `org/object_parser.go`, `trySubsuperscript`.
- Fix: reject braced script parsing when a nested `{` appears before the closing brace, allowing the export snippet and macro objects to parse as Emacs does.

## Class 8: Property Drawer Classification

- Root cause: every drawer named `PROPERTIES` case-insensitively was classified as a property drawer, regardless of section position.
- Changed: `org/outline.go`, `parseSectionBody`, `buildDrawer`.
- Fix: classify a `PROPERTIES` drawer as a property drawer only when it appears at the start of a heading section after optional planning. A blank, comment, keyword, paragraph, block, list, table, or other element before it makes it a generic drawer, matching live Emacs for the mixed-case adversarial input.

## Tier-1 Goldens

No Tier-1 goldens under `testdata/oracle/` were regenerated. `./build.sh --test` passed after the parser changes.
