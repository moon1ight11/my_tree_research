# syntax=docker/dockerfile:1.7

ARG GO_VERSION=1.25

FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/server ./cmd

FROM alpine:3.25 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app -g 10001 \
    && adduser -S app -G app -u 10001 \
    && mkdir -p /app/uploads /app/logs \
    && chown -R app:app /app

WORKDIR /app

COPY --from=build --chown=app:app /out/server /app/server
COPY --from=build --chown=app:app /src/config.yaml /app/config.yaml

USER app

EXPOSE 8080

ENV CONFIG_PATH=/app/config.yaml \
    SERVER_PORT=8080 \
    UPLOADS_BASE_DIR=/app/uploads \
    LOGGER_OUTPUT=stdout

CMD ["/app/server"]
