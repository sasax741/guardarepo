.PHONY: build test vet fmt

build:
	go build -o bin/guarda ./cmd/guarda

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
