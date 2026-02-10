#!/usr/bin/env bash
# Stop services started by run-all-backend.sh
cd "$(dirname "$0")/.."
for f in .pid-user .pid-matching .pid-blockchain .pid-notification .pid-order; do
  [ -f "$f" ] && kill "$(cat "$f")" 2>/dev/null && rm -f "$f" && echo "Stopped $f"
done
echo "Stop the API Gateway with Ctrl+C if it's in the foreground."
