FROM golang:1.25-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/zerebro-api ./cmd/api

FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata wget
COPY --from=builder /out/zerebro-api /app/zerebro-api

EXPOSE 8080
ENTRYPOINT ["/app/zerebro-api"]
