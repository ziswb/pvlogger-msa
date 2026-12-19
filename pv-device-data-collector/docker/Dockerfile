# Multi-arch (backlog 56): the build stage runs natively and cross-compiles
# for the target platform.
FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:4e7a11d248b16260caa034237b6215aeafa85cb8014fd8617b09f3456fd332ad AS golang
ARG TARGETARCH

COPY . /
WORKDIR /pv-device-data-collector

# Module and build caches survive between builds (BuildKit; backlog 58).
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    make prod GOARCH=${TARGETARCH}

# nonroot: uid 65532 also outside the chart (plain docker run); the chart
# sets its own uid. Base images pinned by digest (docs/UPGRADING.md).
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

LABEL author="Bruno Ziswiler"
LABEL description="PV Device Data Collector written in Go"
LABEL version="3.7.12"

COPY --from=golang /device-data-collector /device-data-collector

ENTRYPOINT ["/device-data-collector"]