# Multi-service image for the Go backend. One image carries all three
# binaries; compose services select theirs via `command`.
# syntax=docker/dockerfile:1
FROM golang:1.26 AS build
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/indexer ./cmd/indexer \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

FROM alpine:3
RUN adduser -D -u 10001 app
COPY --from=build /out/ /usr/local/bin/
USER app
