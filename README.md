# mscoin

`mscoin` is a Go workspace that contains the exchange, market, user center, and job services for the project.

## Docker Images

The repository now uses official multi-stage Docker builds:

- Builder image: `golang:1.20`
- Runtime image: `gcr.io/distroless/static-debian12:nonroot`

Each service Dockerfile:

- builds from the workspace root so `go.work` is respected
- caches module download layers from `go.mod` and `go.sum` files
- produces a stripped Linux binary
- copies `conf-prod.yaml` into the runtime image as `/app/conf.yaml`
- starts the service with `-f /app/conf.yaml`

## Docker Compose Network

`docker-compose.yml` declares an explicit user-defined bridge network named
`mscoin-network`.

The current Compose rule is internal-network-only:

- services communicate through Docker DNS on `mscoin-network`
- no service publishes host ports with `ports:`
- all infrastructure and business microservices are declared in `docker-compose.yml`
- stateful services use named volumes instead of machine-specific host paths
- Kafka is configured with an internal-only listener `kafka:29092`
- supporting external dependencies are also reachable by service DNS names such as
  `bitcoin:18332` and `proxy:10809`

This layout is closer to Kubernetes service-to-service networking because it
does not rely on host port publishing for inter-service access.

Business services currently included in Compose:

- `ucenter`
- `market`
- `exchange`
- `ucenter-api`
- `market-api`
- `exchange-api`
- `jobcenter`

Supporting services currently included in Compose:

- `mysql`
- `redis`
- `etcd`
- `mongo`
- `zookeeper`
- `kafka`
- `kafdrop`
- `bitcoin`
- `proxy`

## Build Examples

Build the user service image:

```bash
docker build --pull -f Dockerfile_user -t mscoin/user:local .
```

Build the market API image:

```bash
docker build --pull -f Dockerfile_market-api -t mscoin/market-api:local .
```

The available service Dockerfiles are:

- `Dockerfile_user`
- `Dockerfile_user-api`
- `Dockerfile_market`
- `Dockerfile_market-api`
- `Dockerfile_exchange`
- `Dockerfile_exchange-api`
- `Dockerfile_jobcenter`

## Code Generation

This repository is being aligned back to a standard `go-zero` generation flow.

During the migration, generated output is written to the staging directory
`/private/tmp/mscoin-codegen` by default instead of overwriting service
directories in place.

Use the documented entrypoints:

```bash
make codegen-preflight
make gen-dry-run
```

Detailed conventions, tool versions, and generation commands live in
`docs/codegen.md`.
