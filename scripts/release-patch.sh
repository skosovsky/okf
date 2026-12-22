#!/usr/bin/env bash
set -euo pipefail
[[ $(git branch --show-current) == main && -z $(git status --porcelain) ]] ||
  { echo 'Release requires a clean main branch' >&2; exit 1; }
head=$(git rev-parse HEAD)
remote=$(git ls-remote --exit-code origin refs/heads/main | cut -f1)
[[ "$head" == "$remote" ]] || { echo 'Push or update main first' >&2; exit 1; }
# Check the exact SHA being tagged, including platforms outside the local host.
for workflow in ci.yml action-integration.yml; do
  result=$(gh run list --repo skosovsky/okf --branch main --event push \
    --workflow "$workflow" --commit "$head" --limit 1 --json conclusion --jq '.[0].conclusion')
  [[ "$result" == success ]] || { echo "$workflow has not passed for $head" >&2; exit 1; }
done
tags=$(git ls-remote --refs --tags origin 'v*')
latest=$(printf '%s\n' "$tags" | awk -F/ '/\/v[0-9]+\.[0-9]+\.[0-9]+$/ {print $NF}' |
  sort -t. -k1.2,1n -k2,2n -k3,3n | tail -1)
[[ "$latest" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
git merge-base --is-ancestor "$latest" "$head"
[[ $(git rev-parse "$latest^{commit}") != "$head" ]] ||
  { echo "Already released $latest" >&2; exit 1; }
next="${latest%.*}.$(( ${latest##*.} + 1 ))"
git tag -a "$next" "$head" -m "OKF $next"
git push origin "refs/tags/$next"
