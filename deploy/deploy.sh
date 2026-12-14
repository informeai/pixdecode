#!/usr/bin/env bash
# Deploy do pixdecode-api na VPS. Idempotente: rodar de novo atualiza.
set -euo pipefail
cd "$(dirname "$0")/.."

if ! command -v go >/dev/null 2>&1; then
  echo "instalando Go..."
  apt-get update -qq && apt-get install -y -qq golang-go
fi

echo "compilando..."
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /tmp/pixdecode-api ./cmd/pixdecode-api

install -d /opt/pixdecode-api
install -m 0755 /tmp/pixdecode-api /opt/pixdecode-api/pixdecode-api
install -m 0644 deploy/pixdecode-api.service /etc/systemd/system/pixdecode-api.service

systemctl daemon-reload
systemctl enable --now pixdecode-api
systemctl restart pixdecode-api
sleep 1
curl -fsS http://127.0.0.1:8081/healthz && echo
echo "pixdecode-api no ar em :8081"
