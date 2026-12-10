#!/usr/bin/env bash
# 本地执行：交叉编译后端并发布到服务器。
# 用法：SERVER_HOST=47.107.58.92 SERVER_USER=deploy ./deployments/deploy.sh
set -euo pipefail

: "${SERVER_HOST:?请设置 SERVER_HOST，例如 SERVER_HOST=47.107.58.92}"
SERVER_USER="${SERVER_USER:-deploy}"
APP_DIR="/opt/knowledgeos"

cd "$(dirname "$0")/.."

# 本地 Go 是便携版，没进系统 PATH。
if ! command -v go >/dev/null 2>&1 && [ -x /d/devtools/go/bin/go ]; then
  export PATH="/d/devtools/go/bin:$PATH"
fi

echo "==> 交叉编译 linux/amd64"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/server

echo "==> 上传二进制到 $SERVER_HOST"
scp bin/server "$SERVER_USER@$SERVER_HOST:/tmp/knowledgeos-server"

echo "==> 替换（保留上一版用于回滚）并重启"
ssh "$SERVER_USER@$SERVER_HOST" bash -s <<REMOTE
set -euo pipefail
sudo mv "$APP_DIR/server" "$APP_DIR/server.prev" 2>/dev/null || true
sudo install -m 0755 -o knowledgeos -g knowledgeos /tmp/knowledgeos-server "$APP_DIR/server"
rm -f /tmp/knowledgeos-server
sudo systemctl restart knowledgeos
for i in \$(seq 1 10); do
  if curl -fsS http://127.0.0.1:8081/api/v1/health >/dev/null 2>&1; then
    echo "==> 健康检查通过"
    curl -sS http://127.0.0.1:8081/api/v1/health
    exit 0
  fi
  sleep 1
done
echo "!! 服务未在 10 秒内就绪，查看日志：sudo journalctl -u knowledgeos -n 50 --no-pager" >&2
exit 1
REMOTE
