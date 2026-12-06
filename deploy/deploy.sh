#!/usr/bin/env bash
# Развёртывание на сервере: собрать образы и перезапустить сервисы, затем проверить /api/health.
# Пароли берутся из файла $RUBEZH_ENV_FILE (по умолчанию ~/rubezh/deploy/.env).
set -euo pipefail
cd "$(dirname "$0")/.."
ENV_FILE="${RUBEZH_ENV_FILE:-$HOME/rubezh/deploy/.env}"
if [ "$(realpath "$ENV_FILE")" != "$(realpath -m deploy/.env)" ]; then
  cp "$ENV_FILE" deploy/.env
fi
export IMAGE_TAG="${GITHUB_SHA:-$(git rev-parse --short HEAD 2>/dev/null || echo local)}"
docker compose -f deploy/docker-compose.yml up -d --build --remove-orphans
for i in $(seq 1 30); do
  if curl -fsS http://127.0.0.1:8095/api/health; then
    echo
    echo "развёрнуто: $IMAGE_TAG"
    docker image prune -f >/dev/null
    if [ "${SMOKE:-0}" = "1" ]; then
      # сквозная проверка (SMOKE=1): два бота играют короткую партию через сервер;
      # боты регистрируются как игроки, поэтому по умолчанию проверка выключена
      PROXY="$(grep -E '^BUILD_PROXY=' deploy/.env | cut -d= -f2- || true)"
      docker run --rm --network host -e HTTPS_PROXY="$PROXY" -e HTTP_PROXY="$PROXY" \
        -v "$PWD":/src -v rubezh-gocache:/root/go -w /src golang:1.27-alpine \
        go run ./tools/botmatch -server 127.0.0.1:8095 -lull 10 -timeout 5m
    fi
    exit 0
  fi
  sleep 2
done
echo "сервер не ответил на /api/health" >&2
docker compose -f deploy/docker-compose.yml logs --tail 50 server >&2
exit 1
