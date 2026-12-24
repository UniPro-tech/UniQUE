#!/bin/sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

docker compose \
  --project-name unique-test \
  --file "$ROOT_DIR/compose.test.yaml" \
  down --volumes --remove-orphans

docker compose \
  --project-name unique-test \
  --file "$ROOT_DIR/compose.test.yaml" \
  up --build --force-recreate --detach
