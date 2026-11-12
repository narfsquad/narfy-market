# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/narfy ./cmd/narfy
# Empty data directory for the SQLite file, owned by the distroless nonroot
# user. Named volumes mounted here inherit this ownership.
RUN mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/narfy /narfy
COPY --from=build --chown=65532:65532 /out/data /data
ENV DATABASE_PATH=/data/narfy.db
VOLUME /data
EXPOSE 8080 9091
USER nonroot:nonroot
ENTRYPOINT ["/narfy"]
