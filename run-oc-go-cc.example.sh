#!/bin/zsh
set -euo pipefail

# Example launcher for a local publishable setup.
# Copy this file, then replace the placeholder paths below for your machine.

PROJECT_DIR="${PROJECT_DIR:-$HOME/path/to/oc-go-cc-deepseek-direct}"
CONFIG_PATH="${CONFIG_PATH:-$HOME/.config/oc-go-cc/config.json}"
LOG_DIR="${LOG_DIR:-$HOME/Library/Logs}"

source "$HOME/.zshrc" 2>/dev/null || true

rotate_log() {
  local file="$1"
  local max_bytes=10485760
  if [[ -f "$file" ]]; then
    local size
    size=$(wc -c < "$file")
    if (( size >= max_bytes )); then
      mv -f "$file" "$file.1"
      : > "$file"
    fi
  fi
}

rotate_log "$LOG_DIR/oc-go-cc-deepseek-direct.log"
rotate_log "$LOG_DIR/oc-go-cc-deepseek-direct.err.log"

if [[ -z "${DEEPSEEK_API_KEY:-}" ]]; then
  echo "DEEPSEEK_API_KEY is not set" >&2
  exit 1
fi

exec "$PROJECT_DIR/bin/oc-go-cc" serve --config "$CONFIG_PATH"
