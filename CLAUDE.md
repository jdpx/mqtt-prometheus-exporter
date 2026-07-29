# CLAUDE.md — working in the `mqtt-prometheus-exporter` repo

A Prometheus exporter that subscribes to homelab IoT MQTT topics (Shelly BLU
sensors, Tado TRVs, generic devices) and exposes unified `jdpx_*` metrics.
Public repo: `github.com/jdpx/mqtt-prometheus-exporter`.

The `README.md` is the user-facing reference for metrics and device types — but
see the config warning below, where it is **out of date**.

## Layout

| Path | What it is |
| --- | --- |
| `cmd/mqtt_exporter/main.go` | Entry point; config via `envconfig`, logging via `logrus` |
| `internal/config/` | Config struct + device-config parsing |
| `internal/mqtt/client.go` | Broker connection, subscriptions, reconnect |
| `internal/transformers/` | Per-device-type payload → metric mapping (`shelly.go`, `tado.go`, `generic.go`) |
| `internal/crypto/shelly.go` | Shelly BLU AES-128-ECB decryption using bind keys |
| `internal/exporter/exporter.go` | Prometheus metrics, caches latest value per device |

Adding a new device type = a new transformer in `internal/transformers/` plus a
`device_type` case; keep the existing metric names and label set.

## Critical rules

1. **⚠️ Every push to `main` cuts a release.**
   `.github/workflows/release.yaml` auto-increments the patch version, pushes the
   tag itself, and publishes to GHCR. **Never tag by hand** — you'll collide with
   CI. Treat any merge to `main` as shipping a version.
2. **⚠️ The README's configuration section is wrong.** It documents
   `DEVICE_CONFIG_PATH` and `SHELLY_BIND_KEYS_PATH` file mounts. The code
   supports **neither** — `internal/config` requires `DEVICE_CONFIG_JSON`, the
   whole device config as *inline JSON* in one env var, and errors out without
   it. That's how production actually runs it. Trust `internal/config/config.go`
   over the README, and fix the README when you next touch config.
3. **`config/devices.json` and `config/shelly_bind_keys.json` are gitignored and
   contain live secrets** (bind keys are the AES keys for the BLU sensors). They
   exist in this working copy. Never commit them, never paste their contents into
   a commit message, PR, or issue. `.example` variants are the committable ones.
4. **Never add a metric label carrying a reading or timestamp.** Labels are fixed
   at `device_name`, `friendly_name`, `device_type`, `location`, `mac_address`;
   MAC addresses are already the high-cardinality bound.
5. **MAC addresses are personal-ish identifiers** for devices in an occupied
   house — keep real ones out of committed fixtures and docs; use the
   `AA:BB:CC:DD:EE:FF` style placeholders the README already uses.

## Build / test

```bash
go mod tidy
go build ./cmd/mqtt_exporter
go test ./...
LOG_LEVEL=debug ./mqtt_exporter   # needs DEVICE_CONFIG_JSON + broker env
```

**There are currently zero test files in this repo**, so `go test ./...` passes
trivially and proves nothing. Don't read a green run as coverage. The
transformers and `internal/crypto` are pure functions over byte payloads and are
the obvious place to add real table-driven tests — worth doing when you change
them. CI lints with `golangci-lint` on the release workflow.

## Repo warts

- **A 13 MB compiled `mqtt_exporter` binary is committed at the repo root.** It's
  tracked, stale (Sep 2025), and shouldn't be there. Don't rebuild over it and
  commit the result. Removing it plus adding it to `.gitignore` is a reasonable
  tidy-up, but it's a `main` push, so it cuts a release — ask first.
- `config/devices.json copy.example` — stray filename with a space in it,
  presumably a duplicate of the intended example file.

## Deployment

Deployed by the homelab repo, not from here: `~/code/jdpx-local`, in
`ansible/host_vars/docker.yml` under `host_docker_config.images` — running on the
`docker` LXC, port `9000:9000`. The device list is assembled there from the
`mqtt_devices` var and injected as `DEVICE_CONFIG_JSON`; broker credentials come
from vault. **That host_vars file is the source of truth for the live device
list**, not the local `config/` directory.

**Naming trap:** the GitHub repo is hyphenated but the published image is
underscored — `ghcr.io/jdpx/mqtt_prometheus_exporter`. The tag there is **pinned
deliberately** (was floating on `:latest`); bump it explicitly after a release.
