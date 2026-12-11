# buf is a tool of go.mod, protoc-gen-go and protoc-gen-go-grpc are tools of gen/go/go.mod.
.PHONY: generate lint breaking build

# gen/go/ciba/ is generated and not committed; consumers need it before their build.
generate:
	rm -rf gen/go/ciba
	go tool buf generate

lint:
	go tool buf lint
	go tool buf format --diff --exit-code

# compares the schema with main
breaking:
	go tool buf breaking --against '../.git#branch=main,subdir=ciba-protobuf'

build: lint generate
	cd gen/go && go build ./... && go vet ./...
	./gradlew build
