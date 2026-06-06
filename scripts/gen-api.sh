#!/usr/bin/env bash

set -euo pipefail

# API regeneration is staged outside the repository by default. This avoids the
# duplicate-module errors triggered when `goctl` writes a fresh `go.mod` inside
# the workspace tree.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_BASE="${CODEGEN_OUT_DIR:-/private/tmp/mscoin-codegen}"
MODE="${CODEGEN_MODE:-staging}"
STYLE="${GOCTL_STYLE:-gozero}"
SERVICE_FILTER="${SERVICE:-}"
DRY_RUN="${DRY_RUN:-}"

log() {
  printf '[gen-api] %s\n' "$*"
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

service_name_from_dir() {
  case "$1" in
    ucenter-api) echo "ucenter" ;;
    exchange-api) echo "exchange" ;;
    market-api) echo "market" ;;
    *) return 1 ;;
  esac
}

resolve_api_file() {
  local service_dir="$1"
  local short_name
  short_name="$(service_name_from_dir "$service_dir")"

  if [[ -f "$ROOT_DIR/$service_dir/api/$short_name.api" ]]; then
    printf '%s\n' "$service_dir/api/$short_name.api"
    return 0
  fi

  if [[ -f "$ROOT_DIR/$service_dir/$short_name.api" ]]; then
    printf '%s\n' "$service_dir/$short_name.api"
    return 0
  fi

  if [[ -f "$ROOT_DIR/$service_dir/${service_dir//-}.api" ]]; then
    printf '%s\n' "$service_dir/${service_dir//-}.api"
    return 0
  fi

  if [[ -f "$ROOT_DIR/$service_dir/ucenterapi.api" ]]; then
    printf '%s\n' "$service_dir/ucenterapi.api"
    return 0
  fi

  return 1
}

generate_service() {
  local service_dir="$1"
  local api_file target_dir

  if [[ -n "$SERVICE_FILTER" && "$SERVICE_FILTER" != "$service_dir" ]]; then
    return 0
  fi

  if ! api_file="$(resolve_api_file "$service_dir")"; then
    log "skip $service_dir: no .api manifest yet"
    return 0
  fi

  if [[ "$MODE" == "inplace" ]]; then
    target_dir="$service_dir"
  else
    target_dir="$OUT_BASE/api/$service_dir"
  fi

  log "generate $service_dir from $api_file -> $target_dir"
  (
    cd "$ROOT_DIR"
    run_cmd mkdir -p "$target_dir"
    run_cmd goctl api go --api "$api_file" --dir "$target_dir" --style "$STYLE"
  )
}

main() {
  command -v goctl >/dev/null 2>&1 || {
    echo "goctl is required" >&2
    exit 1
  }

  generate_service "ucenter-api"
  generate_service "exchange-api"
  generate_service "market-api"
}

main "$@"
