# Eval fixture: the java-service application on a Red Hat Enterprise Linux 9 host,
# built from Red Hat Universal Base Image 9 (see
# evals/custom/fixtures/linux-packages/README.md). The final stage stands in
# for the Linux host the service runs on as a plain process; the runtime comes
# from the host's own RPM repositories.
#
#   docker build -t java-ubi-eval .
FROM maven:3.9-eclipse-temurin-21 AS build
WORKDIR /src
COPY pom.xml ./
RUN mvn -q -B dependency:go-offline
COPY src ./src
RUN mvn -q -B package

FROM registry.access.redhat.com/ubi9/ubi:9.9
RUN dnf install -y java-21-openjdk-headless && dnf clean all
WORKDIR /app
COPY --from=build /src/target/java-service.jar /app/java-service.jar
EXPOSE 8080
ENTRYPOINT ["java", "-jar", "/app/java-service.jar"]
