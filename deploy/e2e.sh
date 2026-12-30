#!/usr/bin/env bash
# End-to-end test of the production stack on this machine: builds the
# image, starts PostgreSQL, the API and Caddy over HTTPS, runs the journey
# test (and the phone app's own client if APP_DIR is set), then removes
# everything, data included.
set -euo pipefail
cd "$(dirname "$0")"
PROJECT=amal-jamaat-e2e
WORK=$(mktemp -d)
compose() { docker compose -p "$PROJECT" --env-file "$WORK/.env" -f docker-compose.yml -f docker-compose.e2e.yml "$@"; }
cleanup() { compose down -v --remove-orphans >/dev/null 2>&1 || true; rm -rf "$WORK"; }
trap cleanup EXIT

docker build -q -t amal-jamaat:e2e --build-arg VERSION=e2e ../server >/dev/null
KEYGEN=$(docker run --rm --entrypoint /usr/local/bin/keygen amal-jamaat:e2e)
WORDS=$(printf '%s\n' "$KEYGEN" | sed -n '2p' | xargs)
OWNER=$(printf '%s\n' "$KEYGEN" | sed -n 's/^OWNER_PUBLIC_KEY=//p')
cat > "$WORK/.env" <<ENV
DOMAIN=localhost
ACME_EMAIL=e2e@example.org
POSTGRES_PASSWORD=$(head -c 24 /dev/urandom | base64 | tr -dc A-Za-z0-9)
OWNER_PUBLIC_KEY=$OWNER
ENV

compose up -d --wait
compose cp caddy:/data/caddy/pki/authorities/local/root.crt "$WORK/root.crt" >/dev/null

echo "e2e: stack up, running the journey test"
(cd ../server && E2E_BASE_URL=https://localhost:18443 E2E_CA_FILE="$WORK/root.crt" E2E_OWNER_WORDS="$WORDS" \
  go test -count=1 -tags e2e -v ./e2e/ 2>&1 | grep -E "^(=== RUN|--- |PASS|FAIL|ok)|e2e_test.go")

if [ -n "${APP_DIR:-}" ]; then
  echo "e2e: running the phone app's client against the stack"
  (cd "$APP_DIR" && E2E_BASE_URL=https://localhost:18443 E2E_OWNER_WORDS="$WORDS" \
    ${PHP:-php} -d curl.cainfo="$WORK/root.crt" -d openssl.cafile="$WORK/root.crt" "$(cd "$OLDPWD" && pwd)/e2e-app.php")
fi
echo "e2e: api log (should hold no request lines):"
compose logs --no-color api | sed 's/^/  /'
