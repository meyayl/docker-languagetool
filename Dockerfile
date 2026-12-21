ARG IMAGE_VERSION="6.8-16"
ARG IMAGE_CREATED="2026-12-12"
# renovate: datasource=github-tags depName=languagetool-org/languagetool versioning=loose
ARG LT_VERSION="6.8"
# renovate: datasource=github-releases depName=adoptium/temurin21-binaries versioning=regex:^jdk-(?<major>\d+)\.(?<minor>\d+)\.(?<patch>\d+)\+(?<build>\d+)$
ARG JAVA_VERSION="jdk-21.0.13+9"
# renovate: datasource=github-releases depName=apache/maven versioning=semver extractVersion=^maven-(?<version>.*)$
ARG MAVEN_VERSION="3.10.3"
# renovate: datasource=docker depName=golang versioning=docker
ARG GO_VERSION="1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa"
FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS base

FROM base AS java_base

ENV LANG=en_US.UTF-8 \
    LANGUAGE=en_US:en \
    LC_ALL=en_US.UTF-8

# renovate: datasource=repology depName=alpine_3_25/libretls versioning=loose
ARG LIBRETLS_VERSION="3.8.1-r0"
# renovate: datasource=repology depName=alpine_3_25/musl-locales versioning=loose
ARG MUSL_LOCALES_VERSION="0.1.0-r1"
# renovate: datasource=repology depName=alpine_3_25/musl-locales-lang versioning=loose
ARG MUSL_LOCALES_LANG_VERSION="0.1.0-r1"
# renovate: datasource=repology depName=alpine_3_25/tzdata versioning=loose
ARG TZDATA_VERSION="2026f-r0"
# renovate: datasource=repology depName=alpine_3_25/zlib versioning=loose
ARG ZLIB_VERSION="1.4-r0"
# renovate: datasource=repology depName=alpine_3_25/openssl versioning=loose
ARG OPENSSL_VERSION="3.5.10-r0"

RUN set -eux; \
    apk add --upgrade --no-cache \
     libretls="${LIBRETLS_VERSION}" \
     musl-locales="${MUSL_LOCALES_VERSION}" \
     musl-locales-lang="${MUSL_LOCALES_LANG_VERSION}" \
     tzdata="${TZDATA_VERSION}" \
     zlib="${ZLIB_VERSION}"; \
    rm -rf /var/cache/apk/*

FROM java_base AS prepare
SHELL ["/bin/sh", "-o", "pipefail", "-c"]

ARG LT_VERSION
ARG JAVA_VERSION
ARG MAVEN_VERSION

ENV JAVA_HOME=/opt/java/openjdk \
    JAVA_VERSION=${JAVA_VERSION}

# renovate: datasource=repology depName=alpine_3_25/7zip versioning=loose
ARG SEVEN_ZIP_VERSION="26.06-r0"

RUN set -eux; \
    apk add --no-cache binutils 7zip="${SEVEN_ZIP_VERSION}"; \
    rm -rf /var/cache/apk/*

ARG TARGETARCH
# hadolint ignore=SC3060,DL4006,SC2086
RUN set -eux; \
    RELEASE_PATH="${JAVA_VERSION/+/%2B}"; \
    RELEASE_TYPE="${JAVA_VERSION%-*}"; \
    RELEASE_NUMBER="${JAVA_VERSION#*-}"; \
    RELEASE_NUMBER="${RELEASE_NUMBER/+/_}"; \
    case "${TARGETARCH}" in \
        amd64) JAVA_ARCH="x64" ;; \
        arm64) JAVA_ARCH="aarch64" ;; \
        *) echo "Unsupported architecture: ${TARGETARCH}"; exit 1 ;; \
    esac; \
    URL="https://github.com/adoptium/temurin21-binaries/releases/download/${RELEASE_PATH}/OpenJDK21U-${RELEASE_TYPE}_${JAVA_ARCH}_alpine-linux_hotspot_${RELEASE_NUMBER}.tar.gz"; \
    CHKSUM=$(wget --quiet -O -  "${URL}.sha256.txt" | cut -d' ' -f1); \
    wget -O /tmp/openjdk.tar.gz ${URL}; \
    echo "${CHKSUM} */tmp/openjdk.tar.gz" | sha256sum -c -; \
    mkdir -p "${JAVA_HOME}"; \
    tar --extract \
        --file /tmp/openjdk.tar.gz \
        --directory "${JAVA_HOME}" \
        --strip-components 1 \
        --no-same-owner; \
    rm /tmp/openjdk.tar.gz;

