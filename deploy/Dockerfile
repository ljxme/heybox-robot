# Multi-stage build
FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o heybox-robot .

# Runtime
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata
RUN adduser -D -h /app heybox

WORKDIR /app
COPY --from=builder /build/heybox-robot .

USER heybox

VOLUME ["/app/data", "/app/log"]

EXPOSE 8080

ENTRYPOINT ["./heybox-robot"]
CMD ["-mode", "start"]
