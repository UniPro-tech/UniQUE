#!/bin/sh
# Security regression checks for the isolated Compose environment.
# This script intentionally asserts that the former vulnerable endpoints are
# unavailable until the verified WebAuthn implementation is deployed.
set -eu

COMPOSE_FILE=${COMPOSE_FILE:-compose.security.yaml}

wait_for() {
  for _ in $(seq 1 60); do
    if docker compose -f "$COMPOSE_FILE" exec -T front bun -e '
      const [auth, api] = await Promise.all([
        fetch("http://auth:8080/health"),
        fetch("http://api:8080/health"),
      ]);
      process.exit(auth.ok && api.ok ? 0 : 1);
    ' >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
  done
  echo "Auth and API services did not become ready" >&2
  return 1
}

expect_status() {
  label=$1
  expected=$2
  shift 2
  actual=$(curl -sS -o /dev/null -w '%{http_code}' "$@")
  if [ "$actual" != "$expected" ]; then
    echo "$label: expected HTTP $expected, got $actual" >&2
    return 1
  fi
  echo "ok: $label ($actual)"
}

wait_for

# The former raw-ID WebAuthn routes must not be reachable by either the
# internal network or the public gateway.
expect_status "raw WebAuthn authentication begin is blocked by gateway" 403 \
  -X POST http://localhost:18000/internal/webauthn/authenticate/begin \
  -H 'content-type: application/json' --data '{"user_id":"attacker"}'
expect_status "raw WebAuthn registration finish is blocked by gateway" 403 \
  -X POST http://localhost:18000/internal/webauthn/register/finish \
  -H 'content-type: application/json' --data '{}'
expect_status "anonymous session reissue is blocked by gateway" 403 \
  -X POST http://localhost:18000/internal/sessions/reissue \
  -H 'content-type: application/json' --data '{"user_id":"attacker"}'

# Public directory enumeration and public access to every internal path are
# forbidden at the gateway boundary.
expect_status "anonymous user directory is rejected" 401 http://localhost:18001/users
expect_status "Auth internal routes are blocked by gateway" 403 \
  -X POST http://localhost:18000/internal/authentication
expect_status "API internal routes are blocked by gateway" 403 \
  http://localhost:18001/internal/users

echo "Security regression checks passed."
