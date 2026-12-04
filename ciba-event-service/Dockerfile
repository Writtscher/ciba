# syntax=docker/dockerfile:1
FROM golang:1.25 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /ciba-event-service .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /ciba-event-service /ciba-event-service
EXPOSE 8083
ENTRYPOINT ["/ciba-event-service"]
