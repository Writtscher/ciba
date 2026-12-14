# syntax=docker/dockerfile:1
FROM golang:1.27 AS build
# go.mod replaces ciba-protobuf/gen/go with ../ciba-protobuf/gen/go; the build context
# "protobuf" (docker-compose.yaml) is ciba-protobuf.
COPY --from=protobuf . /src/ciba-protobuf
WORKDIR /src/ciba-protobuf
RUN go tool buf generate
WORKDIR /src/ciba-user-permission-service
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ciba-user-permission-service .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ciba-user-permission-service /ciba-user-permission-service
EXPOSE 8082 9082
ENTRYPOINT ["/ciba-user-permission-service"]
