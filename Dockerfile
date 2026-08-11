# The persian CLI, built static and shipped on nothing.
#
#   docker run --rm ghcr.io/amiranmanesh/persian normalize "علي‌رضا"
#   echo "علي" | docker run --rm -i ghcr.io/amiranmanesh/persian fix-arabic

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build

WORKDIR /src

# The module has no dependencies, so this is only about caching the parse.
COPY go.mod ./
RUN go mod download

COPY . .

# TARGETOS and TARGETARCH come from buildx; BUILDPLATFORM above keeps the
# compiler running natively and cross-compiles instead of emulating.
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=devel

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/persian ./cmd/persian

# A static binary needs no distribution underneath it. Certificates are not
# copied in because nothing here opens a network connection.
FROM scratch

COPY --from=build /out/persian /persian

LABEL org.opencontainers.image.title="persian" \
      org.opencontainers.image.description="Persian (Farsi) text utilities: digits, normalization, currency, keyboard layouts and transliteration." \
      org.opencontainers.image.source="https://github.com/amiranmanesh/persian" \
      org.opencontainers.image.documentation="https://amiranmanesh.github.io/persian/" \
      org.opencontainers.image.licenses="MIT"

ENTRYPOINT ["/persian"]
CMD ["--help"]
