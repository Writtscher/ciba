# syntax=docker/dockerfile:1
FROM eclipse-temurin:25-jdk AS build
WORKDIR /src
COPY . .
# bootJar builds the executable JAR (including the frontend) without running the tests.
RUN ./gradlew bootJar --no-daemon

FROM eclipse-temurin:25-jre
COPY --from=build /src/build/libs/ciba-dashboard.jar /app/ciba-dashboard.jar
EXPOSE 8081
ENTRYPOINT ["java", "-jar", "/app/ciba-dashboard.jar"]
