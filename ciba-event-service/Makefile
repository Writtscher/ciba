# Builds the Linux binary for the image locally; the Dockerfile only copies it.
# GOARCH defaults to the machine's architecture, which matches a local Docker.
GOARCH ?= $(shell go env GOARCH)

.PHONY: build image test

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o build/ciba-event-service .

image: build
	docker build -t ciba-event-service .

test:
	go test ./...
