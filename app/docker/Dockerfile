# Builds the standalone public Filterest application image.
# Connects canonical backend and frontend source to one non-root runtime image.
# Keeps a transferred source folder buildable without embedding-product content.
# The companion Compose contract supplies its database and persistent volumes.
FROM node:24-alpine AS frontend-builder

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY frontend/ ./frontend/
COPY components/ ./components/
# The Vite configuration inlines the page-recovery script and style that the backend also serves.
COPY backend/core_components/frontend_assets/shell_boot_recovery.js backend/core_components/frontend_assets/shell_boot_recovery.css ./backend/core_components/frontend_assets/
COPY server_tools/lib/easelect_private_paths.mjs ./server_tools/lib/easelect_private_paths.mjs
# Both modules the Vite configuration imports take the project-folder rule from here.
COPY server_tools/lib/filterest_project_boundary.cjs ./server_tools/lib/filterest_project_boundary.cjs
# The Vite configuration takes its development port from the shared port rule.
COPY server_tools/lib/native_development_ports.env ./server_tools/lib/native_development_ports.env
COPY server_tools/scripts/local_filterest_target.cjs ./server_tools/scripts/local_filterest_target.cjs
RUN FILTEREST_PROJECT_ROOT_OVERRIDE=/app npm run build

FROM golang:1.26.9-alpine3.24 AS backend-builder

# Alpine packages are constrained by the Alpine release branch in each stage's
# base image (3.24), never by exact builds. A branch index holds only the newest
# build of each package and removes the one it replaces, so an exact pin such as
# `pkg=1.2.3-r0` stops resolving at the next rebuild and the image can no longer
# be built; that broke the 9.3.11 and 9.3.16 releases. Fuzzy `pkg~=1.2` pins only
# delay it: ca-certificates and tzdata change their whole version inside a
# branch. A stable branch takes only security and bug-fix updates, and the exact
# versions an image received stay in that image's own package database
# (`apk info -v`), which is where image scanners read them. The backend binary
# links the C library dynamically, so this stage and the final stage must name
# the same branch. testing/python/alpine_package_policy.py checks both rules.
# hadolint ignore=DL3018
RUN apk add --no-cache \
    ca-certificates \
    gcc \
    git \
    libwebp-dev \
    musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

ARG FILTEREST_GIT_COMMIT=
ARG FILTEREST_SOURCE_DIRTY=

COPY main.go ./
COPY backend/ ./backend/
COPY components/ ./components/
COPY frontend/shared/ ./frontend/shared/
# The backend embeds the public repository identity used for release checks.
COPY server_tools/repository_details.go server_tools/repo_details.json ./server_tools/
COPY server_tools/admin_credential_recovery/ ./server_tools/admin_credential_recovery/
COPY server_tools/lib/build_stamp_ldflags.sh ./server_tools/lib/build_stamp_ldflags.sh

RUN case "$FILTEREST_GIT_COMMIT" in \
        ''|unknown|source-copy) ;; \
        *) case "$FILTEREST_GIT_COMMIT" in \
               *[!0-9a-f]*) printf 'Invalid build commit\n' >&2; exit 1 ;; \
           esac; \
           [ "${#FILTEREST_GIT_COMMIT}" -eq 40 ] || { printf 'Invalid build commit\n' >&2; exit 1; } ;; \
    esac && \
    case "$FILTEREST_SOURCE_DIRTY" in \
        ''|true|false) ;; \
        *) printf 'Invalid source dirty flag\n' >&2; exit 1 ;; \
    esac && \
    stamp_ldflags="$(sh server_tools/lib/build_stamp_ldflags.sh ldflags /app)" && \
    case "$FILTEREST_GIT_COMMIT:$FILTEREST_SOURCE_DIRTY" in \
        :*|unknown:*|source-copy:*|*:) ;; \
        *) stamp_ldflags="$stamp_ldflags -X easelect/backend/core_components/build_stamp.gitCommit=$FILTEREST_GIT_COMMIT -X easelect/backend/core_components/build_stamp.sourceDirty=$FILTEREST_SOURCE_DIRTY" ;; \
    esac && \
    CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-w -s -X main.buildEnv=prod $stamp_ldflags" \
    -o filterest .
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-w -s" \
    -o filterest-admin-recovery ./server_tools/admin_credential_recovery

# Selects the derived release identity when a generated public checkout has it.
# Canonical source-only copies may omit it; those images stay usable but report
# only unverified VERSION markers instead of inventing a release identity.
FROM alpine:3.24 AS release-identity-selector

WORKDIR /release-identity

