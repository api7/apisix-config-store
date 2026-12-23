.PHONY: build test check

build:
	go build -trimpath -o bin/apisix-config-store ./cmd/apisix-config-store

test:
	go test ./...

check:
	@unformatted=$$("$$(go env GOROOT)/bin/gofmt" -l .) || exit 1; \
	if [ -n "$$unformatted" ]; then echo "Run gofmt on:"; echo "$$unformatted"; exit 1; fi
	go mod tidy -diff
	go vet ./...
	go test -race ./...
	$(MAKE) build
