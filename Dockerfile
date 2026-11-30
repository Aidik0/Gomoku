# syntax=docker/dockerfile:1

# ---- Stage 1: build ---------------------------------------------------------
# A full Go toolchain image compiles the binary. This stage is heavy (hundreds
# of MB) but it is discarded — only the compiled binary is copied into the final
# image, so none of this bloat ships.
FROM golang:1.27-alpine AS build

# gcc and musl-dev are here only so the race detector can run in the test gate
# below; the app itself uses the pure-Go SQLite driver and needs no C compiler.
RUN apk add --no-cache gcc musl-dev

WORKDIR /src

# Copy go.mod/go.sum first and download deps as a separate layer. Docker caches
# this layer, so dependencies are only re-downloaded when these files change —
# not on every source edit.
COPY go.mod go.sum ./
RUN go mod download

# Now copy the rest of the source.
COPY . .

# Build gate: run the full test suite, including the race detector, before
# producing a binary. A failing or racy test fails the image build. The Linux
# build image has gcc, so -race works here even though it cannot on Windows.
RUN CGO_ENABLED=1 go test -race ./...

# Compile a static binary. CGO_ENABLED=0 forces pure-Go (no libc dependency),
# so the binary runs on a bare image. -ldflags "-s -w" strips debug info to
# shrink it. The result lands at /out/server.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/server ./cmd/server

# ---- Stage 2: runtime -------------------------------------------------------
# A minimal Alpine image. We use alpine (not scratch) so there is a shell and CA
# certificates for debugging while you are learning; the cost is only ~8 MB.
FROM alpine:3.20

# ca-certificates lets the server make outbound HTTPS calls if ever needed;
# wget (busybox) gives the healthcheck something to call.
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy just the compiled binary from the build stage.
COPY --from=build /out/server /app/server

# The SQLite file lives here; docker-compose mounts a named volume at this path
# so data survives container recreation. Create it with open perms for the
# non-root user below.
RUN mkdir -p /data

# Run as a non-root user — least privilege, so a compromise of the process does
# not have root in the container.
RUN adduser -D -u 10001 appuser && chown -R appuser /data /app
USER appuser

# Document the config the app reads (compose/run can override these).
ENV PORT=8080 \
    DB_PATH=/data/gomoku.db

EXPOSE 8080

# A healthcheck lets Docker/compose know the server is actually serving.
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null http://localhost:8080/api/rooms || exit 1

ENTRYPOINT ["/app/server"]
