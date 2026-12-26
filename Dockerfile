# Stage 1: Frontend build
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Go build
FROM golang:1.24-alpine AS backend
RUN apk add --no-cache git gcc musl-dev
# Install templ CLI (needed for print template)
RUN go install github.com/a-h/templ/cmd/templ@v0.3.1001
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Copy frontend build output (so it's available if needed at compile time)
COPY --from=frontend /app/frontend/dist ./frontend/dist
# Generate templ files (print template)
RUN templ generate
# Build Go binary (CGO_ENABLED=1 for mattn/go-sqlite3)
RUN CGO_ENABLED=1 GOOS=linux go build -tags fts5 -ldflags="-s -w" -o /app/server ./cmd/server

# Stage 3: Runtime
FROM alpine:3.21
# libc6-compat needed for CGO-built binary; ca-certificates for HTTPS; tzdata for timezones
RUN apk add --no-cache ca-certificates tzdata libc6-compat
WORKDIR /app
# Copy binary from build stage
COPY --from=backend /app/server .
# Copy migrations
COPY --from=backend /app/migrations ./migrations
# Copy static assets (favicon etc.)
COPY --from=backend /app/static ./static
# Copy React SPA
COPY --from=frontend /app/frontend/dist ./frontend/dist
EXPOSE 8080
ENTRYPOINT ["/app/server"]
