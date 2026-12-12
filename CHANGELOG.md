# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Image tags follow the pattern `{LanguageTool_version}-{sequential_number}` (e.g. `6.8-3`).

## [6.8-16] - 2026-12-12

### Added

- Ship the fasttext language identification model (`lid.176.bin`, verified by SHA-256) in the image at `/opt/fasttext/lid.176.bin`; fasttext now also works with read-only filesystems and unprivileged containers
- `gen-downloads` entrypoint command that prints the built-in ngram download configuration as a template for a custom `/etc/languagetool/downloads.yaml`

### Changed

- The ngram download configuration is read from `/etc/languagetool/downloads.yaml` when that file exists (mount your own), otherwise the embedded `downloads.yaml` is used; the path is fixed and not configurable via arguments or environment variables
- Ngram downloads are verified against a SHA-256 checksum per language (`downloads.yaml` now holds `url` and `sha256`); a mismatch deletes the file and aborts the start
- Failed ngram downloads are retried up to 5 times with growing waits (5 s, 15 s, 45 s, 135 s) for network errors, stalls and 5xx, 408 and 429 responses; each attempt starts from scratch (no resume), and permanent failures such as 404 or a checksum mismatch are not retried
- Ngram downloads use an HTTP client with connect, TLS and response-header timeouts and abort when no data arrives for 2 minutes (there is no limit on the total duration, so slow connections are fine), and the health check has a 5 second timeout
- The entrypoint no longer downloads the fasttext model, no longer fixes ownership of the fasttext directory, and `langtool_fasttextModel` now defaults to `/opt/fasttext/lid.176.bin`; the `/fasttext` volume is only needed for a custom model
- Upgrade Alpine base image to 3.25.0 (and the Go build stage to `golang:1.27.5-alpine3.25`)
- Bump OpenSSL to 3.5.10-r0
- Bump 7zip to 26.06-r0, libstdc++ to 15.2.0-r9 and gcompat to 1.1.0-r5
- Bump Apache Maven to 3.10.3
- Bump Go to 1.27.5
- Patch logback to 1.6.8 and opennlp-tools to 2.5.13 via pom.xml
- Patch netty to 4.2.22.Final
- Patch org.json (`json`) to 20260814

### Security

- Alpine 3.25.0 / OpenSSL 3.5.10-r0, fixing 14 OpenSSL CVEs in `libcrypto3` and `libssl3`: CVE-2026-84786, CVE-2026-88823, CVE-2026-95691, CVE-2026-95692, CVE-2026-107493, CVE-2026-107494, CVE-2026-107496, CVE-2026-121482 and CVE-2026-124709 (High), CVE-2026-35190, CVE-2026-84785, CVE-2026-88822, CVE-2026-95690 and CVE-2026-120666 (Medium)
- Alpine 3.25.0 BusyBox, fixing CVE-2026-140044 (High) and CVE-2025-60876 (Medium) in `busybox`, `busybox-binsh` and `ssl_client`
- Go 1.27.5 in the entrypoint binary, fixing the standard library advisories GO-2026-6859, GO-2026-7049, GO-2026-7051 and GO-2026-7052
- Patch org.json (`json`) to 20260814, fixing GHSA-ghc9-756g-vrcv (unbounded numeric string in `JSONTokener` causes resource-exhaustion DoS)
- Not yet fixed: BusyBox 1.38.0-r9 in Alpine 3.25.0 is affected by CVE-2026-38753, CVE-2026-38754 and CVE-2026-38755 (High); no fixed Alpine package is available yet
- Not yet fixed: `micrometer-core` 1.7.12 (transitive LanguageTool dependency) is affected by GHSA-g3pr-3p32-fp23 (High); no fixed version is available

## [6.8-15] - 2026-11-09

### Changed

- Upgrade Alpine base image to 3.24.4
- Bump zlib to 1.4-r0
- Bump tzdata to 2026f-r0
- Patch Jackson (jackson-core, jackson-databind) to 2.23.0 via pom.xml
- Patch opentelemetry-api to 1.68.0 via pom.xml
- Patch guava to 33.8.0-jre via pom.xml
- Patch netty to 4.2.20.Final

