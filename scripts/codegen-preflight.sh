#!/usr/bin/env bash

set -euo pipefail

# This script validates the local toolchain and the source manifests that drive
# go-zero regeneration. It is intentionally read-only so it can be run before
# every migration step.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

require_tool() {
  local tool_name="$1"
  if ! command -v "$tool_name" >/dev/null 2>&1; then
    echo "missing required tool: $tool_name" >&2
    exit 1
  fi
}

print_version() {
  local label="$1"
  shift
  printf '%-18s %s\n' "$label" "$("$@")"
}

check_file() {
  local path="$1"
  if [[ ! -f "$ROOT_DIR/$path" ]]; then
    echo "missing manifest file: $path" >&2
    exit 1
  fi
}

require_tool goctl
require_tool protoc
require_tool protoc-gen-go
require_tool protoc-gen-go-grpc

echo "Toolchain"
print_version "goctl" goctl --version
print_version "protoc" protoc --version
print_version "protoc-gen-go" protoc-gen-go --version
print_version "protoc-gen-go-grpc" protoc-gen-go-grpc --version

echo
echo "Shared PB compatibility"
if "$ROOT_DIR/scripts/check-proto-toolchain.sh" >/tmp/mscoin-proto-toolchain-check.$$ 2>&1; then
  cat /tmp/mscoin-proto-toolchain-check.$$
else
  cat /tmp/mscoin-proto-toolchain-check.$$
  echo "warning: current protobuf toolchain does not match the checked-in shared pb compatibility line."
fi
rm -f /tmp/mscoin-proto-toolchain-check.$$

echo
echo "API manifests"
check_file "exchange-api/exchange.api"
printf '%s\n' "  ok  exchange-api/exchange.api"
check_file "market-api/market.api"
printf '%s\n' "  ok  market-api/market.api"
check_file "ucenter-api/ucenter.api"
printf '%s\n' "  ok  ucenter-api/ucenter.api"

echo
echo "RPC manifests"
for path in \
  "exchange/order.proto" \
  "market/market.proto" \
  "market/rate.proto" \
  "ucenter/asset.proto" \
  "ucenter/login.proto" \
  "ucenter/member.proto" \
  "ucenter/register.proto" \
  "ucenter/withdraw.proto"
do
  check_file "$path"
  printf '  ok  %s\n' "$path"
done

echo
echo "Preflight complete."
