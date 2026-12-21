# Build context must be the service/ directory (module root).
# U5 fix: gcc before go mod download; debian:bookworm-slim (not Alpine — musl breaks CGo sqlite3).
FROM golang:1.22-bookworm AS builder

WORKDIR /build
RUN apt-get update && apt-get install -y gcc libc6-dev && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /explorer ./services/explorer

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=builder /explorer /explorer
EXPOSE 8080
ENTRYPOINT ["/explorer"]
