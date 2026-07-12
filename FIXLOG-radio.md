# Radio Target Implementation

## Definition Recognition

- Added `RadioTarget` as an inline object for `<<<...>>>` spans parsed in normal object contexts.
- Radio targets are parsed only when target parsing is enabled, so restricted link-description parsing still treats `<<<...>>>` as plain text.
- `src` and `example` block values remain opaque because they are not parsed into inline objects.
- Canonical dumps omit `RadioTarget` objects with `isCanonicalEmpty`, preserving empty containers such as `(paragraph)` and `(bold)`.

## Activation Pass

- `ParseDocument` now runs a document-wide radio activation pass after the full tree is parsed.
- The pass first collects all parsed `RadioTarget` definitions, then walks eligible inline object lists and replaces matching `PlainText` ranges with plain links.
- `PlainText` now preserves raw source text alongside the collapsed canonical text so activated link `:path` values retain repeated spaces, tabs, and paragraph-internal line breaks.

## Matching Rules

- Matching is case-insensitive and preserves the occurrence spelling in the emitted link path/description.
- Whitespace runs in a definition match any non-empty whitespace run in the occurrence.
- Matches are blocked only by adjacent ASCII alphanumeric bytes; punctuation, underscore, quotes, slashes, hyphens, and whitespace are valid delimiters.
- At each start position, all definitions are tested and the longest consumed match wins, independent of definition order.

## Activation Contexts

Activated contexts:

- paragraph text
- heading titles
- table cells
- bold, italic, underline, strike-through
- footnote definition paragraphs
- inline footnote contents
- subscript contents

Skipped contexts:

- radio-target definition spans
- existing links, including descriptions
- code and verbatim markup
- source/example block values

## Verification

- Built with `cd /home/jim/projects/go-org-mode && export GOCACHE=/tmp/go-org-mode-gocache && go build -o /tmp/jorg-radio ./cmd/jorg`.
- Radio characterization: 31/31 matched live Emacs oracle.
- All adversarial inputs: 285/285 matched live Emacs oracle.
- `./build.sh --test` passed.
- No Tier-1 goldens were regenerated.
