#!/bin/sh
set -e

REDIS_DIR=/data/redis
mkdir -p "$REDIS_DIR"

# Сброс данных от отдельного redis-контейнера (другая версия RDB)
if [ -f "$REDIS_DIR/dump.rdb" ]; then
  if ! redis-check-rdb "$REDIS_DIR/dump.rdb" >/dev/null 2>&1; then
    rm -f "$REDIS_DIR/dump.rdb"
    rm -rf "$REDIS_DIR/appendonlydir"
  fi
fi

redis-server --daemonize yes \
  --appendonly yes \
  --dir "$REDIS_DIR" \
  --bind 127.0.0.1 \
  --port 6379

for i in $(seq 1 30); do
  if redis-cli -h 127.0.0.1 ping 2>/dev/null | grep -q PONG; then
    break
  fi
  sleep 0.2
done

iperf3 -s -D 2>/dev/null || true

export REDIS_URL="${REDIS_URL:-redis://127.0.0.1:6379/0}"
export IPERF_HOST="${IPERF_HOST:-127.0.0.1}"

exec /app/server
