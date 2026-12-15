# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:26.13.1-alpine@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5 AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY web/index.html web/style.css web/wave.svg web/vite.config.js ./
COPY web/src/ ./src/
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS base
RUN mkdir -p /state/config /state/data

# Release builds supply the packaged Linux binaries via a named build context.
FROM base AS binaries
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/assets.go web/
COPY --from=web /web/dist web/dist
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /kvr-linux-$TARGETARCH ./cmd/kvr

FROM scratch
ARG TARGETARCH
COPY --from=binaries /kvr-linux-${TARGETARCH} /kvr
COPY --from=base /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=base --chown=10001:10001 /state /state
ENV XDG_CONFIG_HOME=/state/config \
    XDG_DATA_HOME=/state/data
USER 10001:10001
EXPOSE 8787
ENTRYPOINT ["/kvr"]
CMD ["-container"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/kvr", "-healthcheck"]
