# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X github.com/sidimam/wellness-gateway/internal/server.Version=${VERSION}" \
    -o /out/wellness-gateway ./cmd/wellness-gateway

# Base fissata per digest (alpine 3.24, supportata fino al 1/6/2028): la aggiorna Dependabot.
FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
LABEL org.opencontainers.image.source="https://github.com/sidimam/wellness-gateway" \
      org.opencontainers.image.description="Always-on booking engine for Technogym mywellness classes (multi-profile) with APNs push for the Wellness Booking iOS app" \
      org.opencontainers.image.licenses="MIT"
# apk upgrade: la ricostruzione settimanale senza cache prende le correzioni dei pacchetti anche con la base fissata.
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata su-exec
COPY --from=build /out/wellness-gateway /usr/local/bin/wellness-gateway
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh
ENV LISTEN_ADDR=:8585 CONFIG_DIR=/config TZ=Europe/Rome
EXPOSE 8585
VOLUME ["/config"]
# L'healthcheck lo fa il binario stesso (niente curl nell'immagine).
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s \
  CMD ["/usr/local/bin/wellness-gateway", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
