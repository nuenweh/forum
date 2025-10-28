FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 go build -o server ./cmd/server

FROM alpine:latest

LABEL org.opencontainers.image.title="forum"
LABEL org.opencontainers.image.version="1.0"
LABEL org.opencontainers.image.description="A simple Forum written in Go"
LABEL org.opencontainers.image.authors="Akimzhan Yedige"

WORKDIR /app

COPY --from=builder /app/server ./server
COPY --from=builder /app/html ./html
COPY --from=builder /app/static ./static
COPY --from=builder /app/seed.sql .

EXPOSE 8080

CMD ["./server"]

# Use if you are having problems with cache
# docker system prune