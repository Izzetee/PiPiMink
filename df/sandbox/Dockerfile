# Development image of Dark Factory runs for this repository (linux/amd64 only). It is not the PiPiMink release image
# (../../Dockerfile). Build context: df/sandbox/ (only package.json and package-lock.json are copied from it).
# Every base is pinned tag@digest (multi-arch index digest; Renovate's Dockerfile manager keeps them current).
# The tags of the golang and golangci-lint stages equal go.mod (toolchain line) and the golangci-lint version of ci.yml;
# the gitleaks digest is the one of ci.yml (v8.30.1). No Rust toolchain and no browser: the first change that needs one
# extends this image as its first task (design D7 of the df-readiness change, extension rule in docs/df/project.md).

# ── Go toolchain and swag (version of go.mod) ──
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS go
RUN CGO_ENABLED=0 GOBIN=/out go install github.com/swaggo/swag/cmd/swag@v1.16.6

# ── Single-binary tools ──
FROM golangci/golangci-lint:v2.15.0@sha256:fbfcfd12a6f8d7f1b97b3362ca80fc2a244d46863148c73cb88e7793af96c481 AS golangci
FROM ghcr.io/gitleaks/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f AS gitleaks

# ── Final: Debian 13 with Node 26, npm and the non-root user node (UID 1000) ──
FROM node:26-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818

ENV DEBIAN_FRONTEND=noninteractive

# Apt packages are not pinned (Debian security updates); the published digest is what Dark Factory runs.
# postgresql: server and client without a default cluster (the throwaway database of scripts/df-check.sh --db is made
# by the running user; the package's snakeoil key and certificate are removed in the same layer); libnss-wrapper: a passwd entry for an arbitrary UID; gcc and libc6-dev: go test -race.
RUN mkdir -p /etc/postgresql-common \
    && echo 'create_main_cluster = false' > /etc/postgresql-common/createcluster.conf \
    && apt-get update \
    && apt-get install -y --no-install-recommends \
        bash ca-certificates gcc git jq libc6-dev libnss-wrapper postgresql python3 python3-yaml \
    && rm -f /etc/ssl/private/ssl-cert-snakeoil.key /etc/ssl/certs/ssl-cert-snakeoil.pem \
    && rm -rf /var/lib/apt/lists/*

COPY --from=go /usr/local/go /usr/local/go
COPY --from=go /out/swag /usr/local/bin/swag
COPY --from=golangci /usr/bin/golangci-lint /usr/local/bin/golangci-lint
COPY --from=gitleaks /usr/bin/gitleaks /usr/local/bin/gitleaks

# OpenSpec CLI and markdownlint-cli2 from the lockfile (the only files taken from the build context).
COPY package.json package-lock.json /opt/df-tools/
RUN npm ci --ignore-scripts --prefix /opt/df-tools --cache /tmp/npm-cache --no-audit --no-fund \
    && rm -rf /tmp/npm-cache

# GOTOOLCHAIN=local and GOPROXY without a direct fallback keep Go inside the egress contract; -buildvcs=false because
# the workspace may belong to another UID than the run (VCS stamping would fail every build); the opt-outs keep tools
# from calling out.
ENV GOTOOLCHAIN=local \
    GOPROXY=https://proxy.golang.org \
    GOFLAGS=-buildvcs=false \
    PATH=/opt/df-tools/node_modules/.bin:/usr/local/go/bin:/usr/lib/postgresql/17/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    NPM_CONFIG_UPDATE_NOTIFIER=false \
    NPM_CONFIG_FUND=false \
    DO_NOT_TRACK=1 \
    OPENSPEC_TELEMETRY=0

# A wrong pin fails the build here.
RUN go version | grep -q ' go1\.27\.5 ' \
    && git --version | awk '{ split($3, v, "."); exit !(v[1] > 2 || (v[1] == 2 && v[2] >= 27)) }' \
    && node --version | grep -q '^v26\.' \
    && npm --version \
    && golangci-lint --version | grep -q ' version 2\.15\.0 ' \
    && gitleaks version | grep -q '8\.30\.1' \
    && swag --version | grep -q 'v1\.16\.6' \
    && openspec --version | grep -qx '1\.15\.0' \
    && markdownlint-cli2 --help | grep -q 'markdownlint-cli2 v0\.24\.2 ' \
    && initdb --version | grep -q '(PostgreSQL) 17\.' \
    && pg_ctl --version && createdb --version && psql --version \
    && python3 -c 'import yaml' \
    && jq --version \
    && gcc --version | head -n 1 \
    && bash --version | head -n 1 \
    && ls /usr/lib/*/libnss_wrapper.so

USER 1000:1000
WORKDIR /home/node
