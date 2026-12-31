# ---------- Stage 1: Builder (has Go compiler, ~800 MB) ----------
FROM golang:1.26-alpine AS builder

WORKDIR /app

# LAYER CACHING TRICK: Copy only dependency files first.
# If your Go code changes but go.mod doesn't, Docker reuses the cached download layer!
COPY go.mod go.sum ./
RUN go mod download

# Now copy the rest of the Go source code
COPY . .

# Compile 3 static Linux binaries (CGO_ENABLED=0 means zero C library dependencies)
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/migrate ./cmd/migrate

# ---------- Stage 2: Tiny Runtime Image (~25 MB) ----------
FROM alpine:3.21

# ca-certificates is REQUIRED so Go worker can call HTTPS sites (youtube.com) & Gmail SMTP!
# tzdata gives proper timezone formatting in logs/emails.
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy ONLY the compiled binaries and SQL migrations (no Go compiler, no source code!)
COPY --from=builder /out/api ./api
COPY --from=builder /out/worker ./worker
COPY --from=builder /out/migrate ./migrate
COPY migrations ./migrations

EXPOSE 8080

# Default command (worker and migrate override this in docker-compose.yml)
CMD ["./api"]