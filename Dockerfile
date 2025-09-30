# ---------- build stage ----------
FROM golang:1.25.1-bookworm AS builder
WORKDIR /app

# Tools and headers for CGO + librdkafka
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential pkg-config librdkafka-dev \
  && rm -rf /var/lib/apt/lists/*

# Cache deps first
COPY go.mod go.sum ./
RUN go mod download

# Build
COPY . .
ENV CGO_ENABLED=1
# Use dynamic linking so we rely on system librdkafka at runtime
RUN go build -tags dynamic -o /app/server .

# ---------- runtime stage ----------
FROM debian:bookworm-slim
WORKDIR /app

# Runtime libs
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates librdkafka1 \
  && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/server .

EXPOSE 3000
CMD ["./server"]
