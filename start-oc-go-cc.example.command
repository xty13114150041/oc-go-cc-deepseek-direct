#!/bin/zsh
set -euo pipefail

# Example helper for a user-managed launchd service.
# Copy this file and replace placeholders before use.

SERVICE_LABEL="${SERVICE_LABEL:-com.example.oc-go-cc-deepseek-direct}"
PLIST_PATH="${PLIST_PATH:-$HOME/Library/LaunchAgents/${SERVICE_LABEL}.plist}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:4002/health}"
LOG_DIR="${LOG_DIR:-$HOME/Library/Logs}"

LABEL="gui/$(id -u)/${SERVICE_LABEL}"

echo "[oc-go-cc-deepseek-direct] restarting launch agent..."
launchctl bootout "$LABEL" >/dev/null 2>&1 || true
launchctl bootstrap "gui/$(id -u)" "$PLIST_PATH"
launchctl kickstart -k "$LABEL"
sleep 1
echo "[oc-go-cc-deepseek-direct] health check:"
curl -sS "$HEALTH_URL"
echo
echo "[oc-go-cc-deepseek-direct] logs:"
echo "  stdout: $LOG_DIR/oc-go-cc-deepseek-direct.log"
echo "  stderr: $LOG_DIR/oc-go-cc-deepseek-direct.err.log"
