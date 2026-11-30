# Native on the build host: the fat JAR is platform-independent (multi-arch
# releases, ADR-0027); only the runtime stage is per platform.
FROM --platform=$BUILDPLATFORM gradle:9-jdk25-alpine@sha256:4f522306f668f6d7ecf9b10dfe3563fbb811bc189d69e4b86cec0c3d318bb221 AS build

ENV GRADLE_USER_HOME="/workspace/gradle_home"
COPY . /workspace

WORKDIR /workspace
# Dependency cache survives between builds (BuildKit, backlog 60).
# sharing=locked: the three JVM images share this cache, and Gradle in two
# parallel builds can have the same PID, so its own lock cannot tell them
# apart ("Owner PID: 47, Our PID: 47"). BuildKit serializes the step instead
# (backlog 64).
RUN --mount=type=cache,target=/workspace/gradle_home/caches,sharing=locked \
    gradle :pvlogger-masterdata-server:clean :pvlogger-masterdata-server:buildFatJar

FROM eclipse-temurin:25-jre-ubi10-minimal@sha256:25d8fbdec171e24e474065a7a42f3e0980559f0ac57f54f5c682d42f3cfa3450

LABEL author="Bruno Ziswiler"
LABEL description="Backend Image for PV Logger"
LABEL version="3.7.1"

RUN mkdir -p "/opt/pvlogger/"
COPY --from=build "/workspace/pvlogger-masterdata-server/build/libs/pvlogger-masterdata-server-all.jar" "/opt/pvlogger/masterdata-server.jar"
COPY "pvlogger-masterdata-server/docker/Sun2000*.csv" "/opt/pvlogger/masterdata/"
# A neutral service user; uid 1000 as before (the chart sets its own uid too).
RUN useradd -u 1000 pvlogger
USER pvlogger

ENTRYPOINT [ \
    "java", \
    "-jar", \
    "/opt/pvlogger/masterdata-server.jar", \
    "-config=application-prod.conf" \
]
