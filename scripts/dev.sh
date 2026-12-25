#!/usr/bin/env bash
set -Eeuo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
ENV_FILE=${ENV_FILE:-"$ROOT/.env"}
WAIT_TIMEOUT=${WAIT_TIMEOUT:-180}
cd "$ROOT"

if [[ ! "$WAIT_TIMEOUT" =~ ^[1-9][0-9]*$ ]]; then
  printf '%s\n' 'WAIT_TIMEOUT must be a positive number of seconds.' >&2
  exit 1
fi
if ! docker info >/dev/null 2>&1; then
  printf '%s\n' 'Docker is unavailable. Start Docker Desktop and enable this distro under Settings > Resources > WSL Integration.' >&2
  exit 1
fi
docker compose version >/dev/null

# Share the pinned Go/goctl stage between code generation and application
# builds. Changes to the Dockerfile invalidate the local tools image.
prepare_tools() {
  local image="touchvideo-tools:$(cksum < deploy/backend.Dockerfile | awk '{print $1}')"
  if ! docker image inspect "$image" >/dev/null 2>&1; then
    docker build --target tools -t "$image" -f deploy/backend.Dockerfile .
  fi
  export TOUCHVIDEO_TOOLS_IMAGE="$image"
}

# Code generation also works before the application compiles.
case "${1:-}" in
  fmt|generate|model)
    prepare_tools
    run_tool() {
      docker run --rm --network none --user "$(id -u):$(id -g)" \
        -v "$ROOT/backend:/workspace/backend" "$TOUCHVIDEO_TOOLS_IMAGE" "$@"
    }
    case "$1" in
      fmt) run_tool gofmt -w . ;;
      generate)
        run_tool bash -ec '
          # goctl formats the input and rewrites shared files. Work on copies.
          mkdir /tmp/scaffold
          cp go.mod /tmp/scaffold/
          cp -R api /tmp/
          goctl api go --api /tmp/api/touchvideo.api --dir /tmp/scaffold --style go_zero --home ./tpls

          # Once a group has Go code, maintain both handler and logic by hand.
          shopt -s nullglob
          for dir in /tmp/scaffold/internal/handler/*; do
            [[ -d "$dir" ]] || continue
            group=${dir##*/}
            existing=(internal/{handler,logic}/"$group"/*.go)
            if (( ${#existing[@]} )); then
              echo "Skipping existing API group: $group"
              rm -rf /tmp/scaffold/internal/{handler,logic}/"$group"
            fi
          done
          cp -Rv --update=none /tmp/scaffold/. .
          echo "Update existing routes, types and service wiring by hand."
        '
        ;;
      model)
        run_tool bash -ec '
          shopt -s nullglob
          for dest in internal/model/*; do
            [[ -d "$dest" ]] || continue
            schemas=("$dest"/*.sql)
            (( ${#schemas[@]} )) || continue
            existing=("$dest"/*.go)
            if (( ${#existing[@]} )); then
              echo "Skipping existing models: $dest"
              continue
            fi
            # Keep the module directory name so goctl generates the matching Go package.
            goctl model mysql ddl --src "$dest/*.sql" --dir "/tmp/$dest" --style go_zero --home ./tpls
            chmod 644 "/tmp/$dest"/*.go
            cp -v --update=none "/tmp/$dest"/*.go "$dest/"
          done
        '
        ;;
    esac
    exit 0
    ;;
esac

if [[ ! -e "$ENV_FILE" ]]; then
  (umask 077; set -o noclobber; cat "$ROOT/.env.example" > "$ENV_FILE")
  printf '%s\n' 'Created local environment file from .env.example (development defaults).'
fi

new_auth_secret() {
  head -c 32 /dev/urandom | base64
}

if [[ "${1:-}" == up && -z "${AUTH_SECRET:-}" ]] && ! grep -Eq '^[[:space:]]*(export[[:space:]]+)?AUTH_SECRET[[:space:]]*=' "$ENV_FILE"; then
  secret=$(new_auth_secret)
  printf '\nAUTH_SECRET=%s\n' "$secret" >> "$ENV_FILE"
  unset secret
fi
if [[ "${1:-}" == test || "${1:-}" == check ]]; then
  AUTH_SECRET=$(new_auth_secret)
  export AUTH_SECRET EMAIL_MODE=disabled EMAIL_FROM= EMAIL_PASSWORD=
fi

dc() {
  docker compose --project-directory "$ROOT" --env-file "$ENV_FILE" \
    -f "$ROOT/deploy/compose.dev.yaml" "$@"
}

build() {
  prepare_tools
  dc config --quiet
  dc build api
}

run_tests() (
  # This generated project name is never the developer's Compose project.
  local test_project="touchvideo-test-$(date +%s)-$$"
  export API_PORT=0 ADMIN_USER_IDS=900000001
  tdc() { dc --project-name "$test_project" "$@"; }
  cleanup() {
    local status=$?
    trap - EXIT
    if ! tdc down --volumes --remove-orphans >/dev/null; then
      printf 'Could not fully clean test project: %s\n' "$test_project" >&2
      status=1
    fi
    exit "$status"
  }
  trap cleanup EXIT
  start_test() {
    tdc up -d --wait --wait-timeout "$WAIT_TIMEOUT" mysql redis
    tdc up -d --no-deps --wait --wait-timeout "$WAIT_TIMEOUT" api
  }
  assert_http() {
    local expected=$1 path=$2 status
    status=$(tdc exec -T api curl --silent --show-error --max-time 10 \
      -o /tmp/touchvideo-smoke.json -w '%{http_code}' "http://127.0.0.1:8080$path")
    if [[ "$status" != "$expected" ]]; then
      printf 'Expected HTTP %s for %s, got %s\n' "$expected" "$path" "$status" >&2
      return 1
    fi
  }
  sql() {
    tdc exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" exec mysql -u "$MYSQL_USER" -D "$MYSQL_DATABASE" -Nse "$1"' sh "$1"
  }
  redis_cli() {
    tdc exec -T redis sh -c 'REDISCLI_AUTH="$REDIS_PASSWORD" exec redis-cli "$@"' sh "$@"
  }

  start_test
  tdc run --rm --no-deps -e TOUCHVIDEO_TEST_ENV=1 -e TOUCHVIDEO_API_URL=http://api:8080 \
    -e TOUCHVIDEO_SLOW_UPLOAD="${TOUCHVIDEO_SLOW_UPLOAD:-0}" \
    api go test -tags integration -count=1 ./...
  local users_before video_key preview_key
  video_key=$(sql 'SELECT storage_key FROM videos ORDER BY id LIMIT 1')
  preview_key=$(sql "SELECT CONCAT(id, '-', process_key) FROM videos WHERE status = 'private' ORDER BY id LIMIT 1")
  [[ -n "$video_key" && -n "$preview_key" ]]
  users_before=$(sql 'SELECT COUNT(*) FROM users')
  [[ "$users_before" -gt 0 ]]
  tdc run --rm --no-deps api touchvideo-migrate
  [[ "$(sql 'SELECT COUNT(*) FROM users')" == "$users_before" ]]

  sql 'CREATE TABLE foundation_smoke (id INT PRIMARY KEY, value VARCHAR(32) NOT NULL) ENGINE=InnoDB; INSERT INTO foundation_smoke VALUES (1, "preserved");'
  redis_cli SET foundation:smoke preserved

  tdc stop redis
  assert_http 503 /readyz
  assert_http 200 /healthz
  tdc up -d --wait --wait-timeout "$WAIT_TIMEOUT" redis
  assert_http 200 /readyz
  tdc stop mysql
  assert_http 503 /readyz
  assert_http 200 /healthz
  tdc up -d --wait --wait-timeout "$WAIT_TIMEOUT" mysql
  assert_http 200 /readyz

  tdc stop api
  local api_container
  api_container=$(tdc ps --all --quiet api)
  if [[ "$(docker inspect --format '{{.State.ExitCode}}' "$api_container")" != 0 ]]; then
    printf '%s\n' 'API did not shut down gracefully.' >&2
    exit 1
  fi

  # Recreate containers and network while keeping this test project's volumes.
  tdc down
  start_test
  [[ "$(sql 'SELECT COUNT(*) FROM users')" == "$users_before" ]]
  [[ "$(sql 'SELECT value FROM foundation_smoke WHERE id = 1')" == preserved ]]
  [[ "$(redis_cli GET foundation:smoke)" == preserved ]]
  [[ "$(sql 'SELECT storage_key FROM videos ORDER BY id LIMIT 1')" == "$video_key" ]]
  tdc exec -T api test -s "/var/lib/touchvideo/videos/$video_key"
  [[ "$(sql "SELECT CONCAT(id, '-', process_key) FROM videos WHERE status = 'private' ORDER BY id LIMIT 1")" == "$preview_key" ]]
  tdc exec -T api test -s "/var/lib/touchvideo/videos/processed/$preview_key/preview.mp4"
  tdc exec -T api test -s "/var/lib/touchvideo/videos/processed/$preview_key/cover.jpg"

  local migration_error
  if migration_error=$(tdc run --rm --no-deps -e MYSQL_PASSWORD= api touchvideo-migrate 2>&1); then
    printf '%s\n' 'Missing configuration unexpectedly succeeded.' >&2
    exit 1
  elif [[ "$migration_error" != *"MYSQL_PASSWORD is required"* ]]; then
    printf 'Unexpected migration error: %s\n' "$migration_error" >&2
    exit 1
  fi
  printf '%s\n' 'Verified that migration rejects a missing MySQL password.'
  printf '%s\n' 'Integration, HTTP failure/recovery, repeat migration and volume persistence checks passed.'
)

case "${1:-}" in
  up)
    build
    dc up -d --wait --wait-timeout "$WAIT_TIMEOUT" mysql redis
    dc up -d --no-deps --wait --wait-timeout "$WAIT_TIMEOUT" api
    dc ps
    printf '%s\n' 'API is ready. Published address:'
    dc port api 8080
    ;;
  down) dc down ;;
  logs) dc logs --follow --tail 100 ;;
  ps) dc ps ;;
  migrate) build; dc run --rm --no-deps api touchvideo-migrate ;;
  check)
    build
    dc run --rm --no-deps api sh -ec '
      files=$(gofmt -l .)
      if [ -n "$files" ]; then printf "Unformatted Go files:\n%s\n" "$files"; exit 1; fi
      go vet ./...
      go test ./...
      go build ./...
    '
    ;;
  test) build; run_tests ;;
  *) printf 'Unknown command: %s\n' "${1:-}" >&2; exit 2 ;;
esac
