SHELL := /bin/bash

CODEGEN_MODE ?= staging
CODEGEN_OUT_DIR ?= /private/tmp/mscoin-codegen
GOCTL_STYLE ?= gozero
SERVICE ?=
DRY_RUN ?=

.PHONY: codegen-preflight install-proto-toolchain proto-toolchain-check check-generated gen-api gen-rpc gen-shared-pb gen-all gen-dry-run gen-clean

codegen-preflight:
	./scripts/codegen-preflight.sh

install-proto-toolchain:
	./scripts/install-proto-toolchain.sh

proto-toolchain-check:
	./scripts/check-proto-toolchain.sh

check-generated:
	./scripts/check-generated.sh

gen-api:
	CODEGEN_MODE=$(CODEGEN_MODE) CODEGEN_OUT_DIR=$(CODEGEN_OUT_DIR) GOCTL_STYLE=$(GOCTL_STYLE) SERVICE=$(SERVICE) DRY_RUN=$(DRY_RUN) ./scripts/gen-api.sh

gen-rpc:
	CODEGEN_MODE=$(CODEGEN_MODE) CODEGEN_OUT_DIR=$(CODEGEN_OUT_DIR) GOCTL_STYLE=$(GOCTL_STYLE) SERVICE=$(SERVICE) DRY_RUN=$(DRY_RUN) ./scripts/gen-rpc.sh

gen-shared-pb:
	SERVICE=$(SERVICE) DRY_RUN=$(DRY_RUN) ./scripts/gen-shared-pb.sh

gen-all: gen-api gen-rpc

gen-dry-run:
	DRY_RUN=1 $(MAKE) gen-api
	DRY_RUN=1 $(MAKE) gen-rpc

gen-clean:
	rm -rf /private/tmp/mscoin-codegen
