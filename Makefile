.PHONY: build test vet fmt install

build:
	go build -o bin/guarda ./cmd/guarda

install:
	go install ./cmd/guarda

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
