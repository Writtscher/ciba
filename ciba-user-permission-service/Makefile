# build creates the Linux binary in build/; the image builds its own binary in the Dockerfile.
# GOARCH defaults to the machine's architecture.
GOARCH ?= $(shell go env GOARCH)

.PHONY: generate build image test

# The Go code of ciba-protobuf is generated and not committed; the server imports it.
generate:
	$(MAKE) -C ../ciba-protobuf generate

build: generate
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o build/ciba-user-permission-service .

image:
	docker build --build-context protobuf=../ciba-protobuf -t ciba-user-permission-service .

test: generate
	go test ./...
