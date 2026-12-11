# build creates the Linux binary in build/; the image builds its own binary in the Dockerfile.
# GOARCH defaults to the machine's architecture.
GOARCH ?= $(shell go env GOARCH)

.PHONY: generate build image test

# docs/ (swag) and the Go code of ciba-protobuf are generated and not committed; the server
# imports both.
generate:
	$(MAKE) -C ../ciba-protobuf generate
	go generate ./...

build: generate
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o build/ciba-user-permission-service .

image:
	docker build --build-context protobuf=../ciba-protobuf -t ciba-user-permission-service .

test: generate
	go test ./...
