# go-org-mode Plan 1 — Oracle Harness + Probe

> **Execution note (this plan is hybrid, not subagent-driven):** Tasks 1–3 are deterministic bootstrapping the **controller executes directly** (build script, oracle harness, ringer config). Task 4 is the **probe — a real `ringer` run** (worker engine types the code; the oracle check verifies it), executed per the `ringer` skill playbook. Steps use `- [ ]` for tracking.

**Goal:** Stand up the byte-exact oracle harness in `go-org-mode` and prove the whole ringer→codex→oracle-check loop end-to-end on the smallest real slice (heading outline). Nothing scales until the probe passes.

**Scope:** Spec milestones 1–2. Feature-slice porting is a *later* plan, written after the probe teaches us how codex handles Jai→Go and how the checks behave.

**Reference:** `docs/superpowers/specs/2026-07-11-go-org-mode-parser-port-design.md`. Source of truth: `~/projects/jai-org-mode` (read-only; we build its gitignored `build_debug/jorg` and run its Emacs oracle, never editing tracked files).

## Global Constraints

- Go 1.26, module `github.com/corruptmemory/go-org-mode`, `CGO_ENABLED=0`. Build/test via `./build.sh` (to be created in Task 1).
- **The canonical S-expr contract is frozen** — the Go `jorg dump --canonical` output must byte-match the Jai reference. Observed format (from the Jai binary):
  - Root: `(document …)`.
  - Heading: `(heading :level N :title (<inline-objects>) <child-headings/sections>)`.
  - Section/paragraph (content under/before headings): `(section (paragraph <inline-objects>))`.
  - Inline objects: `(plain-text "…")`, `(bold <objs>)`, `(italic <objs>)`, `(underline <objs>)`, `(strike-through <objs>)`, `(verbatim "raw")`, `(code "raw")`. Note `verbatim`/`code` carry a raw string; `bold`/`italic`/`underline`/`strike-through` carry child objects.
  - Plain-text whitespace is collapsed to single spaces and trimmed (`canon_ws`), and strings are double-quoted with `\`/`"` escaped (mirror `dump.jai`).
- **The port target is the Jai parser** — goldens come from `build_debug/jorg`, not Emacs. Emacs is the Tier-2 adversarial backstop (later plan).
- `~/projects/jai-org-mode` is **never modified** (tracked files). Building its gitignored `build_debug/jorg` is allowed (its own `oracle-diff.sh` does the same).
- Jai compiler: `~/jai/jai/bin/jai-linux`. Emacs: `/usr/bin/emacs` (30.2). Ringside must be up (`ringer hud`) before the probe run.

## File Structure

- `build.sh` (create) — house-standard build/test entry.
- `org/doc.go` (create) — package declaration so the module compiles before the probe fills it.
- `tools/org-oracle.el` (create — copied verbatim from jai-org-mode) — Emacs oracle (used in the later adversarial plan; vendored now so it lives with the repo).
- `tools/oracle-diff.sh` (create — adapted) — diff `go-jorg` vs live Emacs per `.org` (later plan; committed now).
- `tools/gen-goldens.sh` (create) — build Jai `jorg`, emit `testdata/oracle/*.sexp` for every case.
- `testdata/cases/*.org` (create — copied from jai-org-mode `tools/oracle-cases/`) — the `.org` inputs.
- `testdata/oracle/*.sexp` (generated + committed) — the golden canonical dumps (Tier-1 check inputs).
- Probe deliverables (written by the ringer worker in Task 4): `org/ast.go`, `org/outline.go`, `org/dump.go`, `cmd/jorg/main.go`.

---

## Task 1: `build.sh` + compiling skeleton

**Files:** Create `build.sh`, `org/doc.go`.

- [ ] **Step 1: Write `build.sh`** (house standard — build + vet, `--test` runs tests):

```bash
#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0
echo "==> go vet"; go vet ./...
echo "==> go build"; go build ./...
if [[ "${1:-}" == "--test" ]]; then
  shift
  echo "==> go test"; go test "$@" ./...
fi
echo "OK"
```
Then `chmod +x build.sh`.

- [ ] **Step 2: Write `org/doc.go`** so the module compiles before the probe writes real code:

```go
// Package org parses Emacs Org Mode documents into a typed AST and emits a
// canonical S-expression byte-exact against the jai-org-mode reference.
package org
```

- [ ] **Step 3: Verify green** — Run `./build.sh`. Expected: `==> go vet` / `==> go build` / `OK`, exit 0.

- [ ] **Step 4: Commit** — `git add build.sh org/doc.go && git commit -m "build: house-standard build.sh + org package skeleton"`

---

## Task 2: Oracle harness + committed goldens

**Files:** Create `tools/org-oracle.el`, `tools/oracle-diff.sh`, `tools/gen-goldens.sh`, `testdata/cases/*.org`, `testdata/oracle/*.sexp`.

- [ ] **Step 1: Vendor the Emacs oracle + inputs** from the Jai repo:

```bash
mkdir -p tools testdata/cases testdata/oracle
cp ~/projects/jai-org-mode/tools/org-oracle.el tools/org-oracle.el
cp ~/projects/jai-org-mode/tools/oracle-cases/*.org testdata/cases/
```

