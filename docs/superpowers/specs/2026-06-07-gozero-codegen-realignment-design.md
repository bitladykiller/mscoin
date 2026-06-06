# Go-Zero Codegen Realignment Design

## Objective

Bring this repository back to a standard `go-zero` source-of-truth model:

- `.api` files define HTTP services
- `.proto` files define RPC services
- generated files stop carrying hand-maintained business logic
- regeneration becomes repeatable and documented

## Current Problems

1. Several files marked `DO NOT EDIT` have been edited manually.
2. `ucenter-api` still keeps a demo-style `.api` file that does not match the
   actual HTTP surface.
3. There is no checked-in generation script, `Makefile`, or codegen guide.
4. Direct `goctl` execution would overwrite live service skeleton files.

## Target Boundaries

### API

- source of truth: `*.api`
- generated: `internal/handler`, `internal/types`, standard route scaffolding
- hand-written: `logic`, `svc`, middleware implementation, bootstrapping

### RPC

- source of truth: `*.proto`
- generated: pb files, grpc stubs, zrpc server/client scaffolding
- hand-written: `logic`, `svc`, `domain`, `dao`, application wiring

### Shared Contracts

`grpc-common` keeps shared generated contracts and client wrappers only.

## Migration Strategy

1. Add staged generation entrypoints and documentation.
2. Normalize API services one by one:
   - `exchange-api`
   - `market-api`
   - `ucenter-api`
3. Normalize RPC services one by one:
   - `exchange`
   - `market`
   - `ucenter`
4. Remove legacy hand-edited generated files after each service is validated.

## Safety Rules

1. Default generation target is `/private/tmp/mscoin-codegen/`, not a live
   module directory.
2. No direct overwrite of service roots until source manifests and package paths
   are verified.
3. Regenerated output is compared before promotion.
4. README and codegen docs are updated whenever the workflow changes.

## Immediate Deliverables

- `Makefile`
- `scripts/codegen-preflight.sh`
- `scripts/gen-api.sh`
- `scripts/gen-rpc.sh`
- `scripts/check-generated.sh`
- `docs/codegen.md`
