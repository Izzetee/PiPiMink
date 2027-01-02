# Development image of Dark Factory runs for this repository (linux/amd64 only). It is not the PiPiMink release image
# (../../Dockerfile). Build context: df/sandbox/ (only package.json and package-lock.json are copied from it).
# Every base is pinned tag@digest (multi-arch index digest; Renovate's Dockerfile manager keeps them current).
# The tags of the golang and golangci-lint stages equal go.mod (toolchain line) and the golangci-lint version of ci.yml;
# the gitleaks digest is the one of ci.yml (v8.30.1). No browser: the first change that needs one extends this image as its
# first task (design D7 of the df-readiness change, extension rule in docs/df/project.md).

# ── Go toolchain and swag (version of go.mod) ──
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS go
RUN CGO_ENABLED=0 GOBIN=/out go install github.com/swaggo/swag/cmd/swag@v1.16.6

# ── Rust toolchain (version of the image tag; rustup checks the checksums of the two added components) ──
FROM rust:1.101.0-slim-trixie@sha256:80ef3a39857119e38e07dec5b547e64e0834a0454a94786fd3b4addf82d18f97 AS rust
RUN rustup component add clippy rustfmt \
    && mv "$(rustc --print sysroot)" /out \
    && rm -rf /out/share/doc /out/share/man

# ── Single-binary tools ──
FROM golangci/golangci-lint:v2.16.0@sha256:8e228091f8898f4c47250baee41ec2a45efe3a4e8d34872a3d041b05ce86ff93 AS golangci
FROM ghcr.io/gitleaks/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f AS gitleaks

# ── Model files for the router spike (router-decision-api M0, variant b2); leave again when b2 is not chosen ──
FROM ghcr.io/izzetee/pipimink-router-model:minilm-l12-v2-e8f8c21@sha256:001293aaf779683805d556eeeda986c8885116989258b12e911d738fa672e05d AS model

# ── Final: Debian 13 with Node 26, npm and the non-root user node (UID 1000) ──
FROM node:26-trixie-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818

ENV DEBIAN_FRONTEND=noninteractive

