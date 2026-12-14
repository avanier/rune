# rune

**rune** (*R*uckus *Un*leashed *E*xporter) polls a Ruckus Unleashed controller
over its AJAX API and exposes Prometheus metrics.

This is specifically built around the target firmware of **200.15.6.212.27**
because of my undeterred love for EoL'd enterprise gear eBay deals. Other
versions will fail at startup unless `allow_other_versions` is set so you
acknowledge that here be dragons.

<img width="1851" height="1509" alt="image" src="https://github.com/user-attachments/assets/e0790098-5498-40e6-9a04-06df6c6d9b8c" />

## Building for development

```bash
mise install
mise run build
```

See [DEVELOPMENT.md](DEVELOPMENT.md) for pre-commit, quality gates, and release
notes.

## Configuration

Configuration can be provided via a JSON configmap, the `RUNE_*` environment
variables, or CLI flags if you insist. Precedence: **changed flag >
environment > JSON > defaults**.

| Key                    | Env                         | Default                      |
| ---------------------- | --------------------------- | ---------------------------- |
| `listen_address`       | `RUNE_LISTEN_ADDRESS`       | `:8080`                      |
| `target.url`           | `RUNE_TARGET_URL`           | (required)                   |
| `target.username`      | `RUNE_TARGET_USERNAME`      | (required)                   |
| `target.password`      | `RUNE_TARGET_PASSWORD`      | (required)                   |
| `tls_insecure`         | `RUNE_TLS_INSECURE`         | `false`                      |
| `scrape_interval`      | `RUNE_SCRAPE_INTERVAL`      | `5m`                         |
| `scrape_timeout`       | `RUNE_SCRAPE_TIMEOUT`       | `2m`                         |
| `collectors`           | `RUNE_COLLECTORS`           | `system,ap,radio,vap,client` |
| `expected_version`     | `RUNE_EXPECTED_VERSION`     | `200.15.6.212.27`            |
| `allow_other_versions` | `RUNE_ALLOW_OTHER_VERSIONS` | `false`                      |
| `log_level`            | `RUNE_LOG_LEVEL`            | `info`                       |
| `log_format`           | `RUNE_LOG_FORMAT`           | `json`                       |
| `config`               | `RUNE_CONFIG`               | (empty = no file)            |

See [config.example.json](config.example.json).

```bash
export RUNE_TARGET_URL=https://unleashed.example.local
export RUNE_TARGET_USERNAME=admin
export RUNE_TARGET_PASSWORD=secret
./bin/rune # --config /etc/rune/config.json
```

## Helm

The chart under [charts/rune](charts/rune) deploys a single replica with a
ConfigMap for non-secret settings. Create a Secret with Unleashed credentials,
then install:

```bash
kubectl create secret generic rune \
  --from-literal=username=admin \
  --from-literal=password=secret

helm install rune ./charts/rune \
  --set config.url=https://unleashed.example.local \
  --set secret.existingSecret=rune
```

Optional VictoriaMetrics scrape: `--set metrics.vmServiceScrape.enabled=true`.

## Metrics

### Exporter meta (`rune_`)

- `rune_up`
- `rune_scrape_duration_seconds`
- `rune_scrape_errors_total`
- `rune_last_success_timestamp_seconds`
- `rune_build_info{version,revision,goversion}` — constant `1` (Prometheus
  build-info convention)

Plus process metrics (`process_*`, `go_*`).

### Collected (`ruckus_`)

| Collector | Prefix              | Notes                                       |
| --------- | ------------------- | ------------------------------------------- |
| `system`  | `ruckus_system_*`   | Controller uptime, memory, CPU, AP counts   |
| `ap`      | `ruckus_ap_*`       | Per-AP health, LAN bytes, reboots           |
| `radio`   | `ruckus_ap_radio_*` | Per-radio RF (from AP LEVEL=2)              |
| `vap`     | `ruckus_vap_*`      | Per-BSSID / SSID                            |
| `client`  | `ruckus_client_*`   | Per-station; cardinality grows with clients |

You can limit to specific families by using the `collectors` settings. It
implies _enabled_ collectors. For example
`"collectors": ["system","ap","radio"]` or `RUNE_COLLECTORS=system,ap,radio`.

## Endpoints

- `GET /metrics` — Prometheus exposition
- `GET /healthz` — liveness
- `GET /readyz` — ready after the first successful poll
