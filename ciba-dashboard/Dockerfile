# syntax=docker/dockerfile:1
FROM node:24-slim AS frontend
WORKDIR /src
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY frontend/ .
RUN pnpm build

FROM eclipse-temurin:25-jdk AS build
WORKDIR /src
COPY . .
COPY --from=frontend /src/build frontend/build
# bootJar builds the executable JAR without running the tests; the frontend comes from the stage above.
RUN ./gradlew bootJar --no-daemon -PskipFrontendBuild

FROM eclipse-temurin:25-jre
COPY --from=build /src/build/libs/ciba-dashboard.jar /app/ciba-dashboard.jar
EXPOSE 8081
ENTRYPOINT ["java", "-jar", "/app/ciba-dashboard.jar"]
