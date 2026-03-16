#!/usr/bin/env bash
set -euo pipefail

NATS_URL=${NATS_URL:-nats://localhost:4222}
MONGO_URI=${MONGO_URI:-mongodb://localhost:27017}
REDIS_ADDR=${REDIS_ADDR:-localhost:6379}

if ! command -v nc >/dev/null 2>&1; then
  echo "nc not found; skipping port checks"
  exit 0
fi

for target in "${NATS_URL#*//}" "${MONGO_URI#*//}" "$REDIS_ADDR" "localhost:9222"; do
  host=${target%%:*}
  port=${target##*:}
  nc -z "$host" "$port"
  echo "ok: $host:$port"
done

echo "smoke passed"