### Security

- Bump zlib to 1.4-r0, fixing CVE-2026-4738 (Critical, CVSS 9.4)
- Patch netty to 4.2.20.Final, fixing GHSA-m77g-r4c7-3w77, GHSA-rx4g-qxm6-238r and GHSA-qhw9-p586-v948 (out-of-bounds reads in `netty-buffer`), GHSA-cqmg-wc9g-fpj8 (insufficient entropy in `netty-resolver-dns`) and GHSA-6xv6-9mgg-mfvc (mTLS authentication bypass via session resumption in `netty-handler`); no CVE IDs have been assigned yet
- Patch guava to 33.8.0-jre, fixing GHSA-v5x9-67m3-7m56 / CVE-2026-118042 (hash flooding makes `HashBiMap` and `LinkedHashMultimap` construction quadratic, DoS)

## [6.8-14] - 2026-10-28

### Changed

- Upgrade Alpine base image to 3.24.3
- Upgrade Temurin JDK to jdk-21.0.13+9
- Upgrade Go to 1.27.3 for the entrypoint binary
- Patch logback to 1.6.6 via pom.xml
- Patch Jackson (jackson-core, jackson-databind) to 2.22.4 via pom.xml
- Patch lettuce-core to 7.9.0.RELEASE via pom.xml
- Patch mariadb-java-client to 3.5.11 via pom.xml
- Patch guava to 33.7.2-jre via pom.xml
- Patch mybatis to 3.6.0 via pom.xml (bundles ognl 3.4.16 instead of 3.4.2)

### Security

- Upgrade Alpine base image to 3.24.3, fixing CVE-2026-107891 (musl, musl-utils)
- Upgrade Go to 1.27.3 for the entrypoint binary, fixing GO-2026-6809 / CVE-2026-111943 (`crypto/x509` distrust of compromised intermediate certificates)
- Patch guava to 33.7.2-jre, fixing GHSA-xxph-c9ww-hj94 / CVE-2026-102554 (uncontrolled memory allocation when deserializing `CompactHashMap`, `CompactHashSet` and `MapMakerInternalMap`, DoS)
- Patch mybatis to 3.6.0, which bundles the fixed ognl 3.4.16, fixing GHSA-crwc-vw2r-qr6m / CVE-2026-113730 (OGNL stricter-invocation block list bypass)

## [6.8-13] - 2026-10-11

### Changed

- Patch opentelemetry-api to 1.67.0 via pom.xml
- Upgrade Maven (build stage) to 3.10.0
- Bump tzdata to 2026e-r0

### Security

- Upgrade Alpine base image to the latest 3.24.2 digest and bump zlib to 1.3.2-r1, fixing CVE-2026-85091 / GHSA-g5fp-32jq-cfw2 (heap buffer overflow in `gz_vacate`, High)
- Patch netty to 4.2.19.Final, fixing GHSA-jp47-57pp-4qpp (SNI routing bypass in `netty-handler`), GHSA-268p-9r42-7qp4 (improper access control in `netty-handler`) and GHSA-3h79-3wcf-5whr (unbounded resource consumption in `netty-codec-dns`); no CVE IDs have been assigned yet
- Upgrade Go to 1.27.2 for the entrypoint binary, fixing the `net/http` client-side issues CVE-2026-56866 (HTTP/1 client connection desync after CONNECT rejection) and CVE-2026-78660 (HTTP/2 transport accepts malformed framing-related headers), CVE-2026-94440 (memory limit bypass when parsing MIME headers in `net/textproto`) and CVE-2026-97031 (malformed ECH outer extension references in `crypto/tls`)

## [6.8-12] - 2026-10-04

### Changed

- Upgrade OpenSSL to 3.5.9-r0
- Patch logback to 1.6.5 via pom.xml
- Patch lettuce-core to 7.8.0.RELEASE via pom.xml
- Bump entrypoint dependency `github.com/beevik/etree` to 1.8.1
- Group the Alpine base image and Alpine (repology) packages into a single Renovate pull request

### Security

