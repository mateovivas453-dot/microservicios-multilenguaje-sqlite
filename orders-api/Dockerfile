FROM golang:1.22-bookworm AS builder

WORKDIR /build
COPY go.mod main.go ./
RUN go mod tidy && CGO_ENABLED=1 GOOS=linux go build -o orders-api main.go

FROM debian:bookworm-slim

WORKDIR /app
ENV PORT=8002 \
    DB_PATH=/data/orders.db

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /data

COPY init.sql ./
COPY --from=builder /build/orders-api ./orders-api

EXPOSE 8002

CMD ["/app/orders-api"]