- [ ] **Step 2: Write `tools/gen-goldens.sh`** — builds the Jai `jorg` and emits one golden per case:

```bash
#!/usr/bin/env bash
# Generate byte-exact golden canonical dumps from the Jai jorg reference.
# Run whenever the Jai reference changes. Goldens are committed.
set -euo pipefail
JAI="${JAI:-$HOME/jai/jai/bin/jai-linux}"
JAI_REPO="${JAI_REPO:-$HOME/projects/jai-org-mode}"
cd "$(dirname "$0")/.."
( cd "$JAI_REPO" && "$JAI" first.jai - jorg >/dev/null )   # builds build_debug/jorg
JORG="$JAI_REPO/build_debug/jorg"
for f in testdata/cases/*.org; do
  base="$(basename "${f%.org}")"
  "$JORG" dump --canonical "$f" > "testdata/oracle/${base}.sexp"
done
echo "generated $(ls testdata/oracle/*.sexp | wc -l) goldens"
```
Then `chmod +x tools/gen-goldens.sh` and run `./tools/gen-goldens.sh`.

- [ ] **Step 3: Sanity-check the probe golden** — Run `cat testdata/oracle/outline.sexp`. Expected exactly:
```
(document (heading :level 1 :title ((plain-text "A")) (heading :level 2 :title ((plain-text "B")))) (heading :level 1 :title ((plain-text "C"))))
```

- [ ] **Step 4: Write `tools/oracle-diff.sh`** (adapted from the Jai repo — points at the *Go* `jorg`; used by the later adversarial plan, committed now):

```bash
#!/usr/bin/env bash
# Differential oracle: diff the Go jorg's canonical dump against Emacs
# org-element (normalized by tools/org-oracle.el) per .org file. Needs Emacs.
set -euo pipefail
cd "$(dirname "$0")/.."
JORG="${JORG:-./bin/jorg}"
status=0
for f in "$@"; do
  ours="$("$JORG" dump --canonical "$f")"
  theirs="$(emacs -Q --batch -l tools/org-oracle.el \
              --eval "(org-oracle-princ-file \"$(realpath "$f")\")" 2>/dev/null)"
  if [ "$ours" = "$theirs" ]; then echo "OK    $f"; else
    echo "DIFF  $f"; diff <(printf '%s\n' "$theirs") <(printf '%s\n' "$ours") | sed 's/^/    /' || true; status=1
  fi
done
exit $status
```
Then `chmod +x tools/oracle-diff.sh`.

- [ ] **Step 5: Commit** — `git add tools testdata && git commit -m "oracle: vendor Emacs oracle + gen-goldens; commit golden canonical dumps"`

---

## Task 3: Ringer config for this project

**Files:** Create `~/.config/ringer/config.toml` (outside the repo).

- [ ] **Step 1: Generate a documented starter config** — Run `ringer gen-config -o ~/.config/ringer/config.toml` (from the ringer repo, or the installed binary).

- [ ] **Step 2: Edit for this project** — set `state_dir` (default `~/.ringer` is fine), `allow_full_access = false`, and define two engines. `[engines.codex]` with `isolation = "none"` (so it reaches host Emacs + the `jai-language` skill). `[engines.opencode]` with `isolation = "none"`, `model_default` a cheap model (e.g. `glm-5.2`), API key wired when supplied. Keep the codex `bin`/`args_template` at their gen-config defaults unless a smoke test says otherwise.

- [ ] **Step 3: Validate the config loads** — Run `ringer models` (or any config-reading command) against it; it must not error on parse/validate. `codex` is ready (MAX plan, already authed); `opencode` waits on Jim's key but must not block codex.

- [ ] **Step 4: Note** — no repo commit (config lives in `~/.config`). Record in the plan ledger that the config exists and codex is ready.

---

## Task 4: The probe — one ringer run (headings → canonical)

The smallest end-to-end slice: port the AST + outline parse + canonical dump for **headings only**, verified against `testdata/oracle/outline.sexp`. This proves codex-does-Jai→Go, the golden-diff check, and ringer end-to-end with Ringside.

**Deliverables (worker writes):** `org/ast.go`, `org/outline.go`, `org/dump.go`, `cmd/jorg/main.go`.

- [ ] **Step 1: Ringside up** — Run `ringer hud` (idempotent). Confirm http://127.0.0.1:8700 is live before running.

