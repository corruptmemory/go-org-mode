# go-org-mode — Org Parser Port Design

**Date:** 2026-07-11
**Status:** Approved (design); pending implementation plan
**Repo:** `github.com/corruptmemory/go-org-mode` (`~/projects/go-org-mode`)
**Source of truth:** `~/projects/jai-org-mode` — read-only reference and oracle; **never modified by this project**.

## 1. Context & goal

`jai-org-mode` is a mature, from-scratch parser for Emacs [Org Mode](https://orgmode.org/) written in Jai: it reads `.org` files into a typed AST, emits a **canonical S-expression** (`jorg dump --canonical`), and has a preliminary org→HTML static-site generator (the `Blog` module). It is ~5,865 LOC of Jai across the `Org` and `Blog` modules, validated by a differential oracle against Emacs `org-element`.

**Goal:** produce an equivalent **Go** implementation of the Org **parser** (the `Org` module + the `jorg` CLI), byte-exact against the Jai/Emacs canonical form. This is also the first real-work test of the `ringer` orchestration tool — the port is delegated to CLI worker engines and verified by executing an oracle check on every task.

**This is a fresh repo, not a takeover of `jai-org-mode`.** The Jai project stays pristine: we read it as reference and run its `jorg` binary + its Emacs oracle to generate the ground truth we diff against.

## 2. Scope & non-goals

**In scope (this spec / first cycle):**
- The Org **parser**: `.org` → typed AST → canonical S-expr dump, matching the Jai `Org` module's supported surface (v1 + phases 1–8c: outline, paragraphs, the six text markups, links, keywords, blocks, drawers, plain lists, tables, inline objects — footnotes, targets, export snippets, line breaks, timestamps, sub/superscript, the 392-name entity table — affiliated keywords, LaTeX, comments, planning lines, macros, custom-id, search-options, link fidelity).
- The `jorg` CLI: `dump` (incl. `--canonical`), `check`, `outline`, `version`, `help`, with exit codes 0/1/2.
- The oracle harness in the new repo: committed golden S-exprs + a live-Emacs differential.

**Non-goals (deferred to later cycles, their own spec→plan):**
- The **Blog / HTML generator** (`Blog` module equivalent) — a "prototype" HTML generation cycle comes after the parser is solid.
- The broader homepage/blog site itself.
- Deferred org constructs the Jai parser also defers: citations, radio targets, diary timestamps, table formulas / `table.el` tables.

## 3. Success criteria

**Byte-exact canonical-S-expr parity** — a three-way agreement:

> **Go `jorg dump --canonical` ≡ Jai `jorg dump --canonical` ≡ Emacs `org-element`** (normalized by `tools/org-oracle.el`)

The Go port is "done for a construct" when its canonical dump byte-matches the Jai reference on that construct's oracle case(s) **and** survives the live-Emacs differential on adversarial inputs. "Functionally equivalent with its own canonical form" is explicitly **not** the bar — byte-exactness is what makes the checks executable and bulletproof. (The public Go API may be idiomatic; the *canonical dump* is the frozen verification contract.)

The **port target is the Jai parser** (we are porting *it*): goldens are generated from the Jai `jorg` binary. Emacs is the correctness backstop — as during the Jai build, the live differential can surface bugs in *either* parser.

## 4. Architecture (Go layout)

Mirror the Jai `Org` module so the port maps 1:1 and each source file is a reviewable unit:

```
go-org-mode/
  go.mod                      module github.com/corruptmemory/go-org-mode (go 1.26)
  build.sh                    house-standard build/test entry point (CGO_ENABLED=0)
  org/                        the parser library (package org)
    ast.go                    AST node types (mirror ast.jai)
    element_parser.go         block-level parse: headings, sections, paragraphs, lists, tables, blocks, drawers, keywords, planning, comments
    object_parser.go          inline parse: markup, links, footnotes, targets, timestamps, sub/superscript, entities, macros, latex
    outline.go                heading/outline structure
    entities.go               the 392-name entity table (vendored data)
    validate.go               whole-tree invariant walker (shared by `jorg check`)
    dump.go                   canonical S-expr emitter (mirror dump.jai; the verification contract)
  cmd/jorg/                   the jorg CLI (dump/check/outline/version/help; go-flags)
    main.go
  tools/
    org-oracle.el             VENDORED VERBATIM from jai-org-mode (Emacs org-element → canonical S-expr)
    oracle-diff.sh            adapted from jai-org-mode: diffs go-jorg vs live Emacs per .org file
    gen-goldens.sh            builds the Jai jorg once, generates testdata/oracle/*.sexp
  testdata/
    oracle/                   committed golden .sexp per oracle-case + corpus (Tier-1 check inputs)
    cases/                    the .org inputs (copied from jai-org-mode tools/oracle-cases + corpus)
  docs/superpowers/           specs + plans
```

Dependency direction: `cmd/jorg → org`; `org` is a pure library (stdlib only). The oracle tooling is test/dev infrastructure, not imported by the library.

## 5. The oracle harness (the heart of the design)

Two tiers, both derived from the same canonical S-expr contract.

### Tier 1 — frozen golden check (every porting task, fast, no Emacs)
- A setup step builds the Jai `jorg` once (`~/jai/jai/bin/jai-linux first.jai - jorg`) and runs `gen-goldens.sh` to emit canonical dumps for every oracle-case + corpus file into `testdata/oracle/*.sexp`. These are **committed**.
- Each porting task's **check** = `go-jorg dump --canonical <case>.org | diff testdata/oracle/<case>.sexp`. Deterministic, offline, and it prints exactly which node diverged (the check is the product — it must show *why* it fails, not just that it failed).
- Go unit tests (`org/*_test.go`, run via `build.sh --test`) run the same diffs as table tests so parity is enforced in CI-style locally too.

### Tier 2 — adversarial Emacs differential (review rounds, overfitting hunt)
- Review agents **generate novel/ad-hoc `.org` inputs** (not just the frozen corpus) and run `tools/oracle-diff.sh` = `go-jorg dump --canonical X` vs live `emacs -Q --batch -l tools/org-oracle.el --eval "(org-oracle-princ-file X)"`, diffing per file.
- This catches **overfitting/underfitting** — cases the frozen goldens never exercise — the technique that found a number of bugs during the Jai build. It runs as a first-class `adversarial-review` ringer round, periodically and before declaring the parser complete.
- Requirement: **every checking agent has host Emacs + the vendored oracle tooling in its spec.** Emacs 30.2 is present at `/usr/bin/emacs`.

`org-oracle.el` is language-agnostic (Emacs Lisp → canonical S-expr) and is reused **verbatim** from the Jai repo; it already mirrors the canonical `dump_tree` format the Go port must produce.

## 6. Port strategy — ringer orchestration

**One job, one artifact:** the whole port is one Ringside library entry, `run_name = "jai-org-to-go"`, accumulating each round as a version. Ringside (`ringer hud`) is up before any run.

### Probe first (validate the whole loop)
A one-task manifest: port the **AST + `dump.go` (canonical) + a trivial `outline` parse**, checked against the `outline.org` golden. This proves, at once: (a) the engine can read Jai and write correct Go, (b) the golden-diff check design works, (c) ringer runs real work end-to-end with Ringside showing it. **Nothing scales until the probe passes.**

### Then grow by feature-slice
After the skeleton, one ringer round per org-feature slice, mapped directly onto the Jai `tools/oracle-cases/*.org` (which are already organized by feature): markup → links → paragraphs → keywords → blocks → drawers → lists → tables → inline-objects → entities → affiliated → latex → comments/planning → macros/custom-id → link-fidelity. Each round:
- Same `run_name`; verified by that slice's committed golden (Tier 1).
- Reviewed on the Ringside artifact page, never by `cat`-ing files.
- Periodic Tier-2 adversarial Emacs sweep interleaved (and a full sweep before "parser complete").

Slices with genuinely disjoint file ownership may fan out in parallel git **worktrees**; coupled slices run sequentially (the parser is architecturally ordered: AST first, then element/object parsers, then outline/validate).

## 7. Engines & config

- **`codex`** — the **primary heavy lane** for the bulk of both porting and checking. On the **MAX plan (flat-rate subscription)**, so heavy use carries no marginal cost — the port is not budget-gated. Strong general worker at high reasoning effort; runs **unjailed** (`--sandbox workspace-write`), so it reaches host Emacs and the `~/.codex/skills/jai-language` **compile-verified** reference "for free." Every spec explicitly instructs the worker to load the `jai-language` skill.
- **`opencode`** (once the API key is in) — a **small, budget-aware exploration/bakeoff lane, NOT a bulk lane.** It is **pay-as-you-go with ~$20 of credit** (top-up-able), so running the whole port through it would be wasteful. Its max-plan menu exposes `claude-fable-5`, `claude-opus-4-8`, `gpt-5.2-codex`/`gpt-5.1-codex-max`, `glm-5.2`, `gemini-3.x`, `deepseek-v4-flash-free`, `deepseek-v4-pro`, etc. Use it deliberately: (a) audition **free/cheap** models first (`deepseek-v4-flash-free`, `glm-5.2`) on a low-stakes slice to seed the empty scoreboard, and (b) at most one focused **bakeoff** slice auditioning a pricier autonomous worker (`gpt-5.2-codex` / `fable-5`) against codex — with the spend named in the engine pitch so it's an explicit, vetoable decision. Watch the balance; Jim tops up only if a model earns it. Set `isolation = "none"` so opencode workers also see Emacs + the skills.
- **Config creation:** `ringer gen-config` → edit to define `[engines.codex]` + `[engines.opencode]` (isolation `none`), `state_dir`, `allow_full_access = false`. The opencode key is supplied when the config is ready.

## 8. Verification & testing

- **Parity:** Tier-1 golden diffs (per task + `build.sh --test` table tests) + Tier-2 adversarial Emacs differential.
- **Robustness:** port the Jai corpus survival suite intent — feed real-world `.org` through the Go parser, assert no crash/hang, no spurious errors, well-formed tree (via `validate.go`), even on unsupported constructs (which degrade to paragraph/plain-text by design).
- **CLI:** `jorg check` exercises `validate.go`; exit codes 0/1/2 tested.
- **Every check prints why it fails** (diff of expected vs actual S-expr), strict on substance (the tree proves X), tolerant only where format is genuinely free.

## 9. Risks & mitigations

| Risk | Mitigation |
|---|---|
| Workers misread niche Jai | `jai-language` compile-verified skill available to workers (codex unjailed; opencode via `isolation=none`) + the oracle-diff check catches semantic errors regardless. |
| Overfitting to frozen goldens | Tier-2 adversarial **live-Emacs** differential on generated inputs — the proven Jai-build technique. |
| Ringer unproven on real work | **Probe-first**: one small verified task before any batch; Ringside visible throughout. |
| Parser coupling breaks parallelism | Sequenced rounds (AST→parsers→outline/validate); parallel only for genuinely disjoint slices, in worktrees. |
| Jai binary / Emacs drift vs committed goldens | Goldens regenerated by `gen-goldens.sh`; a mismatch between a fresh Emacs differential and a committed golden is itself a finding to reconcile. |

## 10. Milestones

1. **Oracle harness ready** — Jai `jorg` built, `org-oracle.el`/`oracle-diff.sh` vendored, `testdata/oracle/*.sexp` generated + committed, `build.sh` green on an empty module.
2. **Probe passes** — AST + canonical dump + trivial outline, golden-verified, via ringer with Ringside.
3. **v1 subset parity** — outline, paragraphs, six markups, links, plain text (the original Jai v1) byte-exact.
4. **Feature-complete parser parity** — all oracle-cases + the reproducible corpus agreement set byte-exact, full adversarial Emacs sweep clean.
5. **(Next cycle)** — the "prototype" HTML/blog generator, its own spec→plan.