# Apt packages are not pinned (Debian security updates); the published digest is what Dark Factory runs. The base
# digest is the current head of its tag, so apt-get upgrade (not a newer digest) brings in the Debian security fixes the
# scan gate asks for. This is a deliberate break of reproducibility: the digest stays pinned, the Debian packages float
# until the next base bump.
# postgresql: server and client without a default cluster (the throwaway database of scripts/df-check.sh --db is made
# by the running user; the package's snakeoil key and certificate are removed in the same layer); libnss-wrapper: a passwd entry for an arbitrary UID; gcc and libc6-dev: go test -race.
RUN mkdir -p /etc/postgresql-common \
    && echo 'create_main_cluster = false' > /etc/postgresql-common/createcluster.conf \
    && apt-get update \
    && apt-get upgrade -y --no-install-recommends \
    && apt-get install -y --no-install-recommends \
        bash ca-certificates gcc git jq libc6-dev libnss-wrapper postgresql python3 python3-yaml \
    && rm -f /etc/ssl/private/ssl-cert-snakeoil.key /etc/ssl/certs/ssl-cert-snakeoil.pem \
    && rm -rf /var/lib/apt/lists/*

COPY --from=go /usr/local/go /usr/local/go
COPY --from=go /out/swag /usr/local/bin/swag
COPY --from=rust /out /usr/local/rust
COPY --from=model / /opt/models/paraphrase-multilingual-MiniLM-L12-v2/
RUN cd /opt/models/paraphrase-multilingual-MiniLM-L12-v2 \
    && printf '%s  %s\n' \
        783fea82d71a58179b830a4dbd2d58447e640609e98eedf9ffa12622d375a672 model.onnx \
        cfc8146abe2a0488e9e2a0c56de7952f7c11ab059eca145a0a727afce0db2865 sentencepiece.bpe.model | sha256sum -c -
COPY --from=golangci /usr/bin/golangci-lint /usr/local/bin/golangci-lint
COPY --from=gitleaks /usr/bin/gitleaks /usr/local/bin/gitleaks

# OpenSpec CLI and markdownlint-cli2 from the lockfile (the only files taken from the build context).
COPY package.json package-lock.json /opt/df-tools/
RUN npm ci --ignore-scripts --prefix /opt/df-tools --cache /tmp/npm-cache --no-audit --no-fund \
    && rm -rf /tmp/npm-cache

# GOTOOLCHAIN=local and GOPROXY without a direct fallback keep Go inside the egress contract; -buildvcs=false because
# the workspace may belong to another UID than the run (VCS stamping would fail every build); the opt-outs keep tools
# from calling out. There is no rustup, so a toolchain file never downloads another Rust; two build jobs fit the CPU and
# memory limits of a run.
ENV GOTOOLCHAIN=local \
    GOPROXY=https://proxy.golang.org \
    GOFLAGS=-buildvcs=false \
    CARGO_BUILD_JOBS=2 \
    PATH=/opt/df-tools/node_modules/.bin:/usr/local/go/bin:/usr/local/rust/bin:/usr/lib/postgresql/17/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    NPM_CONFIG_UPDATE_NOTIFIER=false \
    NPM_CONFIG_FUND=false \
    DO_NOT_TRACK=1 \
    OPENSPEC_TELEMETRY=0

# A wrong pin fails the build here. Every tool is checked and its output is printed, so one build log shows all
# failures; a tool that is missing prints nothing that matches and fails. Patterns anchor on the number.
# Formats (read from the upstream sources and release binaries of the pinned versions):
#   golangci-lint v2.16.0: "golangci-lint has version 2.16.0 built with go1.27.0 from <sha> on <date>"
#   gitleaks v8.30.1:      "8.30.1"
#   swag v1.16.6:          "swag version v1.16.4" (upstream did not bump swag.Version; the module line below pins v1.16.6)
#   openspec 1.17.0:       "1.17.0"; markdownlint-cli2 0.24.2: "markdownlint-cli2 v0.24.2 (markdownlint v0.42.2)"
#   (--help exits 2, so --version is used; it also lints the glob "--version", which matches no file)
RUN fails=0; \
    chk() { n=$1; p=$2; shift 2; o=$("$@" 2>&1); st=$?; echo "== $n: $(printf '%s\n' "$o" | head -n 2 | tr '\n' ' ')"; \
        [ "$st" = 0 ] || { echo "FAIL $n: exit status $st"; fails=1; }; \
        printf '%s\n' "$o" | grep -Eq "$p" || { echo "FAIL $n: no match for $p"; fails=1; }; }; \
    chk go '(^|[^0-9.])go1\.27\.5([^0-9.]|$)' go version; \
    chk rustc '^rustc 1\.101\.0 ' rustc --version; \
    chk cargo '^cargo 1\.101\.0 ' cargo --version; \
    chk clippy '^clippy 0\.1\.101 ' cargo clippy --version; \
    chk rustfmt '^rustfmt [0-9]' cargo fmt --version; \
    chk git '^git version (2\.(2[7-9]|[3-9][0-9])|[3-9])\.' git --version; \
    chk node '^v26\.[0-9]+\.[0-9]+$' node --version; \
    chk npm '^[0-9]+\.[0-9]+\.[0-9]+$' npm --version; \
    chk golangci-lint '(^|[^0-9.])v?2\.16\.0([^0-9.]|$)' golangci-lint --version; \
    chk gitleaks '(^|[^0-9.])v?8\.30\.1([^0-9.]|$)' gitleaks version; \
    chk swag '^swag version v1\.16\.4$' swag --version; \
    chk swag-module 'mod[[:space:]]+github\.com/swaggo/swag[[:space:]]+v1\.16\.6[[:space:]]' go version -m /usr/local/bin/swag; \
    chk openspec '^1\.17\.0$' openspec --version; \
    chk markdownlint-cli2 '^markdownlint-cli2 v0\.24\.2 ' sh -c 'cd /tmp && markdownlint-cli2 --version'; \
    chk initdb '\(PostgreSQL\) 17\.' initdb --version; \
    chk pg_ctl '\(PostgreSQL\) 17\.' pg_ctl --version; \
    chk createdb '\(PostgreSQL\) 17\.' createdb --version; \
    chk psql '\(PostgreSQL\) 17\.' psql --version; \
    chk python-yaml '^[0-9]+\.' python3 -c 'import yaml; print(yaml.__version__)'; \
    chk jq '^jq-[0-9]' jq --version; \
    chk gcc '^gcc ' gcc --version; \
    chk bash '^GNU bash, version [0-9]' bash --version; \
    chk libnss-wrapper 'libnss_wrapper\.so$' sh -c 'ls /usr/lib/*/libnss_wrapper.so'; \
    [ "$fails" = 0 ]

# Dark Factory starts the sandbox with an arbitrary UID: the working directory must be enterable for every UID, which
# the home directory of the node user is not. /workspace is created root-owned with mode 0755 (read and enter only):
# nothing in the image writes to the working directory (caches live below HOME, scratch below TMPDIR), and Dark Factory
# mounts its own workspace and sets HOME.
USER 1000:1000
WORKDIR /workspace
