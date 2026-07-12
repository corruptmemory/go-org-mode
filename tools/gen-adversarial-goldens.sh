#!/usr/bin/env bash
# Freeze byte-exact canonical goldens for the adversarial corpus from live
# Emacs org-element (the ground-truth oracle). Writes a co-located <input>.sexp
# beside each <input>.org under testdata/adversarial/. Run this whenever
# adversarial inputs are ADDED (a new sweep) or the Emacs/org version changes —
# it is the "demark conquered ground" step of every fix cycle.
#
# The goldens are committed and checked by org/golden_test.go, which needs NO
# Emacs: it compares the Go parser's canonical dump against these frozen bytes,
# so `go test ./...` (./build.sh --test) guards every conquered input on any
# machine. Emacs is required only HERE, at freeze time.
set -euo pipefail
cd "$(dirname "$0")/.."
n=0
while IFS= read -r f; do
  emacs -Q --batch -l tools/org-oracle.el \
    --eval "(org-oracle-princ-file \"$(realpath "$f")\")" 2>/dev/null > "${f%.org}.sexp"
  n=$((n + 1))
done < <(find testdata/adversarial -name '*.org' | sort)
echo "froze $n adversarial goldens from Emacs org-element"