- Patch Jackson (jackson-core, jackson-databind) to 2.22.3 via pom.xml, fixing CVE-2026-91776 / GHSA-wv8q-qhhj-9h54 (jackson-databind retains every unknown raw type ID, High), CVE-2026-91777 / GHSA-cxp5-3px4-pw24 (jackson-databind quadratic forward-reference completion, High), CVE-2026-89425 / GHSA-7hhh-6rmp-j9qf (jackson-core unbounded `StringBuilder` growth in `_reportInvalidToken()`, DoS, High) and CVE-2026-89407 / GHSA-p6pp-m3f8-5c89 (jackson-core ReDoS in `NumberInput.PATTERN_FLOAT`, High)

## [6.8-11] - 2026-09-18

### Changed

- Upgrade Alpine base image to 3.24.2 and bump tzdata to 2026d-r0
- Patch netty to 4.2.18.Final via pom.xml
- Patch opennlp-tools to 2.5.12 via pom.xml
- Patch opentelemetry-api to 1.66.0 via pom.xml
- Bump entrypoint dependency `github.com/beevik/etree` to 1.8.0
- Group Renovate updates for Dockerfile ARG-pinned versions, the Alpine base image tag, and Alpine (repology) packages into a single `Dockerfile packages` pull request

## [6.8-10] - 2026-09-06

### Fixed

