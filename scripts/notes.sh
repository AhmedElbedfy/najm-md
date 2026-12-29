#!/usr/bin/env bash
# Keeps each folder's NOTES.md in step with its code.
#   bash scripts/notes.sh check   fail if a folder's code changed after its NOTES.md stamp
#   bash scripts/notes.sh stamp   update the Code-SHA256 line in every NOTES.md (after updating the notes text)
# "Code" is the folder's own .go, .js, .mjs, .css, .html, .ps1, .manifest, .wxs and .xml files (not subfolders).
# third_party/ is skipped: it is a copy with its own stamps.
set -euo pipefail
export LC_ALL=C # same file order everywhere
mode="${1:-check}"
cd "$(dirname "$0")/.."
status=0
while IFS= read -r notes; do
  dir="$(dirname "$notes")"
  sum="$(find "$dir" -maxdepth 1 -type f \( -name '*.go' -o -name '*.js' -o -name '*.mjs' -o -name '*.css' -o -name '*.html' -o -name '*.ps1' -o -name '*.manifest' -o -name '*.wxs' -o -name '*.xml' \) -print0 | sort -z | xargs -0 cat | sha256sum | cut -d' ' -f1)"
  have="$(sed -n 's/^Code-SHA256: //p' "$notes")"
  if [ "$mode" = "stamp" ]; then
    sed -i "s/^Code-SHA256: .*/Code-SHA256: $sum/" "$notes"
  elif [ "$sum" != "$have" ]; then
    echo "NOTES out of date: $notes (code changed after its stamp). Update the notes, then run: bash scripts/notes.sh stamp"
    status=1
  fi
done < <(find . -name NOTES.md -not -path './.git/*' -not -path './third_party/*' | sort)
exit $status
