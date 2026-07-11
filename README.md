# go-org-mode

A Go port of [`jai-org-mode`](https://gitlab.com/corruptmemory/jai-org-mode) — a
from-scratch parser for Emacs [Org Mode](https://orgmode.org/) documents. It reads
`.org` files into a typed AST and emits a **canonical S-expression**, verified
byte-exact against both the Jai `jorg` implementation and Emacs `org-element`.

**Status:** greenfield (parser first; a "prototype" HTML/blog generator is a later
cycle). See the design spec:
`docs/superpowers/specs/2026-07-11-go-org-mode-parser-port-design.md`.

The port is orchestrated with [`ringer`](https://github.com/corruptmemory/ringer)
and verified against the Jai `jorg` oracle plus a live-Emacs `org-element`
differential.
