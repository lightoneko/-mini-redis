-include .env
export

.PHONY: check vet test build

check: vet test

vet:
	go vet ./...

test:
	go test -race -v ./...

build:
	go build ./...
