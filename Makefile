MODULE  := github.com/wink-travel/cli
VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/internal/version.version=$(VERSION) \
           -X $(MODULE)/internal/version.commit=$(COMMIT) \
           -X $(MODULE)/internal/version.date=$(DATE)
TOOL    := go tool -modfile=tools/go.mod

.PHONY: build test cover fuzz vet lint vuln ci e2e e2e-agent snapshot generate docs specs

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

## Tests with -race, then the coverage gate: total coverage, generated code left out, of at least COVER_MIN percent.
COVER_MIN ?= 80
cover:
	go test -race -coverprofile=coverage.out ./...
	scripts/coverage-gate.sh coverage.out $(COVER_MIN)

## Each fuzz target for FUZZTIME (a few seconds by default). A failing input is kept in testdata/fuzz.
FUZZTIME ?= 10s
fuzz:
	go test ./internal/apiargs -run '^$$' -fuzz '^FuzzParseFields$$' -fuzztime $(FUZZTIME)
	go test ./internal/apiargs -run '^$$' -fuzz '^FuzzTypedValue$$' -fuzztime $(FUZZTIME)

## The staging smoke suite. Needs WINK_CLIENT_ID and WINK_CLIENT_SECRET of a staging machine client.
e2e: build
	WINK_BIN=bin/wink scripts/e2e-smoke.sh

## The nightly agent e2e: Claude Code on a subscription login does real jobs with the CLI against staging.
## Needs WINK_CLIENT_ID and WINK_CLIENT_SECRET of a staging machine client and a logged-in claude. Never an API key.
e2e-agent: build
	WINK_BIN=$(CURDIR)/bin/wink scripts/e2e-agent.sh

## Everything a change must pass. Bamboo runs this same target.
ci: build vet lint cover vuln

## Cross-compiled archives and checksums in dist/, without a tag.
snapshot:
	$(TOOL) goreleaser release --snapshot --clean --skip=sign

## The resource commands into internal/cmd/generated/, and the table of MCP tools into docs/mcp-migration.md and
## skills/wink-cli/references/mcp-migration.md, from specs/.
generate:
	go run ./internal/generate/genctl -specs specs -out internal/cmd/generated

## The command reference, into docs/commands/.
docs:
	go run ./internal/docgen/docsctl -out docs/commands

## The published API specs, into specs/. Nothing is touched unless something changed. SPECS_SUMMARY=file writes
## what changed to that file.
specs:
	go run ./internal/specs/specsctl fetch -dir specs $(if $(SPECS_SUMMARY),-summary $(SPECS_SUMMARY))
