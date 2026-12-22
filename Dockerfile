FROM golang:1.27.5-alpine3.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -o /app/server \
    ./cmd/server


FROM alpine:3.24

WORKDIR /app

RUN apk add --no-cache ca-certificates && \
    addgroup -S app && \
    adduser -S app -G app

COPY --from=builder /app/server /app/server

USER app

EXPOSE 8080

ENTRYPOINT ["/app/server"]