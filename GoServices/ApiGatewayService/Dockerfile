FROM golang:1.25 AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o gateway ./cmd/server

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/gateway .
EXPOSE 8083
CMD ["./gateway"]