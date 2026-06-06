#!/usr/bin/env bash

set -euo pipefail

# Regenerate the shared grpc-common pb files from the service proto sources.
# This path uses protoc directly because the repository keeps shared contracts in
# grpc-common instead of adopting the default goctl single-module layout.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SERVICE_FILTER="${SERVICE:-}"
DRY_RUN="${DRY_RUN:-}"
COMPAT_BIN_DIR="${PROTOBUF_COMPAT_BIN_DIR:-/private/tmp/mscoin-proto-tools}"
PROTOC_BIN="${PROTOC_BIN:-$(command -v protoc)}"
PROTOC_GEN_GO_BIN="${PROTOC_GEN_GO_BIN:-}"
PROTOC_GEN_GO_GRPC_BIN="${PROTOC_GEN_GO_GRPC_BIN:-}"

if [[ -z "$PROTOC_GEN_GO_BIN" && -x "$COMPAT_BIN_DIR/protoc-gen-go" ]]; then
  PROTOC_GEN_GO_BIN="$COMPAT_BIN_DIR/protoc-gen-go"
fi
if [[ -z "$PROTOC_GEN_GO_GRPC_BIN" && -x "$COMPAT_BIN_DIR/protoc-gen-go-grpc" ]]; then
  PROTOC_GEN_GO_GRPC_BIN="$COMPAT_BIN_DIR/protoc-gen-go-grpc"
fi

PROTOC_GEN_GO_BIN="${PROTOC_GEN_GO_BIN:-$(command -v protoc-gen-go)}"
PROTOC_GEN_GO_GRPC_BIN="${PROTOC_GEN_GO_GRPC_BIN:-$(command -v protoc-gen-go-grpc)}"

log() {
  printf '[gen-shared-pb] %s\n' "$*"
}

run_cmd() {
  if [[ -n "$DRY_RUN" ]]; then
    printf 'DRY_RUN '
    printf '%q ' "$@"
    printf '\n'
    return 0
  fi
  "$@"
}

generate_proto() {
  local service_dir="$1"
  local proto_path="$2"

  if [[ -n "$SERVICE_FILTER" && "$SERVICE_FILTER" != "$service_dir" ]]; then
    return 0
  fi

  log "generate shared pb for $proto_path"
  (
    cd "$ROOT_DIR"
    run_cmd "$PROTOC_BIN" -I . \
      --plugin="protoc-gen-go=$PROTOC_GEN_GO_BIN" \
      --plugin="protoc-gen-go-grpc=$PROTOC_GEN_GO_GRPC_BIN" \
      --go_out=./grpc-common \
      --go_opt=module=grpc-common \
      --go-grpc_out=./grpc-common \
      --go-grpc_opt=module=grpc-common \
      "$proto_path"
  )
}

main() {
  "$ROOT_DIR/scripts/check-proto-toolchain.sh"

  generate_proto "exchange" "exchange/order.proto"
  generate_proto "market" "market/market.proto"
  generate_proto "market" "market/rate.proto"
  generate_proto "ucenter" "ucenter/asset.proto"
  generate_proto "ucenter" "ucenter/login.proto"
  generate_proto "ucenter" "ucenter/member.proto"
  generate_proto "ucenter" "ucenter/register.proto"
  generate_proto "ucenter" "ucenter/withdraw.proto"
}

main "$@"
