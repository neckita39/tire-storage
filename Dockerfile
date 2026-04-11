# Stage 1: Build
FROM golang:1.24-alpine AS build

RUN apk add --no-cache git gcc musl-dev curl

# Install templ CLI
RUN go install github.com/a-h/templ/cmd/templ@latest

# Install tailwindcss standalone CLI
RUN curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v3.4.17/tailwindcss-linux-x64 \
    && chmod +x tailwindcss-linux-x64 \
    && mv tailwindcss-linux-x64 /usr/local/bin/tailwindcss

WORKDIR /app

# Copy go.mod and go.sum first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate templ files
RUN templ generate

# Build Tailwind CSS
RUN mkdir -p static && \
    tailwindcss -i static/input.css -o static/output.css --minify 2>/dev/null || true

# Build Go binary (CGO_ENABLED=1 for mattn/go-sqlite3)
RUN CGO_ENABLED=1 GOOS=linux go build -tags fts5 -ldflags="-s -w" -o /app/server ./cmd/server

# Stage 2: Runtime
FROM alpine:3.21

# libc6-compat needed for CGO-built binary; ca-certificates for HTTPS; tzdata for timezones
RUN apk add --no-cache ca-certificates tzdata libc6-compat

WORKDIR /app

# Copy binary from build stage
COPY --from=build /app/server .

# Copy static assets and migrations
COPY --from=build /app/static ./static
COPY --from=build /app/migrations ./migrations

EXPOSE 8080

ENTRYPOINT ["/app/server"]
