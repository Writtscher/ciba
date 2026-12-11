# syntax=docker/dockerfile:1
FROM eclipse-temurin:25-jdk AS build
# settings.gradle.kts includes ../ciba-protobuf; the build context "protobuf"
# (docker-compose.yaml) is ciba-protobuf.
COPY --from=protobuf . /src/ciba-protobuf
WORKDIR /src/ciba-dashboard
COPY . .
# bootJar builds the executable JAR (including the frontend) without running the tests.
RUN ./gradlew bootJar --no-daemon

FROM eclipse-temurin:25-jre
COPY --from=build /src/ciba-dashboard/build/libs/ciba-dashboard.jar /app/ciba-dashboard.jar
EXPOSE 8081
ENTRYPOINT ["java", "-jar", "/app/ciba-dashboard.jar"]
