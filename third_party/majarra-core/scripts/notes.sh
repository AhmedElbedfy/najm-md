#!/usr/bin/env bash
# Keeps each folder's NOTES.md in step with its code.
#   scripts/notes.sh check   fail if any folder's .go files changed after its NOTES.md stamp
#   scripts/notes.sh stamp   update the Code-SHA256 line in every NOTES.md (do this after updating the notes text)
set -euo pipefail
mode="${1:-check}"
cd "$(dirname "$0")/.."
status=0
while IFS= read -r notes; do
  dir="$(dirname "$notes")"
  sum="$(find "$dir" -maxdepth 1 -name '*.go' -print0 | sort -z | xargs -0 cat | sha256sum | cut -d' ' -f1)"
  have="$(sed -n 's/^Code-SHA256: //p' "$notes")"
  if [ "$mode" = "stamp" ]; then
    sed -i "s/^Code-SHA256: .*/Code-SHA256: $sum/" "$notes"
  elif [ "$sum" != "$have" ]; then
    echo "NOTES out of date: $notes (code changed after its stamp). Update the notes, then run scripts/notes.sh stamp."
    status=1
  fi
done < <(find . -name NOTES.md -not -path './.git/*' | sort)
exit $status
