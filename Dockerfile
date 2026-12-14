# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm AS build

ARG TARGETOS=linux
ARG TARGETARCH
ARG VERSION=dev
ARG REVISION=unknown
ARG BUILDTIME=unknown

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
    go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION} -X main.revision=${REVISION}" \
    -o /out/rune ./cmd/rune

FROM scratch

ARG VERSION=dev
ARG REVISION=unknown
ARG BUILDTIME=unknown
ARG TARGETOS
ARG TARGETARCH

LABEL org.opencontainers.image.title="rune" \
      org.opencontainers.image.description="Ruckus Unleashed AJAX Prometheus exporter" \
      org.opencontainers.image.url="https://github.com/avanier/rune" \
      org.opencontainers.image.source="https://github.com/avanier/rune" \
      org.opencontainers.image.documentation="https://github.com/avanier/rune#readme" \
      org.opencontainers.image.vendor="avanier" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.created="${BUILDTIME}" \
      org.opencontainers.image.base.name="scratch"

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/rune /rune

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/rune"]
