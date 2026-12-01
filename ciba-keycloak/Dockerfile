# syntax=docker/dockerfile:1
ARG KEYCLOAK_VERSION=26.8.2

FROM eclipse-temurin:21-jdk AS gradle
WORKDIR /workspace
COPY . .
RUN ./gradlew --no-daemon build \
 && mkdir /providers \
 && cp */build/libs/*.jar /providers/

FROM quay.io/keycloak/keycloak:${KEYCLOAK_VERSION} AS builder
ENV KC_DB=postgres
COPY --from=gradle /providers/ /opt/keycloak/providers/
RUN /opt/keycloak/bin/kc.sh build

FROM quay.io/keycloak/keycloak:${KEYCLOAK_VERSION}
COPY --from=builder /opt/keycloak/ /opt/keycloak/
ENTRYPOINT ["/opt/keycloak/bin/kc.sh"]