COPY . /source
RUN mkdir -p ./selected && \
    if [ -f /source/BUILD_IDENTITY.json ] && [ ! -L /source/BUILD_IDENTITY.json ]; then \
        cp /source/BUILD_IDENTITY.json ./selected/BUILD_IDENTITY.json; \
    elif [ -e /source/BUILD_IDENTITY.json ] || [ -L /source/BUILD_IDENTITY.json ]; then \
        printf 'BUILD_IDENTITY.json must be a regular file\n' >&2; \
        exit 1; \
    fi

FROM alpine:3.24

WORKDIR /filterest/app

ARG FILTEREST_APP_VERSION=unknown
ARG FILTEREST_DB_VERSION=unknown
ARG FILTEREST_GIT_COMMIT=unknown
ARG FILTEREST_RUNTIME_UID=1000
ARG FILTEREST_RUNTIME_GID=1000

ENV EASELECT_RUNTIME_MODE=docker \
    FILTEREST_ROOT=/filterest \
    FILTEREST_APPLICATION_ROOT=/filterest/app

LABEL org.opencontainers.image.title="Filterest" \
      org.opencontainers.image.version="${FILTEREST_APP_VERSION}" \
      org.opencontainers.image.revision="${FILTEREST_GIT_COMMIT}" \
      filterest.db_version="${FILTEREST_DB_VERSION}"

# Unpinned within the release branch; the backend-builder stage explains why.
# hadolint ignore=DL3018
RUN apk add --no-cache \
    bash \
    ca-certificates \
    libwebp \
    tzdata

RUN case "${FILTEREST_RUNTIME_UID}:${FILTEREST_RUNTIME_GID}" in \
        *[!0-9:]*|:*|*:) printf 'runtime UID/GID must be numeric\n' >&2; exit 1 ;; \
    esac && \
    [ "${FILTEREST_RUNTIME_UID}" -ge 1 ] && \
    [ "${FILTEREST_RUNTIME_GID}" -ge 1 ] && \
    runtime_group="$(awk -F: -v gid="${FILTEREST_RUNTIME_GID}" '$3 == gid { print $1; exit }' /etc/group)" && \
    if [ -z "$runtime_group" ]; then \
        addgroup -g "${FILTEREST_RUNTIME_GID}" -S filterest; \
        runtime_group=filterest; \
    fi && \
    adduser -u "${FILTEREST_RUNTIME_UID}" -S filterest -G "$runtime_group"

COPY --from=backend-builder /app/filterest ./filterest
COPY --from=backend-builder /app/filterest-admin-recovery ./filterest-admin-recovery
COPY frontend/ ./frontend/
COPY components/ ./components/
# Runtime language-source maintenance scans both immutable source families.
# Keep backend source readable in the final image without granting write access.
COPY backend/ ./backend/
COPY --from=frontend-builder /app/frontend/dist ./frontend/dist
COPY docs/ ./docs/
COPY go.mod ./go.mod
COPY --from=release-identity-selector /release-identity/selected/ ./
RUN mkdir -p ./server_tools/versioning
COPY server_tools/versioning/release_ledger.v1.jsonl ./server_tools/versioning/release_ledger.v1.jsonl
COPY server_tools/migrations/ ./server_tools/migrations/
COPY server_tools/public_bootstrap/source/fixtures/ ./server_tools/public_bootstrap/source/fixtures/
COPY VERSION_* ./
COPY docker/docker-entrypoint.sh ./docker/docker-entrypoint.sh
COPY docker/verify-runtime-frontend.sh ./docker/verify-runtime-frontend.sh

# COPY keeps the modes the files had in the build folder, so a checkout made
# under a restrictive umask would leave the source and the entrypoint readable
# only by root. The one lock below makes the tree readable by the runtime user
# and read-only for everyone, whatever the host's umask was.
RUN sh ./docker/verify-runtime-frontend.sh . && \
    mkdir -p \
        /filterest/config \
        /filterest/keys/tls \
        /filterest/keys/filterest_runtime \
        /filterest/projects \
        /filterest/data/bootstrap \
        /filterest/data/storage \
        /filterest/data/storage_deleted \
        /filterest/data/runtime \
        /filterest/backups && \
    chmod -R a+rX,a-w /filterest/app

USER filterest

EXPOSE 8082

HEALTHCHECK --interval=10s --timeout=5s --start-period=20s --retries=12 \
    CMD if [ "${FILTEREST_LOCAL_TLS:-}" = "true" ] || [ "${FILTEREST_LOCAL_TLS:-}" = "1" ]; then \
          wget --no-verbose --tries=1 --spider --no-check-certificate https://127.0.0.1:8082/health; \
        else \
          wget --no-verbose --tries=1 --spider http://127.0.0.1:8082/health; \
        fi

ENTRYPOINT ["/filterest/app/docker/docker-entrypoint.sh"]
CMD ["/filterest/app/filterest"]
