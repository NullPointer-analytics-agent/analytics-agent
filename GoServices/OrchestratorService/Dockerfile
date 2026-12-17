FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o orchestrator ./cmd/server

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/orchestrator .
EXPOSE 8082
CMD ["./orchestrator"]