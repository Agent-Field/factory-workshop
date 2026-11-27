#!/bin/sh
set -e
# Let git push over HTTPS with the same token gh uses.
gh auth setup-git >/dev/null 2>&1 || true
exec station "$@"