# hadolint ignore=DL4006,SC2086
RUN set -eux; \
    URL="https://archive.apache.org/dist/maven/maven-${MAVEN_VERSION%%.*}/${MAVEN_VERSION}/binaries/apache-maven-${MAVEN_VERSION}-bin.tar.gz"; \
    CHKSUM=$(wget --quiet -O - "${URL}.sha512"); \
    MAVEN_HOME=/opt/maven; \
    wget -O /tmp/maven.tar.gz ${URL}; \
    echo "${CHKSUM} */tmp/maven.tar.gz" | sha512sum -c -; \
    mkdir -p "${MAVEN_HOME}"; \
    tar --extract \
        --file /tmp/maven.tar.gz \
        --directory "${MAVEN_HOME}" \
        --strip-components 1 \
        --no-same-owner; \
    rm /tmp/maven.tar.gz;

COPY patches/ /patches/

# renovate: datasource=maven depName=ch.qos.logback:logback-classic versioning=maven
ARG LOGBACK_VERSION="1.6.10"
# renovate: datasource=maven depName=com.fasterxml.jackson.core:jackson-databind versioning=maven
ARG JACKSON_VERSION="2.23.1"
# renovate: datasource=maven depName=org.apache.opennlp:opennlp-tools versioning=maven
ARG OPENNLP_VERSION="2.5.14"
# renovate: datasource=maven depName=io.opentelemetry:opentelemetry-api versioning=maven
ARG OPENTELEMETRY_VERSION="1.69.1"
# renovate: datasource=maven depName=io.lettuce:lettuce-core versioning=maven
ARG LETTUCE_VERSION="7.9.0.RELEASE"
# renovate: datasource=maven depName=io.netty:netty-handler versioning=maven
ARG NETTY_VERSION="4.2.22.Final"
# renovate: datasource=maven depName=org.mariadb.jdbc:mariadb-java-client versioning=maven
ARG MARIADB_JDBC_VERSION="3.5.11"
# renovate: datasource=maven depName=com.google.guava:guava versioning=maven
ARG GUAVA_VERSION="33.8.0-jre"
# renovate: datasource=maven depName=org.mybatis:mybatis versioning=maven
ARG MYBATIS_VERSION="3.6.0"
# renovate: datasource=maven depName=org.json:json versioning=maven
ARG JSON_VERSION="20260814"

