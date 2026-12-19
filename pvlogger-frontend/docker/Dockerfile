# Stage 1: Angular SPA, native on the build host like the JAR stage. Layered
# so unchanged web sources are a full cache hit: the npm ci layer only
# invalidates on lockfile changes, test+build only on changes under src/web/.
FROM --platform=$BUILDPLATFORM node:26-alpine@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS web

WORKDIR /app
COPY pvlogger-frontend/src/web/package.json pvlogger-frontend/src/web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci

COPY pvlogger-frontend/src/web/ ./
RUN npm run build:ci

# Stage 2: fat JAR, with the SPA placed into the Ktor static resources
# Native on the build host: the fat JAR is platform-independent (multi-arch
# releases, ADR-0027); only the runtime stage is per platform.
FROM --platform=$BUILDPLATFORM gradle:9-jdk25-alpine@sha256:bf1f517ebda2ef27d44bb3aeb3d052524a2a11a5ffc3cba532c8b088f889580e AS build

ENV GRADLE_USER_HOME="/workspace/gradle_home"
COPY . /workspace
COPY --from=web /app/dist/web /workspace/pvlogger-frontend/src/main/resources/static

WORKDIR /workspace
# Dependency cache survives between builds (BuildKit, backlog 60).
# sharing=locked: the three JVM images share this cache, and Gradle in two
# parallel builds can have the same PID, so its own lock cannot tell them
# apart ("Owner PID: 47, Our PID: 47"). BuildKit serializes the step instead
# (backlog 64).
RUN --mount=type=cache,target=/workspace/gradle_home/caches,sharing=locked \
    gradle :pvlogger-frontend:buildFatJar

FROM eclipse-temurin:25-jre-ubi10-minimal@sha256:0fcee846110f829abcfb63052f05c0ac3a1df6c7076debcb6b989f6521b0886e

LABEL author="Bruno Ziswiler"
LABEL description="Frontend for PV Logger"
LABEL version="3.15.3"

RUN mkdir -p "/opt/pvlogger/"
COPY --from=build "/workspace/pvlogger-frontend/build/libs/pvlogger-frontend-all.jar" "/opt/pvlogger/frontend.jar"
# A neutral service user; uid 1000 as before (the chart sets its own uid too).
RUN useradd -u 1000 pvlogger
USER pvlogger

# DATA_ACCESSOR_HOST/PORT come from the chart; without them the app uses
# localhost:8083 (application-prod.conf).

ENTRYPOINT [ \
    "java", \
    "-jar", \
    "/opt/pvlogger/frontend.jar", \
    "-config=application-prod.conf" \
]
