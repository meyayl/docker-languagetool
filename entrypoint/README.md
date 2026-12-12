# entrypoint

Static Go binary that replaces the original `entrypoint.sh` shell script as the container entry point for the `meyay/languagetool` Docker image. It requires no shell, no `su-exec`, no `shadow`, and no `xmlstarlet` in the runtime image.

## What it does

On every container start the binary runs the following sequence:

1. **Privilege detection** – checks `os.Getuid()` to decide whether it is running as root or as an unprivileged user.

2. **User/group mapping** (root only)
   - Reads Linux capabilities from `/proc/self/status` (`CAP_CHOWN`, `CAP_DAC_OVERRIDE`, `CAP_SETUID`, `CAP_SETGID`).
   - Detects whether the root filesystem is read-only via `syscall.Statfs`.
     - **Read-write filesystem**: rewrites `/etc/passwd` and `/etc/group` atomically to remap the `languagetool` user/group to the configured `MAP_UID`/`MAP_GID`.
     - **Read-only filesystem**: writes temporary `nss_wrapper` passwd/group files and sets `LD_PRELOAD`, `NSS_WRAPPER_PASSWD`, `NSS_WRAPPER_GROUP` instead.

3. **Ownership fix** (root + `CAP_CHOWN` + `CAP_DAC_OVERRIDE` only) – walks the ngrams directory with `filepath.WalkDir` and `os.Lchown` to ensure volumes are owned by the effective UID/GID before the privilege drop.

4. **Downloads** (ngram models only) – re-invokes itself via `--_internal-run` with `SysProcAttr.Credential` set to the effective UID/GID so downloaded files are owned by the target user from the start.
   - Ngram language models (ZIP archives fetched over HTTPS, verified against the SHA-256 checksum in `downloads.yaml`, then extracted in-place; a download that receives no data for 2 minutes is aborted, but there is no limit on the total duration). A failed download is retried up to 5 times (waits of 5, 15, 45 and 135 seconds) when the cause is a network error, a stall, or a 5xx, 408 or 429 response; every attempt starts from scratch. A download with a wrong checksum is not retried; it is deleted and the container fails to start; an existing leftover archive with a wrong checksum is downloaded again.
   - The fasttext language identification model is shipped with the image at `/opt/fasttext/lid.176.bin` and is never downloaded.
   - Download URLs and checksums come from `/etc/languagetool/downloads.yaml` if that file exists, otherwise from the `downloads.yaml` embedded in the binary. The path is fixed in the code: there is no command line argument or environment variable to change it. The file replaces the embedded configuration completely (no merging) and must be readable by the effective UID. Each language needs a `url` and a lowercase hex `sha256`. Run `/entrypoint gen-downloads > downloads.yaml` to get the built-in configuration as a starting point; it prints only the YAML to stdout and does nothing else. If the file exists but cannot be read or is invalid, the container fails to start instead of silently using the embedded defaults.

5. **LanguageTool configuration** – collects all environment variables whose names start with `langtool_`, strips the prefix, and writes them as `KEY=VALUE` pairs to `/tmp/config.properties`.

6. **Logback patching** – copies the logback config from `LOGBACK_CONFIG` to `/tmp/logback.xml` and sets the `org.languagetool` logger level to `LOG_LEVEL` using `beevik/etree`.

7. **Privilege drop + exec** (root only) – calls `runtime.LockOSThread()`, `syscall.Setgid`, `syscall.Setuid`, then `syscall.Exec` to replace the process with the Java server running as the effective UID/GID.

## Environment variables

| Variable                    | Default                     | Description                                                                                   |
| --------------------------- | --------------------------- | --------------------------------------------------------------------------------------------- |
| `MAP_UID`                   | `783`                       | UID to run the `languagetool` user as                                                         |
| `MAP_GID`                   | `783`                       | GID to run the `languagetool` group as                                                        |
| `DISABLE_FILE_OWNER_FIX`    | `false`                     | Skip the volume ownership walk                                                                |
| `DISABLE_FASTTEXT`          | `false`                     | Disable fasttext                                                                              |
| `download_ngrams_for_langs` | `none`                      | Comma-separated list of languages to download ngram models for (`en`, `de`, `es`, `fr`, `nl`) |
| `langtool_languageModel`    | `/ngrams`                   | Path to the ngram models directory                                                            |
| `langtool_fasttextModel`    | `/opt/fasttext/lid.176.bin` | Path to the fasttext model file                                                               |
| `langtool_fasttextBinary`   | `/usr/bin/fasttext`         | Path to the fasttext binary                                                                   |
| `langtool_*`                | —                           | Any variable prefixed `langtool_` is passed to LanguageTool as a config property              |
| `LOG_LEVEL`                 | `INFO`                      | Logback log level for `org.languagetool`                                                      |
| `LOGBACK_CONFIG`            | `./logback.xml`             | Source logback config file                                                                    |
| `LISTEN_PORT`               | `8081`                      | HTTP port LanguageTool listens on                                                             |
| `CONTAINER_MODE`            | `default`                   | Set to `download-only` to exit after downloads complete                                       |
| `JAVA_OPTS`                 | —                           | Passed verbatim to `java`; overrides `JAVA_GC`/`JAVA_XMS`/`JAVA_XMX`                          |
| `JAVA_GC`                   | `ShenandoahGC`              | GC algorithm (`ShenandoahGC`, `SerialGC`, `ParallelGC`, `ParNewGC`, `G1GC`, `ZGC`)            |
| `JAVA_XMS`                  | `256m`                      | JVM initial heap size                                                                         |
| `JAVA_XMX`                  | `1536m`                     | JVM maximum heap size                                                                         |

## Special invocation

```text
/entrypoint help
```

Runs `java -cp .:languagetool-server.jar org.languagetool.server.HTTPServer --help` and prints the LanguageTool-specific flags (from `--config FILE` up to but not including `--port`).

## Package layout

```text
cmd/entrypoint/main.go   – startup orchestration, privilege drop, Java exec
internal/caps/           – read Linux capabilities from /proc/self/status
internal/config/         – write /tmp/config.properties from langtool_* env vars
internal/download/       – HTTPS download, zip extraction, ngram model handling
  downloads.yaml         – embedded default URL/checksum config (overridable at runtime via /etc/languagetool/downloads.yaml)
internal/log/            – coloured INFO/WARN/ERROR helpers
internal/logback/        – patch logback.xml log level via beevik/etree
internal/mount/          – detect read-only root filesystem via syscall.Statfs
internal/nss/            – write nss_wrapper temp files and set env vars
internal/ownership/      – recursive chown via filepath.WalkDir + os.Lchown
internal/system/         – atomic /etc/passwd and /etc/group modification
```

## Building

The binary is built inside the Docker `go_build` stage — no local Go installation is required:

```dockerfile
FROM golang:1.24-alpine3.23 AS go_build
WORKDIR /src
COPY entrypoint/go.mod ./
COPY entrypoint/cmd/ cmd/
COPY entrypoint/internal/ internal/
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /entrypoint ./cmd/entrypoint
```

To build and test locally (requires Go 1.24+):

```bash
cd entrypoint
go test ./...
go build -o /tmp/entrypoint ./cmd/entrypoint
```
