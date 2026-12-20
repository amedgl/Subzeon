GO ?= go

.PHONY: build test vet demo
build:
	$(GO) build -trimpath -o bin/subzeon ./cmd/subzeon

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

demo: build
	./bin/subzeon demo
