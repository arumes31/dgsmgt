FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o dgsmgt ./cmd/server/main.go

FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

# su-exec lets the entrypoint drop root after fixing volume ownership and Docker socket access
RUN apk add --no-cache su-exec \
    'busybox>=1.38.0-r13' 'busybox-binsh>=1.38.0-r13' 'ssl_client>=1.38.0-r13' \
    && addgroup -S dgsmgt \
    && adduser -S -D -H -G dgsmgt dgsmgt

WORKDIR /app
COPY --from=builder /app/dgsmgt .
COPY static/ static/
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh

RUN chmod 0755 /usr/local/bin/docker-entrypoint.sh \
    && mkdir -p /app/data \
    && chown dgsmgt:dgsmgt /app/data \
    && chmod 0750 /app/data

EXPOSE 8080

ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["./dgsmgt"]
