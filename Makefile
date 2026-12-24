GO ?= go

.PHONY: build test vet fmt-check examples preview

build:
	$(GO) build -o portberth ./cmd/portberth

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

examples: build
	./portberth compare -config examples/scenarios/busy-terminal.json
	./portberth validate -config examples/scenarios/busy-terminal.json

preview:
	python3 tools/make_preview.py
