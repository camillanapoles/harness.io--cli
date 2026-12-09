# CLI Harness — imagem de desenvolvimento e de execução.
#
# Duas saídas de uma vez:
#   1. desenvolvimento paralelo server × CLI (o CLI roda ao lado do
#      harness/harness numa rede Docker, apontando para http://harness:3000);
#   2. publicação de um binário reproduzível, sem depender da máquina de quem
#      buildou.
#
# Camadas ordenadas por frequência de mudança: go.mod/go.sum mudam pouco, o
# código muda muito. Assim o cache de camadas do Docker (ou do buildx no CI)
# reaproveita a compilação de todas as dependências em quase todo build.

# ---- build ------------------------------------------------------------------
FROM golang:1.26 AS build

WORKDIR /src

# Dependency layer: invalidated only when the module graph changes.
COPY go.mod go.sum ./
COPY modules/har/go.mod modules/har/go.sum ./modules/har/
RUN go mod download

# Source layer.
COPY . .

# Build metadata is injected, never guessed. VERSION is set by the release
# workflow; a plain `docker build` produces "dev", which is honest.
ARG VERSION=dev
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/harness ./cmd/harness

# ---- runtime ----------------------------------------------------------------
# distroless/static: no shell, no package manager, ~2 MB. The CLI is a static Go
# binary, so anything larger is attack surface for no capability.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/harness /usr/local/bin/harness

USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/harness"]
CMD ["--help"]