- Only write LanguageTool's `languageModel` config key when its target directory actually contains data. Previously it was always set to `/ngrams` even when empty, which causes LanguageTool's HTTP server to silently disable spelling-mistake matches (`MORFOLOGIK_RULE_*`, `GERMAN_SPELLER_RULE`, etc.) for any language without downloaded ngram data, returning `"matches": []` with no error or warning ([#179](https://github.com/meyayl/docker-languagetool/issues/179))

## [6.8-9] - 2026-09-06

### Fixed

- Install `libhunspell` and symlink it to the unversioned `libhunspell.so` name so the native Hunspell/JNA binding `GermanSpellerRule` depends on can actually be loaded, fixing German spelling suggestions crashing with `NoClassDefFoundError` on `linux/arm64` ([#180](https://github.com/meyayl/docker-languagetool/issues/180))

## [6.8-8] - 2026-09-06

### Changed

- Upgrade Go to 1.27.1

### Fixed

- Add the working directory to the Java classpath (`-cp .:languagetool-server.jar`) so custom spelling/word list files (e.g. `spelling_custom.txt`, `prohibit_custom.txt`) bind-mounted into the unpacked LanguageTool resource tree are reliably found ([#177](https://github.com/meyayl/docker-languagetool/issues/177))

## [6.8-7] - 2026-08-29

### Changed

- Upgrade Go to 1.27.0

### Security

- Upgrade OpenSSL to 3.5.8-r0, fixing CVE-2026-14457, CVE-2026-63076, CVE-2026-54874, CVE-2026-63072, CVE-2026-14456, CVE-2026-63075, CVE-2026-18798 (CVSS 7.5 High) and CVE-2026-63074 (CVSS 5.9 Medium)
- Patch jackson-databind to 2.22.2 via pom.xml
- Patch lettuce-core to 7.7.0.RELEASE via pom.xml
- Patch mariadb-java-client to 3.5.10 via pom.xml, fixing CVE-2026-55856, CVE-2026-55857, CVE-2026-55858 (cleartext credential/password disclosure to a MITM, CVSS 5.9 Medium)
- CVE-2026-63073 and CVE-2026-75803 (OpenSSL, both unscored) remain open — no patched Alpine `openssl` package is available yet

## [6.8-6] - 2026-08-16

### Changed

- Upgrade Temurin JDK to jdk-21.0.12+8
- Upgrade Go to 1.26.6
- Bump entrypoint dependency `github.com/beevik/etree` to 1.7.1

### Fixed

- Use a GitHub App installation token for release tag creation, so pushed release tags reliably re-trigger the pipeline
- Simplify the GitHub release title and drop the Docker Hub description sync step

### Security

- Patch logback to 1.6.3 via pom.xml
- Patch jackson-databind to 2.22.1 via pom.xml
- Patch `org.apache.opennlp:opennlp-tools` to 2.5.11 via pom.xml
- Patch `io.opentelemetry:opentelemetry-api` to 1.65.0 via pom.xml
- Upgrade netty.io dependencies to 4.2.17.Final

## [6.8-5] - 2026-07-24

### Changed

- Upgrade base image to Alpine 3.24.1
- Upgrade Go to 1.26.5
- Bump entrypoint dependency `github.com/beevik/etree` to 1.7.0

### Fixed

- Correct `tzdata` pin to 2026c-r0 (2026b-r0 was removed from the alpine_3_24 repository, breaking the build)

### Security

- Upgrade Go to 1.26.5, fixing CVE-2026-39822 (os.Root symlink escape outside the root on Unix) and CVE-2026-42505 (crypto/tls Encrypted Client Hello PSK identity leak in the outer ClientHello, CVSS 5.3 Medium)
- Patch Jackson to 2.18.9 via pom.xml, fixing GHSA-r7wm-3cxj-wff9 (jackson-core `StreamReadConstraints` bypass in the async parser via chunked digit accumulation, CVSS 5.3) and CVE-2026-54515 (jackson-databind case-insensitivity check reopened `@JsonIgnoreProperties`-excluded fields, CVSS 5.3 Medium)
- Patch logback to 1.5.35 via pom.xml, fixing CVE-2025-11226 (arbitrary code execution via conditional logback configuration processing, requires Janino + Spring on the classpath, CVSS v4 5.9 Medium) and CVE-2026-10532 (`HardenedObjectInputStream` Proxy-class deserialization whitelist bypass, CVSS v4 2.9 Low)

## [6.8-4] - 2026-06-11

### Changed

- Upgrade base image to Alpine 3.24.0
- Upgrade 7zip to 26.00
- Upgrade libstdc++ to 15.2.0-r5
- Upgrade fasttext to 0.9.2-r3

### Security

- Upgrade OpenSSL to 3.5.7s
- Patch lettuce 7.6.0.RELEASE via pom.xml
- Upgrade netty.io dependencies to 4.2.15.Final

## [6.8-3] - 2026-06-05

### Changed

- Upgrade Maven to 3.9.16
- Upgrade Go to 1.26.4
- Gate pom.xml CVE patches to LT_VERSION 6.8 only
- Remove direct netty JAR replacements from build

### Security

- Patch opennlp-tools 2.5.9, opentelemetry 1.62.0, lettuce 7.5.2 via pom.xml

## [6.8-2] - 2026-05-16

### Added

- Add `linux/arm64` build support
- Select Java JDK per target architecture
- Cross-compile Go entrypoint per target architecture

### Fixed

- Apply `no-march-native` patch to fasttext build for improved CPU compatibility

## [6.8-1] - 2026-05-15

### Changed

- Replace entrypoint shell script with a statically-linked Go binary to reduce the attack surface through package dependencies

## [6.8-0] - 2026-05-09

### Changed

- Upgrade to LanguageTool 6.8
- Upgrade Java to `jdk-21.0.11+10`
- Upgrade Maven to 3.9.15

### Security

- Upgrade `netty.io` dependencies to 4.2.13.Final

## [6.7-8] - 2026-04-18

### Changed

- Upgrade base image to Alpine 3.23.4

## [6.7-7] - 2026-02-28

### Security

- Fix GHSA-72hv-8253-57qq (High) by upgrading `com.fasterxml.jackson.core` from 2.18.0 to 2.18.6
- Upgrade `netty.io` dependencies from 4.1.127.Final to 4.1.131.Final

## [6.7-6] - 2026-02-18

### Security

- Replace `unzip` with `7zip` to remediate CVE-2008-0888

## [6.7-5] - 2026-02-15

### Fixed

- Correctly apply the LanguageTool 6.7 memory leak fix (supersedes 6.7-4)

## [6.7-4] - 2026-02-15 [YANKED]

### Fixed

- Patch LanguageTool 6.7 memory leak

### Changed

- Upgrade base image to Alpine 3.23.3
- Upgrade Java to `jdk-21.0.10+7`

### Security

- Fix CVE-2026-1225 (Low) by updating `ch.qos.logback` to 1.5.25

## [6.7-3] - 2025-11-25

### Changed

- Refactor CVE upgrade mechanism for Java dependencies: patch `pom.xml` for direct dependencies; replace transitive dependency JARs directly in `/languagetool/libs/` where the parent artifact cannot be upgraded via `pom.xml`

## [6.7-2] - 2025-10-25

### Fixed

- Fix download extraction failure caused by `unzip` in Alpine 3.22.2 (use edge package instead)

### Changed

- Upgrade Java to `21.0.9+10`

### Security

- Fix CVE-2025-11226 (Medium)

## [6.7-1] - 2025-10-10

### Changed

- Upgrade base image to Alpine 3.22.2

## [6.7-0] - 2025-10-09

### Changed

- Upgrade to LanguageTool 6.7

### Security

- Fix CVE-2025-49796 (Critical), CVE-2025-49794 (Critical), CVE-2025-49795 (High), CVE-2025-6021 (High), CVE-2025-6170 (Low)

## [6.6-7] - 2025-10-02

### Security

- Correctly fix CVE-2025-58057 (Medium), superseding the incomplete fix in 6.6-6

## [6.6-6] - 2025-10-02

### Fixed

- Fix use of local variables in entrypoint function `download_and_extract_ngram_language_model` (thanks @walery!)
- Switch image `HEALTHCHECK` to `/v2/healthcheck`

### Security

- Fix CVE-2025-9230 (High), CVE-2025-9231 (Medium), CVE-2025-9232 (Medium)
- Partial fix for CVE-2025-58057 (Medium) — fully remediated in 6.6-7

## [6.6-5] - 2025-08-29

### Changed

- Build LanguageTool from GitHub tags instead of release ZIP files

### Security

- Fix CVE-2008-0888 by using the Alpine edge release of the `unzip` package

## [6.6-4] - 2025-07-18

### Changed

- Upgrade base image to Alpine 3.22.1
- Upgrade Java to `21.0.8+9`

### Security

- Fix CVE-2025-48924 by replacing `org.apache.commons:commons-lang3:3.17.0` with `3.18.0`

## [6.6-3] - 2025-05-23

### Added

- Add `CONTAINER_MODE` environment variable for Kubernetes users who manage ngram model downloads in `initContainers`

## [6.6-2] - 2025-05-18

### Fixed

- Fix JNA error (`Error loading shared library /tmp/jna*.tmp: Operation not permitted`)

### Security

- Fix CVE-2025-32414 and CVE-2025-32415 in Alpine 3.21.3

## [6.6-1] - 2025-04-20

### Fixed

- Fix read-only filesystem compatibility for Synology DSM 6.2 with aufs

### Security

- Replace CVE-affected `logback-core` and `logback-classic` with version 1.5.18

## [6.6-0] - 2025-04-19

### Changed

- Upgrade to LanguageTool 6.6
- **Breaking:** Change default `LISTEN_PORT` from `8010` to `8081`
- Extend sanity checks and log output in entrypoint script
- Upgrade Java to `21.0.7+6`

## [6.5-2] - 2025-02-16

### Changed

- Upgrade base image to Alpine 3.21.3
- Upgrade Java to `21.0.6+7`

## [6.5-1] - 2024-10-30

### Changed

- Refactor entrypoint script
- Upgrade Java to `21.0.5+11`

## [6.5-0] - 2024-09-29

### Changed

- Upgrade to LanguageTool 6.5

## [6.4-4] - 2024-09-14

### Changed

- Upgrade base image to Alpine 3.20.3

## [6.4-3] - 2024-07-31

### Changed

- Upgrade base image to Alpine 3.20.2
- Upgrade Java to `21.0.4+7`

## [6.4-2] - 2024-07-05

### Changed

- Upgrade base image to Alpine 3.20.1
- Upgrade Java to `21.0.3+9`

## [6.4-1] - 2024-05-27

### Changed

- Upgrade base image to Alpine 3.20.0

## [6.4-0] - 2024-04-02

### Changed

- Upgrade to LanguageTool 6.4
- Require `755` (not `777`) permissions for ngrams and fasttext volume mounts

## [6.3a-5] - 2024-03-26

### Changed

- Upgrade Java to `21.0.2+13`
- Document `CAP_CHOWN` capability requirement in `README.md` and compose file

## [6.3a-4] - 2024-02-26

### Fixed

- Fix entrypoint bug that prevented new users from downloading ngram models

## [6.3a-3] - 2024-02-17

### Changed

- Upgrade base image to Alpine 3.19.1
- Replace compiled-from-source fasttext with the Alpine `fasttext` package

## [6.3a-2] - 2024-02-17

### Changed

- Create the `languagetool` user without a home directory
- Update `uid:gid` of the `languagetool` user and group at startup when they differ from the requested mapping

## [6.3a-1] - 2024-02-12

### Changed

- Upgrade base image to Alpine 3.18.6
- Upgrade Java to `17.0.10+7`

## [6.3a-0] - 2023-12-20

### Changed

- Upgrade to LanguageTool 6.3a

## [6.3-1] - 2023-12-03

### Changed

- Upgrade base image to Alpine 3.18.5
- Upgrade Java to `17.0.9+9`

## [6.3-0] - 2023-10-10

### Changed

- Upgrade to LanguageTool 6.3
- Upgrade base image to Alpine 3.18.4
- Upgrade Java to `17.0.8.1+1`

## [6.2-1] - 2023-08-10

### Changed

- Upgrade base image to Alpine 3.18.3
- Upgrade Java to `17.0.8+7`

## [6.2-0] - 2023-07-09

### Changed

- Upgrade to LanguageTool 6.2

## [6.1-4] - 2023-06-30

### Changed

- Upgrade base image to Alpine 3.18.2

## [6.1-3] - 2023-05-19

### Changed

- Upgrade base image to Alpine 3.18.0
- Upgrade Java to `17.0.7+7`

## [6.1-2] - 2023-04-01

### Changed

- Upgrade base image to Alpine 3.17.3

## [6.1-1] - 2023-03-28

### Added

- Add configurable log level via environment variable

## [6.1-0] - 2023-03-28

### Changed

- Upgrade to LanguageTool 6.1

## [6.0-5] - 2023-02-23

### Changed

- Upgrade base image to Alpine 3.17.2

## [6.0-4] - 2023-01-23

### Changed

- Upgrade Java to Eclipse Temurin `17.0.6+10`

## [6.0-3] - 2023-01-15

### Changed

- Upgrade base image to Alpine 3.17.1

## [6.0-2] - 2023-01-01

### Fixed

- Add Alpine package `gcompat` to satisfy `ld-linux-x86-64.so.2` dependency (resolves crash introduced in 6.0-1)

## [6.0-1] - 2022-12-29 [YANKED]

### Changed

- Upgrade to LanguageTool 6.0

> Removed due to a `ClassPath` exception at startup.

## [5.9-7] - 2022-12-07

### Fixed

- Fix health check command

## [5.9-6] - 2022-12-04

### Added

- Add `help` command to display available LanguageTool configuration keys for use with `languagetool_*` environment variables

## [5.9-5] - 2022-12-04

### Added

- Add `tini` as PID 1 to suppress spurious exit code 143
- Print Alpine and Eclipse Temurin version info at container startup

### Changed

- Switch to a stripped-down Eclipse Temurin 17 JRE
- Remove JVM argument `-XX:+UseStringDeduplication` except when using G1GC
- Replace `curl` with `wget`

## [5.9-4] - 2022-11-29

### Changed

- Upgrade base image to Alpine 3.17.0

## [5.9-3] - 2022-11-24

### Added

- Add support for configuring the JVM garbage collector
- Add support for passing custom `JAVA_OPTS`
- Add JVM argument `-XX:+UseStringDeduplication`

### Changed

- Rename `Java_Xm?` environment variables to `JAVA_XM?`

## [5.9-2] - 2022-11-12

### Changed

- Upgrade base image to Alpine 3.16.3

## [5.9-1] - 2022-09-28

### Changed

- Upgrade LanguageTool to 5.9

## [5.8-2] - 2022-09-10

### Added

- Add user mapping support (`MAP_UID`/`MAP_GID`)

## [5.8-1] - 2022-09-10

### Added

- Initial release with Alpine 3.16.2 and LanguageTool 5.8
