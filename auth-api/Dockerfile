FROM maven:3.9-eclipse-temurin-17 AS builder

WORKDIR /build
COPY pom.xml .
RUN mvn dependency:go-offline -B

COPY src ./src
RUN mvn package -DskipTests -B

FROM eclipse-temurin:17-jre

WORKDIR /app
ENV PORT=8001 \
    DB_PATH=/data/auth.db

RUN mkdir -p /data

COPY init.sql ./
COPY --from=builder /build/target/auth-api.jar ./auth-api.jar
COPY --from=builder /build/target/lib ./lib

EXPOSE 8001

CMD ["java", "-cp", "/app/auth-api.jar:/app/lib/*", "com.microservices.auth.AuthServer"]
