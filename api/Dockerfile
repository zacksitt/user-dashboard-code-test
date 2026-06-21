FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server/main.go && \
    CGO_ENABLED=0 GOOS=linux go build -o /seed ./cmd/seed/main.go && \
    CGO_ENABLED=0 GOOS=linux go build -o /seed-bulk ./cmd/seed-bulk/main.go

FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=builder /server /app/server
COPY --from=builder /seed /app/seed
COPY --from=builder /seed-bulk /app/seed-bulk
COPY .env.example /app/.env.example

EXPOSE 8080

CMD ["/app/server"]
