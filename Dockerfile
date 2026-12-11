# Build stages run on the build platform and cross-compile for the target
# platform (linux/amd64, linux/arm64); no emulation is needed for the Go build.

# ── Stage 1: Build React console ──
FROM --platform=$BUILDPLATFORM node:26-alpine@sha256:454d0b047f8c94058fee4e5c4c05c6ff84eb61989321c334cbb6f343f295a9eb AS frontend

WORKDIR /app/web/console
COPY web/console/package.json web/console/package-lock.json* ./
RUN npm ci
COPY web/console/ .
RUN npm run build

# ── Stage 2: Build the Go binary (tests run in the CI job `Quality And Tests`) ──
# Keep the minor version in step with the `go` line of go.mod.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine@sha256:cf2fc05a29c7c40e7e14c6528ed5ca016d2b82daa1104c8004d9679589c7ed4d AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Copy built frontend into the source tree so go:embed picks it up
COPY --from=frontend /app/web/console/dist ./web/console/dist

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
