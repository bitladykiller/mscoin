#!/usr/bin/env bash

set -euo pipefail

# This helper keeps the migration workflow explicit: validate the toolchain,
# then print the generation plan without mutating the repository.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

"$ROOT_DIR/scripts/codegen-preflight.sh"
DRY_RUN=1 "$ROOT_DIR/scripts/gen-api.sh"
DRY_RUN=1 "$ROOT_DIR/scripts/gen-rpc.sh"
