#!/bin/sh
# Create a private GitHub repository from floor/ for the factory to build in.
# Usage: scripts/new-floor.sh owner/name
set -e
repo=${1:?usage: scripts/new-floor.sh owner/name}
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cp -R "$here/floor/." "$tmp/"
name=${repo#*/}
sed -i.bak "s#example.com/floor#github.com/$repo#" "$tmp/go.mod" && rm -f "$tmp/go.mod.bak"
sed -i.bak "s#^\# floor#\# $name#" "$tmp/README.md" && rm -f "$tmp/README.md.bak"

cd "$tmp"
git init -q -b main
git add -A
git commit -qm "Start the factory floor"
gh repo create "$repo" --private --source . --push

gh label create factory         -R "$repo" --color FFB000 --description "The factory builds this issue" --force
gh label create factory:working -R "$repo" --color 1D76DB --description "A factory run is on it" --force
gh label create factory:failed  -R "$repo" --color B60205 --description "The factory stopped; see the last comment" --force

echo
echo "Ready: https://github.com/$repo"
echo "Next: turn it on in WorkAF (Factory > Repos), then file an issue labelled factory."
