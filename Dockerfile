# Build and test stages run on the build platform and cross-compile for the target
# platform (linux/amd64, linux/arm64); no emulation is needed for the Go build.

# ── Stage 1: Build React console ──
FROM --platform=$BUILDPLATFORM node:22-alpine@sha256:4e5e4d771c83a7427bf92fa7706b43a3bb0e0374ff2583319a4af2e46e05e694 AS frontend

WORKDIR /app/web/console
COPY web/console/package.json web/console/package-lock.json* ./
RUN npm ci
COPY web/console/ .
RUN npm run build

# ── Stage 2: Test and build the Go binary ──
# Keep the minor version in step with the `go` line of go.mod.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Copy built frontend into the source tree so go:embed picks it up
COPY --from=frontend /app/web/console/dist ./web/console/dist

# Run tests (the build fails if tests fail)
RUN go test ./...

# Static binary for the target platform; an empty /out/app becomes the writable working directory
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -buildvcs=false -trimpath -o /out/pipimink ./main.go \
 && mkdir /out/app

# ── Stage 3: Final image (distroless static, non-root) ──
# No configuration is baked in: .env and providers.json are mounted or passed as environment variables.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

# /app belongs to the runtime user so the console can write config files there
COPY --from=builder --chown=65532:65532 /out/app /app
COPY --from=builder /out/pipimink /app/pipimink

WORKDIR /app
USER 65532:65532

EXPOSE 8080

CMD ["./pipimink"]
