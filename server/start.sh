#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p logs
exec 9>.api-start.lock
flock -n 9 || exit 1
if [[ -s api.pid ]]; then
  pid=$(cat api.pid)
  if [[ "$pid" =~ ^[0-9]+$ ]] && kill -0 "$pid" 2>/dev/null; then
    echo "PID $pid is active. Check api.pid before starting." >&2
    exit 1
  fi
fi
# The API loads ALIYUN_OSS_PROXY from .env unless already exported.
nohup setsid ./bin/api 9>&- </dev/null >>logs/api.log 2>&1 &
pid=$!
echo "$pid" > api.pid
for i in {1..50}; do
  kill -0 "$pid" 2>/dev/null || break
  if curl --noproxy '*' -fs --max-time 1 "http://127.0.0.1:${PORT:-3000}/health" >/dev/null; then
    echo "API started (PID $pid)"
    exit 0
  fi
  sleep 0.2
done
echo "Health check failed. Check logs/api.log and PID $pid." >&2
exit 1
