.PHONY: build test lint snapshot

build:
	go build -ldflags "-s -w -X main.version=$${VERSION:-dev} -X main.commit=$${COMMIT:-none}" -o bin/sapien ./cmd/sapien

test:
	go test ./...

lint:
	golangci-lint run ./...

snapshot:
	goreleaser release --snapshot --clean
