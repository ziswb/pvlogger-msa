# Multi-arch (backlog 56): the build stage runs natively and cross-compiles
# for the target platform.
FROM --platform=$BUILDPLATFORM golang:1.27.4@sha256:5f1b98fa02fe396ebce2a0227a0e08309e11792915b9dd2e1f71053d7e7e6666 AS golang
ARG TARGETARCH

COPY . /
WORKDIR /pvlogger-modbus-mock

# Module and build caches survive between builds (BuildKit; backlog 58).
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    make prod GOARCH=${TARGETARCH}

# nonroot: uid 65532 also outside the chart (plain docker run); the chart
# sets its own uid. Base images pinned by digest (docs/UPGRADING.md).
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

LABEL author="Bruno Ziswiler"
LABEL description="PVLogger Modbus mock - the synthetic plant over Modbus TCP and its history backfill, for local development"
LABEL version="1.0.6"

COPY --from=golang /mock-server /mock-server
# The history backfill runs from the same image: command /backfill.
COPY --from=golang /backfill /backfill

EXPOSE 8502

ENTRYPOINT ["/mock-server"]
