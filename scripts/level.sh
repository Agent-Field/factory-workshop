#!/bin/sh
# Switch a repository to a factory level by committing that level's
# .codeaf/factory.yaml to its default branch.
# Usage: scripts/level.sh <1-4> owner/name
set -e
n=${1:?usage: scripts/level.sh <1-4> owner/name}
repo=${2:?owner/name}
here=$(cd "$(dirname "$0")/.." && pwd)
src=$(ls "$here"/0"$n"-*/factory.yaml 2>/dev/null | head -1)
[ -f "$src" ] || { echo "no level $n"; exit 1; }

path=.codeaf/factory.yaml
sha=$(gh api "repos/$repo/contents/$path" --jq .sha 2>/dev/null || true)
content=$(base64 < "$src" | tr -d '\n')
gh api -X PUT "repos/$repo/contents/$path" \
  -f message="factory: level $n" -f content="$content" ${sha:+-f sha="$sha"} --jq .commit.html_url
echo "$repo now runs level $n ($(grep -o 'factory\.[a-z_]*' "$src"))"
