# syntax=docker/dockerfile:1.7
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS backend
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/signalguard ./cmd/server

FROM node:22-alpine AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json* ./
RUN npm install
COPY web .
RUN npm run build

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app -u 10001 app
WORKDIR /app
COPY --from=backend /out/signalguard /app/signalguard
COPY --from=frontend /src/web/dist /app/web/dist
COPY migrations /app/migrations
COPY api /app/api
RUN mkdir -p /app/var/data && chown -R app:app /app
USER app
EXPOSE 8080
ENTRYPOINT ["/app/signalguard"]
