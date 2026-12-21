# Stage 1: Build React SPA + 50 event poster assets
FROM node:20-alpine AS ui-builder

WORKDIR /src/ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci

COPY ui/ ./
ARG VITE_API_BASE=
ENV VITE_API_BASE=${VITE_API_BASE}
RUN npm run build

# Stage 2: Build static Go API binary (with optional embedded worker support)
FROM golang:1.26-alpine AS go-builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Stage 3: Minimal unified Heroku runtime container
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=go-builder /out/api /usr/local/bin/api
COPY --from=ui-builder /src/ui/dist /app/ui/dist

ENV BIND_HOST=0.0.0.0 \
    STATIC_DIR=/app/ui/dist \
    EMBED_WORKER=true \
    LOG_FORMAT=json

CMD ["/usr/local/bin/api"]
