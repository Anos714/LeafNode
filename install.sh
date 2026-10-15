#!/usr/bin/env bash
set -e
# Quick installer: builds from source with Go 1.27+
if ! command -v go >/dev/null; then
  echo "go not found, install Go 1.27+ first"
  exit 1
fi
go build -o /tmp/leaf .
mkdir -p "$HOME/.local/bin"
mv /tmp/leaf "$HOME/.local/bin/leaf"
echo "installed to $HOME/.local/bin/leaf (ensure it is on PATH)"
"$HOME/.local/bin/leaf" --help | head -5
