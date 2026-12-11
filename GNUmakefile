SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c

GO ?= go
GOFMT_FILES := $(shell find . -path ./vendor -prune -o -name '*.go' -print)
TESTARGS ?=

GOLANGCI_LINT_VERSION := v2.15.0
ERRCHECK_VERSION := v1.30.0

export GOFLAGS ?= -mod=vendor

default: build

build:
	$(GO) build -trimpath -tags timetzdata ./...

check: fmtcheck vet lint errcheck unit race vendor docs mux build

fmt:
	gofmt -w $(GOFMT_FILES)

fmtcheck:
	@scripts/gofmtcheck.sh

vet:
	$(GO) vet ./...

lint:
	GOFLAGS= $(GO) run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run --timeout=5m

errcheck:
	@ERRCHECK_VERSION=$(ERRCHECK_VERSION) scripts/errcheck.sh

unit: fmtcheck
	$(GO) test -count=1 -timeout=10m -parallel=4 ./... $(TESTARGS)

test: unit

race: fmtcheck
	$(GO) test -race -count=1 -timeout=15m -parallel=4 ./... $(TESTARGS)

testacc: fmtcheck
	@if [[ -z "$${PAGERDUTY_TOKEN:-}" || -z "$${PAGERDUTY_USER_TOKEN:-}" ]]; then \
		echo "PAGERDUTY_TOKEN and PAGERDUTY_USER_TOKEN must be set for acceptance tests."; \
		exit 1; \
	fi
	TF_ACC=1 $(GO) test -count=1 ./... -v $(TESTARGS) -timeout=120m

vendor:
	@$(GO) mod verify
	@$(GO) list -mod=vendor ./... > /dev/null
	@echo "Module and vendor metadata are consistent."

docs:
	$(GO) run ./scripts/docscheck

mux:
	$(GO) test -count=1 . -run '^TestMuxServer$$'

test-compile:
	@if [[ -z "$(TEST)" ]]; then \
		echo "Set TEST to a package. For example: make test-compile TEST=./pagerduty"; \
		exit 1; \
	fi
	$(GO) test -c $(TEST) $(TESTARGS)

update-go-pagerduty:
	$(GO) get github.com/heimweh/go-pagerduty/pagerduty
	$(GO) mod tidy
	$(GO) mod vendor

# Run test sweepers to clean up resources created during acceptance tests.
# Usage: make sweep SWEEP_RESOURCE=pagerduty_service_custom_field
sweep:
	SWEEP=1 $(GO) test ./pagerdutyplugin -v -sweep=$(SWEEP_RESOURCE)

.PHONY: default build check fmt fmtcheck vet lint errcheck unit test race testacc vendor docs mux test-compile update-go-pagerduty sweep
