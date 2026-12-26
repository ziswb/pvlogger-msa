# Multi-arch: the cluster runs arm64, the relay on the receiver's server
# usually amd64. The build stage runs natively and cross-compiles.
FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS golang
ARG TARGETARCH

COPY . /
WORKDIR /pvlogger-kpi-exporter

# Module and build caches survive between builds (BuildKit; backlog 58).
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    make prod GOARCH=${TARGETARCH}

# nonroot: uid 65532 also outside the chart (plain docker run); the chart
# sets its own uid. Base images pinned by digest (docs/UPGRADING.md).
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

LABEL author="Bruno Ziswiler"
LABEL description="PV Logger KPI Exporter"
LABEL version="3.7.0"

COPY --from=golang /exporter /exporter

ENTRYPOINT ["/exporter"]
