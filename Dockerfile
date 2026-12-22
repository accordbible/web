# Stage 1: Build responsive Vue 3 + Quasar SPA
FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build single-binary pure-Go AccordBible Web server
FROM golang:1.26-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=frontend /src/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o /out/accordbible-web .

# Stage 3: Minimal runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=backend /out/accordbible-web /usr/local/bin/accordbible-web

ENV ACCORDBIBLE_HOST=0.0.0.0 \
    ACCORDBIBLE_PORT=33377 \
    ACCORDBIBLE_HOME=/data/accordbible

VOLUME ["/data/accordbible"]
EXPOSE 33377

HEALTHCHECK --interval=30s --timeout=5s --start-period=60s \
  CMD wget -qO- http://127.0.0.1:${ACCORDBIBLE_PORT}/health || exit 1

ENTRYPOINT ["/usr/local/bin/accordbible-web"]
