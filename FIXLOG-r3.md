# R3 Fix Log

Final adversarial result: 474/474 inputs match the frozen Emacs goldens.

## A. Fixed-Width Elements

- Added `FixedWidth` AST nodes.
- Recognized consecutive lines whose trimmed text is `:` or starts with `: ` / `:\t`.
- Treated fixed-width runs as paragraph boundaries and canonical-omitted elements, matching the oracle's supported canonical subset.
- Kept real drawers distinct from fixed-width lines.

## B. Horizontal Rules

- Added `HorizontalRule` AST nodes.
- Recognized optionally indented lines of five or more dashes with only trailing whitespace.
- Treated rules as paragraph/list/block boundaries and canonical-omitted elements.
- Preserved four-dash lines as paragraph text.

## C. Unicode / Byte-vs-Rune Boundaries

- Made heading tag scanning rune-aware for accented and CJK tags.
- Made subscript/superscript body scanning accept Unicode letters, digits, and combining marks.
- Fixed plain-link and radio-target boundary checks so accented prefix/suffix text does not activate as a word boundary while preserving the observed CJK behavior in the goldens.
- Made footnote reference and definition labels accept Unicode word characters.
- Made entity parsing fall back to LaTeX fragments before Unicode word suffixes while preserving existing ASCII digit suffix behavior.
- Allowed Unicode drawer names.

## D. `#+CAPTION[short]:` Affiliated Form

- Extended keyword parsing to recognize an optional bracketed suffix in affiliated keyword names, including suffix text with spaces.
- Kept bracketed captions with whitespace visible as paragraph text when orphaned at EOF, matching Emacs for that edge case.

## E. Verse-Block Empty Plain Text

- Reused canonical empty-inline omission for inline objects written through block child paths.
- This drops whitespace-only `(plain-text "")` objects in verse blocks.

## F. Comment Blocks

- Treated `#+BEGIN_COMMENT` / `#+END_COMMENT` blocks as inert canonical-omitted blocks.
- Avoided parsing comment-block payload into visible children or radio target definitions.

## G. Degenerate / Edge Cases

- Rejected empty regular links like `[[]]` while preserving empty custom-id links like `[[#]]`.
- Tracked explicit empty/whitespace link descriptions so `[[x][ ]]` dumps `:desc ()`.
- Matched Emacs' odd empty-description recovery across adjacent links.
- Rejected empty-label footnote references `[fn:]` while preserving anonymous inline footnotes `[fn::]`.
- Matched single-bar table rows as rows with no cells.
- Stopped treating ordered-list `term :: body` text as descriptive-list tags.
- Added canonical-omitted statistics cookies in object streams.

## Verification

- `find testdata/adversarial -name '*.org'`: 474 inputs, 474 matched, 0 failures.
- `./build.sh --test`: passed.
