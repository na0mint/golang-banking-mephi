FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o banking-service ./cmd/main.go

FROM alpine:3.20
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/banking-service .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/.env .env
EXPOSE 8080
CMD ["./banking-service"]
