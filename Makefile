.PHONY: run test test-race test-integration test-e2e test-smoke test-all vet lint fmt sqlc swagger

SQLC := $(shell go env GOPATH)/bin/sqlc
SWAG := $(shell go env GOPATH)/bin/swag

run:
	go run ./cmd/api

# Unit tests only (Memory / no Postgres). integration|e2e|smoke packages are excluded by build tags.
test:
	go test ./...

# Unit tests with race detector (requires CGO_ENABLED=1 / C toolchain).
test-race:
	CGO_ENABLED=1 go test -race ./...

# Requires TEST_DATABASE_URL pointing to a dedicated test database.
test-integration:
	go test -tags=integration ./tests/integration/...

# In-process Fiber + Postgres. Requires TEST_DATABASE_URL.
test-e2e:
	go test -tags=e2e ./tests/e2e/...

# Live HTTP against a running API. Unreachable APIs fail when BASE_URL is set.
test-smoke:
	go test -tags=smoke ./tests/smoke/...

# Unit + integration + e2e (not smoke — needs the API container/process).
test-all: test test-integration test-e2e

vet:
	go vet ./...

lint: vet
	golangci-lint run ./...

fmt:
	gofmt -w .

sqlc:
	$(SQLC) generate

swagger:
	$(SWAG) init -g cmd/api/main.go -o docs --parseDependency --parseInternal
