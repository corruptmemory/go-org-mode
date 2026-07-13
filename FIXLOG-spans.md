# Span Fix Log

Final canonical result: 504/504 inputs match the Emacs span goldens.

## CLUSTER 1. Section and Element Ends Short by One

- Symptom: sections, paragraphs, keywords, table rows, node properties, and several line-oriented elements ended before the physical line newline or following blank separator.
- Affected count: about 400 first-divergence inputs.
- Root cause: `nextLine` returns text without the newline, but span construction often used `pos + len(line)` or trimmed all trailing Org whitespace. Blank separator lines were then discarded instead of being assigned as `:post-blank` to the previous element.
- Rule fixed: element spans use the physical next-line offset for line extent; blank separator lines extend the previous element `:end` and increment `:post-blank`; paragraph object parsing trims the final newline while paragraph spans keep the line extent.
- Representative input: `testdata/cases/affiliated.org`.

## CLUSTER 2. Heading Contents Begin Short by One

- Symptom: headings with body content reported `:contents-begin` at the headline newline byte instead of after it.
- Affected count: about 99 first-divergence inputs.
- Root cause: headline parsing only had the newline-stripped headline text and initialized contents from `lineStart + len(line)`.
- Rule fixed: headline parsing receives the physical next-line offset and initializes `:contents-begin` after the headline line newline; headings whose first section starts after leading blank lines use that section begin.
- Representative input: `testdata/cases/outline.org`.

## CLUSTER 3. Bodyless Heading Contents Bounds

- Symptom: bodyless headings emitted empty `:contents-begin`/`:contents-end` bounds.
- Affected count: 3 first-divergence inputs.
- Root cause: every parsed headline was initialized with contents bounds even when no section or child heading was later attached.
- Rule fixed: when closing a heading with no children, contents bounds are reset to absent; trailing blank lines under a bodyless heading remain `:post-blank`.
- Representative input: `testdata/cases/heading-full.org`.

## CLUSTER 4. Document and Section Contents Skip Leading Blanks

- Symptom: documents and sections that begin with blank lines reported contents from byte 0 instead of the first real element.
- Affected count: at least 1 first-divergence input.
- Root cause: document and section contents were initialized from the raw parse region start even when the region had leading blank lines.
- Rule fixed: document and section `:contents-begin` start at the first nonblank line; leading blank lines before a heading section also prevent a following `PROPERTIES` drawer from being treated as an immediate property drawer.
- Representative input: `testdata/adversarial/r2/whitespace-boundaries/01_leading_blank_keyword_paragraph.org`.

## CLUSTER 5. Link Description Contents Bounds

- Symptom: regular links and activated radio-target links with descriptions omitted `:contents-begin`/`:contents-end`.
- Affected count: at least 1 first-divergence input.
- Root cause: link spans were left as no-content spans and later only `:begin`/`:end` were filled in by generic object span finalization.
- Rule fixed: described regular links set contents bounds to the description region, and activated radio links set contents bounds over their generated description while preserving trailing-space `:post-blank`.
- Representative input: `testdata/adversarial/r2/whitespace-boundaries/25_no_trailing_newline_mid_list.org`.

## Additional Span Rules Exposed After First-Divergence Fixes

- Literal `src`, `example`, `export`, and `comment` blocks carry no contents bounds in the canonical dump, even though quote-like blocks do.
- Empty drawers, property drawers, footnote definitions, and empty list items omit contents bounds.
- Empty table cells use zero-width contents bounds; single-bar table rows also expose zero-width row contents.
- `#+TBLFM` lines extend the table `:end` but not table `:contents-end`.
