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
