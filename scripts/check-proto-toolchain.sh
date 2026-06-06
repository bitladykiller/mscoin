#!/usr/bin/env bash

set -euo pipefail

# Shared pb refreshes must stay compatible with the versions used by the
# checked-in grpc-common artifacts. The repository currently targets Go 1.19 and
# gRPC APIs that match the older protobuf plugin line.

EXPECTED_PROTOC_GEN_GO="protoc-gen-go v1.28.1"
EXPECTED_PROTOC_GEN_GO_GRPC="protoc-gen-go-grpc 1.2.0"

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

PROTOC_VERSION="$("$PROTOC_BIN" --version)"
PROTOC_GEN_GO_VERSION="$("$PROTOC_GEN_GO_BIN" --version)"
PROTOC_GEN_GO_GRPC_VERSION="$("$PROTOC_GEN_GO_GRPC_BIN" --version)"

printf '%-24s %s\n' "protoc bin" "$PROTOC_BIN"
printf '%-24s %s\n' "actual protoc" "$PROTOC_VERSION"
printf '%-24s %s\n' "protoc-gen-go bin" "$PROTOC_GEN_GO_BIN"
printf '%-24s %s\n' "expected protoc-gen-go" "$EXPECTED_PROTOC_GEN_GO"
printf '%-24s %s\n' "actual protoc-gen-go" "$PROTOC_GEN_GO_VERSION"
printf '%-24s %s\n' "protoc-gen-go-grpc bin" "$PROTOC_GEN_GO_GRPC_BIN"
printf '%-24s %s\n' "expected protoc-gen-go-grpc" "$EXPECTED_PROTOC_GEN_GO_GRPC"
printf '%-24s %s\n' "actual protoc-gen-go-grpc" "$PROTOC_GEN_GO_GRPC_VERSION"

if [[ "$PROTOC_GEN_GO_VERSION" != "$EXPECTED_PROTOC_GEN_GO" ]] || \
   [[ "$PROTOC_GEN_GO_GRPC_VERSION" != "$EXPECTED_PROTOC_GEN_GO_GRPC" ]]; then
  echo
  echo "protobuf toolchain mismatch: safe shared pb regeneration is blocked." >&2
  echo "Staged generation is still allowed, but do not overwrite checked-in pb.go files." >&2
  exit 1
fi

echo
if [[ "$PROTOC_VERSION" != "libprotoc 3.20.1" ]]; then
  echo "warning: protoc version differs from the historical checked-in line (3.20.1), but the plugin compatibility line matches."
else
  echo "protobuf toolchain matches the repository's shared pb compatibility line."
fi
