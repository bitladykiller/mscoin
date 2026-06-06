# Code Generation Guide

## Purpose

This repository is being migrated back to a standard `go-zero` generation flow.
At the moment, several files marked as generated have been hand-edited, and the
HTTP and RPC source manifests are not fully aligned with the checked-in output.

The goal of this guide is to make regeneration explicit, repeatable, and safe
while the migration is still in progress.

## Current Safety Rule

Generated output goes to `/private/tmp/mscoin-codegen/` by default.

Do not run `goctl` directly against service directories during the migration.
Both `goctl api go` and `goctl rpc protoc` scaffold entire service trees. If
they are pointed at `ucenter-api/`, `exchange/`, or other live modules now,
they can overwrite `main.go`, `svc`, `config`, and `go.mod` files that already
contain manual changes.

Use the staged generation entrypoints first:

```bash
make codegen-preflight
make gen-dry-run
make gen-api
make gen-rpc
```

## Tool Versions

The local reference toolchain on this workspace is:

- `goctl 1.10.1`
- `protoc 33.1`
- `protoc-gen-go v1.36.11`
- `protoc-gen-go-grpc 1.6.2`

These versions were used to validate the staged generation commands added in
this repository.

The checked-in shared `grpc-common/.../types/...` files are still on an older
compatibility line:

- `protoc 3.20.1`
- `protoc-gen-go v1.28.1`
- `protoc-gen-go-grpc 1.2.0`

That older line is the one currently compatible with the repository's existing
Go and gRPC constraints for live shared pb refreshes.

## Source Manifests

### API

- `exchange-api/exchange.api`
- `market-api/market.api`
- `ucenter-api/ucenter.api`

To stay closer to the default goctl single-service skeleton, the `.api` source
file lives at each service root.

### RPC

- `exchange/order.proto`
- `market/market.proto`
- `market/rate.proto`
- `ucenter/asset.proto`
- `ucenter/login.proto`
- `ucenter/member.proto`
- `ucenter/register.proto`
- `ucenter/withdraw.proto`

The source manifests now declare the shared contract import paths directly:

- `grpc-common/exchange/types/order`
- `grpc-common/market/types/market`
- `grpc-common/market/types/rate`
- `grpc-common/ucenter/types/asset`
- `grpc-common/ucenter/types/login`
- `grpc-common/ucenter/types/member`
- `grpc-common/ucenter/types/register`
- `grpc-common/ucenter/types/withdraw`

## Scripts

### `scripts/codegen-preflight.sh`

Read-only validation of:

- required tools in `PATH`
- tool versions
- whether the installed protobuf plugins match the repository's shared pb
  compatibility line
- expected `.api` and `.proto` source manifests

### `scripts/check-proto-toolchain.sh`

Strict compatibility gate for live shared pb regeneration.

Use it before any attempt to overwrite checked-in protobuf outputs:

```bash
make proto-toolchain-check
```

If compatible plugin binaries exist under `/private/tmp/mscoin-proto-tools/`,
the check prefers them automatically. You can also point to explicit binaries
with:

- `PROTOC_BIN`
- `PROTOC_GEN_GO_BIN`
- `PROTOC_GEN_GO_GRPC_BIN`

To install the compatible plugin pair into the default temp directory:

```bash
make install-proto-toolchain
```

### `scripts/gen-shared-pb.sh`

Regenerates the checked-in shared protobuf contracts under `grpc-common/` using
`protoc` directly instead of the default `goctl rpc protoc` layout:

```bash
make gen-shared-pb
SERVICE=exchange make gen-shared-pb
```

This script is protected by the compatibility check above and prefers the
compatible plugin binaries under `/private/tmp/mscoin-proto-tools/` when they
exist.

### `scripts/install-proto-toolchain.sh`

Installs the repository-compatible protobuf generators:

- `protoc-gen-go v1.28.1`
- `protoc-gen-go-grpc 1.2.0`

By default they are installed to `/private/tmp/mscoin-proto-tools/`.

### `scripts/gen-api.sh`

Stages API generation with:

```bash
goctl api go --api <manifest> --dir <target> --style gozero
```

Defaults:

- `CODEGEN_MODE=staging`
- output under `/private/tmp/mscoin-codegen/api/<service>/`

Optional filters:

```bash
SERVICE=ucenter-api make gen-api
DRY_RUN=1 make gen-api
```

### `scripts/gen-rpc.sh`

Stages RPC generation with:

```bash
goctl rpc protoc <proto> \
  --go_out=<pb-dir> \
  --go-grpc_out=<pb-dir> \
  --zrpc_out=<target> \
  --style gozero
```

Defaults:

- `CODEGEN_MODE=staging`
- output under `/private/tmp/mscoin-codegen/rpc/<service>/<proto-name>/`

The staged RPC output is intentionally not copied back into live service
directories yet. We will do that only after each service's `proto` manifests and
target package layout are normalized.

### Shared PB Compatibility

`exchange/order.proto` now declares the real shared import path:

- `option go_package = "grpc-common/exchange/types/order";`

However, regenerating the checked-in `grpc-common/.../types/...` files with the
default toolchain on this machine currently produces code that targets newer Go
and gRPC APIs than this repository uses in some modules.

Practical rule for now:

- update `proto` source of truth first
- stage `goctl` RPC output for comparison
- do not overwrite live shared `pb.go` files until the plugin/toolchain version
  is pinned to one that matches the repository's `go 1.19` and `grpc v1.53`
  constraints

`scripts/gen-rpc.sh` enforces this automatically when `CODEGEN_MODE=inplace` is
requested.

### `scripts/check-generated.sh`

Runs the full read-only check flow:

```bash
./scripts/check-generated.sh
```

It executes preflight and then prints both API and RPC generation plans in
`DRY_RUN` mode.

## Migration Policy

Until the repository is fully normalized:

- hand-written business code stays in `logic`, `svc`, `domain`, `dao`
- generated code is reviewed from `/private/tmp/mscoin-codegen/` first
- only selected generated files are promoted into live modules
- source manifests are updated before generated output is trusted

## Next Steps

1. Review the generated `ucenter-api` staging output against the live handlers
   before promoting more generated files in place.
2. Replace the legacy root-level manifest in `ucenter-api`.
3. Normalize the remaining `proto` `go_package` values so shared pb output can move cleanly
   into `grpc-common`.
4. Pin a compatible protobuf plugin toolchain before promoting shared `pb.go`
   refreshes in place.
5. Promote generated handlers, servers, and clients service by service.
