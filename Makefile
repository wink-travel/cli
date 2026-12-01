MODULE  := github.com/wink-travel/cli
VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/internal/version.version=$(VERSION) \
           -X $(MODULE)/internal/version.commit=$(COMMIT) \
           -X $(MODULE)/internal/version.date=$(DATE)
TOOL    := go tool -modfile=tools/go.mod

.PHONY: build test vet lint vuln ci snapshot generate specs

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/wink ./cmd/wink

test:
	go test -race -cover ./...

vet:
	go vet ./...

lint:
	$(TOOL) golangci-lint run

vuln:
	$(TOOL) govulncheck ./...

## Everything a change must pass. Bamboo runs this same target.
ci: build vet lint test vuln

## Cross-compiled archives and checksums in dist/, without a tag. RC_VERSION overrides the version.
snapshot:
	$(TOOL) goreleaser release --snapshot --clean

## The resource commands, from specs/ into internal/cmd/generated/.
generate:
	go run ./internal/generate/genctl -specs specs -out internal/cmd/generated

## The published API specs, into specs/. Nothing is touched unless something changed.
specs:
	go run ./internal/specs/specsctl fetch -dir specs
