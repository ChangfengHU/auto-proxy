#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_ROOT"

echo "=== Auto Proxy Docker 部署 ==="
echo ""

# 1. 构建并推送镜像
"$SCRIPT_DIR/build-push.sh"

echo ""

# 2. 远程部署
"$SCRIPT_DIR/remote-run.sh"