- [ ] **Step 2: Author the probe manifest** `scratch/probe.json` (a one-task manifest). The task spec must be self-contained and include:
  - **Role/boundary:** "You are porting a small slice of the Jai `jai-org-mode` Org parser to Go. Your working directory is the `go-org-mode` repo. Read the Jai source read-only at `~/projects/jai-org-mode/modules/Org/` (`ast.jai`, `outline.jai`, `element_parser.jai`, `dump.jai`). **Load the `jai-language` skill** for authoritative Jai syntax/semantics."
  - **Task:** implement, in Go, heading-outline parsing only — parse `.org` lines that are headings (`*`-prefixed, level = number of leading stars) into a nested AST (a heading owns deeper-level headings that follow it), with the heading title parsed as a single `plain-text` inline object for now. Emit the canonical S-expr in `org/dump.go` matching the frozen contract (see below). Wire `cmd/jorg/main.go` as `jorg dump --canonical <file>` printing the canonical dump (go-flags).
  - **File ownership (disjoint):** `org/ast.go`, `org/outline.go`, `org/dump.go`, `cmd/jorg/main.go`. Do not touch `org/doc.go`, `tools/`, `testdata/`, `build.sh`.
  - **Canonical contract (embed in the spec):** for input `* A\n** B\n* C` the output is exactly `(document (heading :level 1 :title ((plain-text "A")) (heading :level 2 :title ((plain-text "B")))) (heading :level 1 :title ((plain-text "C"))))`. Strings double-quoted, `\`/`"` escaped; no trailing newline beyond what the CLI prints.
  - **How to build/test (exact):** `./build.sh` must stay green; the acceptance check is the oracle diff (below).
  - **`task_type`:** `code-feature`. **`engine`:** `codex`. Reasoning effort high.
  - **`expect_files`:** `org/ast.go`, `org/outline.go`, `org/dump.go`, `cmd/jorg/main.go`.
  - **`check`** (executes the artifact; prints why it fails):
    ```bash
    set -e
    ./build.sh
    go build -o ./bin/jorg ./cmd/jorg
    got="$(./bin/jorg dump --canonical testdata/cases/outline.org)"
    want="$(cat testdata/oracle/outline.sexp)"
    if [ "$got" != "$want" ]; then
      echo "CANONICAL MISMATCH (outline.org)"; diff <(printf '%s\n' "$want") <(printf '%s\n' "$got"); exit 1
    fi
    echo "PROBE OK"
    ```

- [ ] **Step 3: Lint the manifest** — Run `ringer lint scratch/probe.json`. Fix any findings (unverifiable check, pointer spec, missing ownership).

- [ ] **Step 4: Run the probe** — Run `ringer run scratch/probe.json --identity go-org-port --run-name jai-org-to-go`. Watch Ringside.

- [ ] **Step 5: Post-run review ritual** — Read the run JSON in `~/.ringer/runs/`; if it retried or failed, read the raw worker log before deciding. Spot-check the produced `org/dump.go` for the canonicalization logic (quoting/whitespace). The artifact page is the review surface.

- [ ] **Step 6: Gate** — **Probe passes** = check green (`PROBE OK`) AND `./build.sh --test` green if any tests were added AND the diff is byte-exact. If it passes: commit the worker's deliverables (`git add org/ast.go org/outline.go org/dump.go cmd/jorg/main.go && git commit -m "org: probe — heading outline → canonical S-expr (ringer/codex, oracle-verified)"`), and STOP — the loop is proven; the feature-slice port gets its own plan. If it fails after one retry: read the log, decide whether it's a spec gap (fix the manifest) or an engine limitation (escalate to Jim with the evidence).

## Self-Review

- **Spec coverage:** milestone 1 (harness: build.sh, goldens, config) = Tasks 1–3; milestone 2 (probe) = Task 4. Feature-slice port deferred to Plan 2 by design.
- **No placeholders:** every command + the canonical contract + the check are concrete.
- **Probe is genuinely minimal + verifiable:** headings-only, one committed golden, an executed byte-diff check that prints the divergence.
- **Ringer skill honored:** Ringside first, self-contained on-camera spec, check verifies substance + prints why, one artifact (`jai-org-to-go`), review ritual.

---

## STATUS — COMPLETE (2026-07-11)

Executed. Harness (Tasks 1–3) + probe (Task 4) done. **Probe PASSED on the first codex attempt, byte-exact** — codex (gpt-5.5, xhigh reasoning) loaded the `jai-language` skill, read the Jai reference, and wrote clean idiomatic Go (`org/ast.go`, `org/outline.go`, `org/dump.go`, `cmd/jorg/main.go`); the oracle-diff check was green (commit `9dec7d5`). Controller independently re-verified: `./build.sh` green, `jorg dump --canonical outline.org` byte-matches `testdata/oracle/outline.sexp`, and git status showed only the four owned files (nothing staged). **The ringer → codex → oracle-diff loop is proven.**

**MANIFEST-MODE LESSON (Task 4 — the first live run caught this):** editing an EXISTING repo is ringer's **repo-feature** pattern, not isolated-taskdir. The first attempt set `workdir` = the repo, so the taskdir became an empty `<repo>/<key>` subdir with the codex sandbox scoped to it — no write access to the repo proper; the check would have failed. The correct shape (now in `scratch/probe.json`): `workdir` = a **scratch dir OUTSIDE the repo** (for `notes.md`); the worker edits the real repo via **absolute paths**; `engine_args` widens `sandbox_workspace_write.writable_roots=["<repo>"]`; the check `cd`s into the repo. See [[ringer-repo-editing-manifest]].

**Next:** Plan 2 = the feature-slice port (markup → links → paragraphs → … mapped onto the oracle-cases). Minor to tidy in Plan 2: the probe's redundant `Parse`/`ParseDocument` wrappers (extra API not requested).
