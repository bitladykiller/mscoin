#!/usr/bin/env bash

set -euo pipefail

# RPC regeneration is also staged outside the repository by default. This keeps
# generated module trees away from `go.work` until the migration is ready to
# promote a service in place.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_BASE="${CODEGEN_OUT_DIR:-/private/tmp/mscoin-codegen}"
MODE="${CODEGEN_MODE:-staging}"
STYLE="${GOCTL_STYLE:-gozero}"
SERVICE_FILTER="${SERVICE:-}"
DRY_RUN="${DRY_RUN:-}"
COMPAT_BIN_DIR="${PROTOBUF_COMPAT_BIN_DIR:-/private/tmp/mscoin-proto-tools}"

log() {
  printf '[gen-rpc] %s\n' "$*"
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
  local proto_name target_dir pb_dir

  if [[ -n "$SERVICE_FILTER" && "$SERVICE_FILTER" != "$service_dir" ]]; then
    return 0
  fi

  proto_name="$(basename "$proto_path" .proto)"

  if [[ "$MODE" == "inplace" ]]; then
    target_dir="$service_dir"
    pb_dir="$service_dir/internal/pb/$proto_name"
  else
    target_dir="$OUT_BASE/rpc/$service_dir/$proto_name"
    pb_dir="$target_dir/pb"
  fi

  log "generate $proto_path -> $target_dir"
  (
    cd "$ROOT_DIR"
    run_cmd mkdir -p "$target_dir" "$pb_dir"
    if [[ -x "$COMPAT_BIN_DIR/protoc-gen-go" && -x "$COMPAT_BIN_DIR/protoc-gen-go-grpc" ]]; then
      run_cmd env "PATH=$COMPAT_BIN_DIR:$PATH" goctl rpc protoc "$proto_path" \
        --go_out="$pb_dir" \
        --go-grpc_out="$pb_dir" \
        --zrpc_out="$target_dir" \
        --style "$STYLE"
      return
    fi

    run_cmd goctl rpc protoc "$proto_path" \
      --go_out="$pb_dir" \
      --go-grpc_out="$pb_dir" \
      --zrpc_out="$target_dir" \
      --style "$STYLE"
  )
}

main() {
  command -v goctl >/dev/null 2>&1 || {
    echo "goctl is required" >&2
    exit 1
  }

  if [[ "$MODE" == "inplace" ]]; then
    "$ROOT_DIR/scripts/check-proto-toolchain.sh"
  fi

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
