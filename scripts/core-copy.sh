#!/usr/bin/env bash
# Fails if third_party/majarra-core is not the exact commit it was copied from.
# Compares git tree IDs, so it checks what is committed, not the working files.
set -euo pipefail
cd "$(dirname "$0")/.."
want="$(cat third_party/majarra-core.tree)"
have="$(git rev-parse HEAD:third_party/majarra-core)"
if [ "$want" != "$have" ]; then
  echo "third_party/majarra-core was changed here. Change majarra-core instead; see third_party/README.md."
  exit 1
fi
echo "third_party/majarra-core matches its original commit."
