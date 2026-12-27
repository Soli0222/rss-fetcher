# Builder Stage
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o rss-fetcher ./cmd/server

# Runner Stage
FROM alpine:3.25.1

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/rss-fetcher .

USER 65532:65532

EXPOSE 9090

ENTRYPOINT ["./rss-fetcher"]
