# Stage 1: Build
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/setscript ./cmd/server

# Stage 2: Run
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata git

WORKDIR /app

COPY --from=builder /app/setscript .
COPY --from=builder /app/migrations ./migrations

EXPOSE 3000

ENTRYPOINT ["./setscript"]
