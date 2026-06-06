#!/usr/bin/env bash

set -euo pipefail

# Install the protobuf generator versions that match the repository's shared pb
# compatibility line. The default target is a temp directory so the toolchain
# does not mutate the user's global Go bin unexpectedly.

INSTALL_DIR="${PROTOBUF_COMPAT_BIN_DIR:-/private/tmp/mscoin-proto-tools}"

mkdir -p "$INSTALL_DIR"

echo "installing compatible protobuf generators into $INSTALL_DIR"
GOBIN="$INSTALL_DIR" go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28.1
GOBIN="$INSTALL_DIR" go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0

"$INSTALL_DIR/protoc-gen-go" --version
"$INSTALL_DIR/protoc-gen-go-grpc" --version
