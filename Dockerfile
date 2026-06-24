# ---- build stage ----
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git upx

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download 2>/dev/null || true
COPY . .

ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
        -trimpath \
        -ldflags="-s -w \
            -X main.version=${VERSION} \
            -X main.commit=${COMMIT} \
            -X main.buildTime=${BUILD_TIME}" \
        -o /keybox \
        ./cmd/keybox && \
    upx --best --lzma /keybox

# Prepare minimal passwd/group so the final image can run as non-root.
RUN echo "keybox:x:10000:10000::/home/keybox:/sbin/nologin" > /passwd && \
    echo "keybox:x:10000:" > /group

# ---- runtime stage ----
FROM scratch

COPY --from=builder /passwd /etc/passwd
COPY --from=builder /group  /etc/group
COPY --from=builder /keybox /keybox

# Default directories for checkpoint, master key, and socket.
# Mount host paths or volumes into these locations.
VOLUME ["/var/lib/keybox", "/run/keybox"]

# hadolint ignore=DL3060
# These are default directory PATHS, not secrets. Actual secret material
# (master key, checkpoint blob) is mounted at runtime via Docker volumes.
ENV KEYBOXD_ADDR="unix:/run/keybox/keybox.sock" \
    KEYBOXD_CHECKPOINT_PATH="/var/lib/keybox/checkpoint" \
    KEYBOXD_MASTER_KEY_PATH="/var/lib/keybox/master.key"

USER keybox:keybox

ENTRYPOINT ["/keybox"]
CMD ["serve"]
