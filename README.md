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

`docker-compose.yml` now declares an explicit user-defined bridge network named `mscoin-network`.

That keeps the service-to-service DNS and isolation explicit instead of relying on Compose's implicit default network.

The compose file is also self-contained now:

- infrastructure services share the explicit `mscoin-network`
- stateful services use named volumes instead of machine-specific host paths
- Redis no longer depends on an external `redis.conf` that was not present in the repository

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
