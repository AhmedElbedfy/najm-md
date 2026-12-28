#!/usr/bin/env bash
# Prints "yes" if the newest commit is a merge whose files are exactly those of
# its pull request, and that pull request's ci run passed. Otherwise "no".
# ci.yml uses it to not repeat the desktop checks after a merge. Needs the full
# history and GH_TOKEN; REPO defaults to GITHUB_REPOSITORY.
set -euo pipefail
no() { echo "no: $1" >&2; echo no; exit 0; }
repo="${REPO:-$GITHUB_REPOSITORY}"
commit="${1:-HEAD}"

head="$(git rev-parse -q --verify "$commit^2")" || no "not a merge commit"
# The branch held everything main had, so its run tested what is on main now.
git merge-base --is-ancestor "$commit^1" "$head" || no "main moved on after the branch was updated"
[ "$(git rev-parse "$commit^{tree}")" = "$(git rev-parse "$head^{tree}")" ] || no "the merge changed files"
passed="$(gh api "repos/$repo/actions/workflows/ci.yml/runs?head_sha=$head&event=pull_request&status=success" --jq .total_count)" || no "GitHub didn't answer"
[ "$passed" -gt 0 ] || no "no passed run for $head"
echo "yes: $head passed" >&2
echo yes