# hadolint ignore=SC2086,DL3003
RUN set -eux; \
    apk add --upgrade --no-cache git xmlstarlet; \
    rm -rf /var/cache/apk/*; \
    git clone --depth 1 -b v${LT_VERSION} https://github.com/languagetool-org/languagetool.git /tmp/languagetool; \
    cd /tmp/languagetool; \
    if [ "${LT_VERSION}" == "6.7" ]; then \
        git apply --stat /patches/lt6_7_memory_leak_fix.patch; \
        git apply --check /patches/lt6_7_memory_leak_fix.patch; \
        git apply /patches/lt6_7_memory_leak_fix.patch; \
    fi ; \
    patch_property() { \
      local _xpath=${1}; \
      local _value=${2}; \
      xml edit --inplace --update "${_xpath}" --value "${_value}" /tmp/languagetool/pom.xml; \
    }; \
    if [ "${LT_VERSION}" == "6.8" ]; then \
        patch_property "//*[name()='ch.qos.logback.version']" "${LOGBACK_VERSION}"; \
        patch_property "//*[name()='jackson.version']" "${JACKSON_VERSION}"; \
        patch_property "//*[name()='org.apache.opennlp.opennlp-tools.version']" "${OPENNLP_VERSION}"; \
        patch_property "//*[name()='io.opentelemetry.version']" "${OPENTELEMETRY_VERSION}"; \
        patch_property "//*[name()='io.lettuce.version']" "${LETTUCE_VERSION}"; \
        patch_property "//*[name()='org.mariadb.jdbc.version']" "${MARIADB_JDBC_VERSION}"; \
        patch_property "//*[name()='guava.version']" "${GUAVA_VERSION}"; \
        patch_property "//*[name()='org.mybatis.version']" "${MYBATIS_VERSION}"; \
    fi ; \
    /opt/maven/bin/mvn  \
      --file /tmp/languagetool/pom.xml \
      --projects languagetool-standalone \
      --also-make package \
      -Dmaven.test.skip=true \
      --threads 2C \
      --quiet; \
    7z x "/tmp/languagetool/languagetool-standalone/target/LanguageTool-${LT_VERSION}.zip" -o"/" -bb1 -bso1 -bse1 -bsp1 -y; \
    mv /LanguageTool-*/ "/languagetool"; \
	cd "/languagetool"; \
    ${JAVA_HOME}/bin/jar xf languagetool-server.jar logback.xml; \
    rm -r "/tmp/languagetool"; \
    update_maven_dependency() { \
      local _URL=${1}; \
      local _FILENAME=${_URL##*/}; \
      local _FILENAME=${_FILENAME%\-*}.jar; \
      wget "${_URL}" -O /languagetool/libs/${_FILENAME}; \
    }; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-buffer/${NETTY_VERSION}/netty-buffer-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-codec-dns/${NETTY_VERSION}/netty-codec-dns-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-codec/${NETTY_VERSION}/netty-codec-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-common/${NETTY_VERSION}/netty-common-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-handler/${NETTY_VERSION}/netty-handler-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-resolver-dns/${NETTY_VERSION}/netty-resolver-dns-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-resolver/${NETTY_VERSION}/netty-resolver-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-transport-native-unix-common/${NETTY_VERSION}/netty-transport-native-unix-common-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/io/netty/netty-transport/${NETTY_VERSION}/netty-transport-${NETTY_VERSION}.jar; \
    update_maven_dependency https://repo1.maven.org/maven2/org/json/json/${JSON_VERSION}/json-${JSON_VERSION}.jar; \
    echo "patches applied"

RUN set -eux; \
    LT_DEPS=$("${JAVA_HOME}/bin/jdeps" \
        --print-module-deps \
        --ignore-missing-deps \
        --recursive \
        --multi-release 21 \
        --class-path="/languagetool/libs/*" \
        --module-path="/languagetool/libs/*" \
        /languagetool/languagetool-server.jar); \
    "${JAVA_HOME}/bin/jlink" \
        --add-modules "${LT_DEPS}" \
        --strip-debug \
        --no-man-pages \
        --no-header-files \
        --output /opt/java/customjre

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS go_build
ARG TARGETARCH
WORKDIR /src
COPY entrypoint/go.mod ./
COPY entrypoint/cmd/ cmd/
COPY entrypoint/internal/ internal/
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o /entrypoint ./cmd/entrypoint

FROM java_base AS fasttext_model
# busybox ash supports pipefail; hadolint (DL4006) only accepts it when named explicitly
SHELL ["/bin/ash", "-o", "pipefail", "-c"]

# The fasttext language identification model is shipped with the image (CC BY-SA 3.0, Facebook AI Research).
# Pinned by checksum; to update, change both the URL and the checksum.
ARG FASTTEXT_MODEL_URL="https://dl.fbaipublicfiles.com/fasttext/supervised-models/lid.176.bin"
ARG FASTTEXT_MODEL_SHA256="7e69ec5451bc261cc7844e49e4792a85d7f09c06789ec800fc4a44aec362764e"

RUN set -eux; \
    mkdir -p /opt/fasttext; \
    wget -q -O /opt/fasttext/lid.176.bin "${FASTTEXT_MODEL_URL}"; \
    echo "${FASTTEXT_MODEL_SHA256}  /opt/fasttext/lid.176.bin" | sha256sum -c -; \
    chmod 0444 /opt/fasttext/lid.176.bin

FROM java_base

# renovate: datasource=repology depName=alpine_3_25/libstdc++ versioning=loose
ARG LIBSTDCPP_VERSION="15.2.0-r9"
# renovate: datasource=repology depName=alpine_3_25/gcompat versioning=loose
ARG GCOMPAT_VERSION="1.1.0-r5"
# renovate: datasource=repology depName=alpine_3_25/tini versioning=loose
ARG TINI_VERSION="0.19.0-r3"
# renovate: datasource=repology depName=alpine_3_25/fasttext versioning=loose
ARG FASTTEXT_VERSION="0.9.2-r3"
# renovate: datasource=repology depName=alpine_3_25/nss_wrapper versioning=loose
ARG NSS_WRAPPER_VERSION="1.1.12-r1"
# renovate: datasource=repology depName=alpine_3_25/libhunspell versioning=loose
ARG LIBHUNSPELL_VERSION="1.7.3-r0"

RUN set -eux; \
    apk add --no-cache \
      libstdc++="${LIBSTDCPP_VERSION}" \
      gcompat="${GCOMPAT_VERSION}" \
      tini="${TINI_VERSION}" \
      fasttext="${FASTTEXT_VERSION}" \
      nss_wrapper="${NSS_WRAPPER_VERSION}" \
      libhunspell="${LIBHUNSPELL_VERSION}"; \
    ln -sf "$(basename "$(ls /usr/lib/libhunspell-*.so.0)")" /usr/lib/libhunspell.so; \
    rm -f /var/cache/apk/*

RUN set -eux; \
    addgroup -g 783 languagetool; \
    adduser -u 783 -S -D -G languagetool -H languagetool; \
    mkdir -p /ngrams /fasttext

COPY --from=prepare /languagetool/ /languagetool
COPY --from=prepare /opt/java/customjre/ /opt/java/customjre
COPY --from=go_build /entrypoint /entrypoint
COPY --from=fasttext_model /opt/fasttext/ /opt/fasttext/

ENV JAVA_HOME=/opt/java/customjre \
    langtool_languageModel=/ngrams \
    langtool_fasttextBinary=/usr/bin/fasttext \
    langtool_fasttextModel=/opt/fasttext/lid.176.bin \
    download_ngrams_for_langs=none \
    MAP_UID=783 \
    MAP_GID=783 \
    LOG_LEVEL=INFO \
    LOGBACK_CONFIG=./logback.xml \
    DISABLE_FILE_OWNER_FIX=false \
    DISABLE_FASTTEXT=false \
    LISTEN_PORT=8081 \
    CONTAINER_MODE=default

ENV PATH=${JAVA_HOME}/bin:${PATH}

WORKDIR /languagetool

HEALTHCHECK --interval=30s --timeout=10s --start-period=10s \
  CMD ["/entrypoint", "healthcheck"]

EXPOSE ${LISTEN_PORT}

# The entrypoint binary performs the privilege drop at runtime via syscall.Setuid/Setgid.
# A static USER instruction would break the privileged startup mode needed for ownership fixes.
# trivy:ignore:AVD-DS-0002
#checkov:skip=CKV_DOCKER_3:privilege drop is handled by the entrypoint binary at runtime
ENTRYPOINT ["/sbin/tini", "-g", "-e", "143", "--", "/entrypoint"]

ARG IMAGE_VERSION
ARG IMAGE_CREATED

LABEL org.opencontainers.image.title="meyay/languagetool"
LABEL org.opencontainers.image.description="Minimal Docker Image for LanguageTool with fasttext support and automatic ngrams download"
LABEL org.opencontainers.image.version="${IMAGE_VERSION}"
LABEL org.opencontainers.image.created="${IMAGE_CREATED}"
LABEL org.opencontainers.image.licenses="LGPL-2.1"
LABEL org.opencontainers.image.documentation="https://github.com/meyayl/docker-languagetool"
LABEL org.opencontainers.image.source="https://github.com/meyayl/docker-languagetool"
LABEL org.opencontainers.image.url="https://github.com/languagetool-org/languagetool"
