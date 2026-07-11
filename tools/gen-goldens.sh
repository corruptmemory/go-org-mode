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
