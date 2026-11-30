FROM golang:1.25 AS builder
WORKDIR /app
COPY go.mod ./
COPY . .
RUN go build -o modelchecker ./cmd/server

FROM eclipse-temurin:21-jre
WORKDIR /app
COPY --from=builder /app/modelchecker .
COPY tools/tla2tools.jar /app/tools/tla2tools.jar
EXPOSE 8080
CMD ["./modelchecker"]