FROM golang:1.24-bookworm AS builder

WORKDIR /build
RUN apt-get update && apt-get install -y gcc libc6-dev && rm -rf /var/lib/apt/lists/*

COPY service/go.mod service/go.sum ./
RUN go mod download

COPY service/ .
RUN CGO_ENABLED=1 GOOS=linux go build -o /explorer ./services/explorer

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=builder /explorer /explorer
EXPOSE 8080
ENTRYPOINT ["/explorer"]
