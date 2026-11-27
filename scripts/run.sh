#!/bin/sh
# Run one issue through a factory level without WorkAF.
# Usage: scripts/run.sh <level> owner/name <issue>
#   level: solve | solve_reviewed | plan_build | plan_gate_build
set -e
level=${1:?usage: scripts/run.sh <level> owner/name <issue>}
repo=${2:?owner/name}
issue=${3:?issue number}
af=${AGENTFIELD_URL:-http://localhost:${AGENTFIELD_PORT:-8080}}

id=$(curl -fsS -X POST "$af/api/v1/execute/async/factory.$level" \
  -H 'Content-Type: application/json' \
  -d "{\"input\": {\"repo\": \"$repo\", \"issue_number\": $issue}}" |
  sed -n 's/.*"execution_id": *"\([^"]*\)".*/\1/p')
echo "started $id  (watch it at $af/ui/executions/$id)"

while :; do
  body=$(curl -fsS "$af/api/v1/executions/$id")
  status=$(printf '%s' "$body" | sed -n 's/.*"status": *"\([^"]*\)".*/\1/p' | head -1)
  case $status in
    succeeded|failed|cancelled|timeout) printf '%s\n' "$body"; break ;;
  esac
  sleep 10
done
