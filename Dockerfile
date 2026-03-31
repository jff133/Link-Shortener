FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o shortener ./cmd/shortener

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/shortener .
EXPOSE 8080
CMD ["./shortener", "-storage", "memory"]
