# syntax=docker/dockerfile:1
# Expects the Linux binary in build/: run make build first.
FROM gcr.io/distroless/static-debian12:nonroot
COPY build/ciba-event-service /ciba-event-service
EXPOSE 8083
ENTRYPOINT ["/ciba-event-service"]
