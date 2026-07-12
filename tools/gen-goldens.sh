#!/usr/bin/env bash
# Generate byte-exact golden canonical dumps from live Emacs org-element.
# Run whenever the oracle changes. Goldens are committed.
set -euo pipefail
cd "$(dirname "$0")/.."
for f in testdata/cases/*.org; do
  base="$(basename "${f%.org}")"
  {
    emacs -Q --batch -l tools/org-oracle.el \
      --eval "(org-oracle-princ-file \"$(realpath "$f")\")" 2>/dev/null
    printf '\n'
  } > "testdata/oracle/${base}.sexp"
done
echo "froze $(ls testdata/oracle/*.sexp | wc -l) tier-1 goldens from Emacs org-element"
