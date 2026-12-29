# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.0.1] - 2026-12-29

### Fixed

- Client metrics (`tailscaled_*`) are scraped again. Since 1.3.3 every scrape
  failed with `forbidden_target`, because `tailscaled` redirects requests made to
  a device name and the exporter refuses redirects. Devices from the Tailscale
  API are now addressed by their Tailscale IP. A static `TARGET_DEVICES` list
  without API credentials has no addresses, so list Tailscale IPv4 addresses
  there.

## [2.0.0] - 2026-12-29

### Security

- `golang.org/x/net` 0.62.0 -> 0.64.0, which fixes CVE-2026-97044 /
  GO-2026-7051 (excessive CPU use when converting long Unicode hostnames) and
  CVE-2026-97047 / GO-2026-7052 (excessive CPU use in `ReverseProxy` with many
  trailers). The module comes in transitively via `tailscale.com`.
- Go toolchain 1.27.3 -> 1.27.5, which includes security fixes to `net/http`,
  `encoding/json`, `mime/multipart` and other standard library packages.
  `go.mod` requires 1.27.5, so the release binary is built with these fixes.
- `golang.org/x/crypto` 0.58.0 -> 0.60.0. Version 0.59.0 clears GO-2026-5932,
  the advisory for the unmaintained `openpgp` package.

### Added

- `SCRAPE_TAG` (Helm: `config.scrapeTag`) accepts several comma-separated tags.
  A device is scraped when it carries at least one of them; a single value works
  as before. A value with only spaces or commas now falls back to `exporter`.
  Before, a blank value turned the filter off and scraped every device.

### Changed

- `tailscale.com` 1.104.5 -> 1.106.8, `golang.org/x/oauth2` 0.37.0 -> 0.38.0,
  plus transitive `golang.org/x` updates.
- Release image builder stage `alpine` 3.24 -> 3.25, refreshed
  `golang:1.27-alpine` digest, golangci-lint 2.15.0 -> 2.16.0, air 1.67.4 ->
  1.68.0.
- Local observability stack: `prom/prometheus` 3.16.0 -> 3.17.0, refreshed
  `grafana/grafana:13.0` digest.

### Removed

Remove queries, alerts and dashboard panels that use the metrics marked as
breaking before you upgrade.

- **Breaking:** `tsmetrics_performance_*` metrics. The performance monitor was
  never started in production, so its registered gauges reported `0`. Use the
  Go collector's `go_goroutines` and `go_memstats_*` metrics instead.
- **Breaking:** `tsmetrics_memory_usage_bytes` and
  `tsmetrics_goroutines_total`. Nothing ever set them, so every scrape
  reported `0`. Use the Go collector's `go_memstats_heap_alloc_bytes` and
  `go_goroutines` instead.
- **Breaking:** `tsmetrics_cache_hit_ratio`, `tsmetrics_cache_size_devices`,
  `tsmetrics_api_calls_saved_total` and
  `tsmetrics_cache_operation_duration_seconds`, together with the unused device
  cache behind them. The exporter never built a cache, so the gauges reported
  `0` and the counter and histogram never moved. There is no replacement. The
  "Cache Efficiency" and "API Optimization" panels are gone from the bundled
  Grafana dashboard.
- `tsmetrics_retry_attempts_total` and `tsmetrics_api_call_duration_seconds`.
  Both were registered but never recorded a value, so they never exported a
  series.

### Fixed

- Metrics for devices removed from discovery, including client metrics,
  `tsmetrics_device_errors_total` and the device's
  `tsmetrics_scrape_errors_total{error_type="client_fetch_failed"}` series, are
  now deleted in the same cleanup pass.
- Removing or renaming a device now deletes only its own
  `tsmetrics_scrape_errors_total{error_type="client_fetch_failed"}` series.
  Before, a device named like the collector target (`tailscale`) also took the
  `fetch_failed` and `client_scrape_failed` series with it, and a renamed device
  kept the series under its old name. The series stays when another device
  carries the same name.
- A failed Tailscale API discovery no longer counts as "no devices", so it keeps
  the last cycle's device series instead of deleting them all.
- The Helm ServiceMonitor now sends `METRICS_TOKEN` as a Bearer token when
  `tailscale.metricsToken` is set. Before, enabling the token together with
  `serviceMonitor.enabled` made every Prometheus scrape fail with `401`. For
  the ExternalSecret path the new value `serviceMonitor.bearerTokenAuth`
  opts in. The README documents the equivalent Kustomize overlay patch.
- The NetworkPolicy in the Kustomize base and the Helm chart default now
  selects the monitoring namespace via `kubernetes.io/metadata.name`. Before,
  it matched on a `name` label that Kubernetes does not set, so the Kustomize
  base locked Prometheus out as soon as the CNI enforced NetworkPolicies. The
  `ingress` namespace selector is removed. If you labeled a namespace with a
  different name `name=monitoring` or `name=ingress` to let it scrape, allow
  that namespace via `networkPolicy.ingress` (Helm) or an overlay patch
  (Kustomize, example in the README).
- Device series no longer linger with old label values when a device changes
  in place. Before, a client update, OS change, rename, new owner, removed
  route or dropped connectivity data left the old `tailscale_device_*` series
  at their last value until the exporter restarted, so `tailscale_device_info`
  counted updated devices twice. A rename now also drops the device's old-name
  `tailscaled_*` and `tsmetrics_device_errors_total` series once the new-name
  client series are written. `tsmetrics_scrape_errors_total`, keyed by target
  name rather than device ID, is not affected.
- The README and `AGENTS.md` document `TARGET_DEVICES` instead of the
  deprecated `TEST_DEVICES`, explain that mock mode needs an empty
  `TAILNET_NAME`, and no longer describe wildcard matching, `DEVICE_TAGS`
  or `EXCLUDE_DEVICES`, which tsmetrics never supported.
- The Helm chart now applies `resources`, `livenessProbe`, `readinessProbe`,
  `startupProbe`, `securityContext`, `podSecurityContext`, `imagePullSecrets`,
  `podAnnotations` and `image.pullPolicy`. Before, the Deployment hardcoded or
  ignored them, so overrides had no effect. The new defaults match the values
  the template used before. If your values file is a copy of the old chart
  defaults, remove the `livenessProbe`/`readinessProbe` blocks on `/health`
  (it fails while the Tailscale API is unreachable, so the pod would restart
  in a loop) and `image.pullPolicy: IfNotPresent`, or update them, because
  they now take effect. The unused `autoscaling` and `externalSecret.keys`
  values are removed, and the README example uses `storage` instead of the
  non-existent `persistence` key.
- The Kustomize production and development overlays no longer override the
  liveness and readiness probes. Their patches pointed both probes at port
  `8080`, while the container listens on `9100`, so the probes failed and the
  pod never became ready. The overlays now inherit the base probes on the
  named `http` port.
- The Kustomize development overlay no longer disables the service account
  token. With `TSNET_STATE_SECRET` inherited from the base, the `kube:` state
  store could not authenticate, and the pod crash-looped after the retry
  budget ran out.
- The NetworkPolicy in the Kustomize base and the Helm chart default now allows
  egress to TCP `6443`. On clusters whose API server listens there (kubeadm,
  k3s), the `kube:` state store timed out under an enforcing CNI.
- The Kustomize development overlay deploys into its own namespace
  `tsmetrics-dev` instead of `default`, so the Role's unscoped Secret `create`
  stays out of a shared namespace. Create `tsmetrics-secrets` in
  `tsmetrics-dev` and remove the old resources from `default`.
- The ServiceMonitor of the Kustomize production overlay now lands in the
  `tsmetrics` namespace. Before, it had no namespace and ended up in the one of
  the current `kubectl` context, so the Prometheus Operator never matched the
  service.
- The production image contains `/tmp/tsnet-tsmetrics`, owned by the nonroot
  user. Before, a fresh named volume mounted there belonged to root, and tsnet
  could not write its state.

## [1.3.3] - 2026-11-06

### Security

- The client-metrics scraper no longer follows redirects, and both the
  standard and the tsnet client check the resolved IP at connect time. Before,
  a tailnet device could redirect the scraper to loopback,
  `169.254.169.254` or any internal host, and DNS names resolving into blocked
  ranges were not checked. The blocklist now also covers `::`, AWS IPv6
  metadata, zoned IPv6 link-local addresses (`fe80::1%eth0`) and IPv4 embedded
  in IPv6 (NAT64, IPv4-compatible). Rejected targets are counted as
  `error_type="forbidden_target"` and not retried.
- `golang.org/x/net` 0.60.0 -> 0.62.0, which fixes CVE-2026-78661 /
  GO-2026-6860 (quadratic complexity when coalescing HTML text nodes) and
  CVE-2026-97045 / GO-2026-6866 (namespace transitions when rendering raw
  text in HTML). The module comes in transitively via `tailscale.com`.
- `klauspost/compress` 1.20.1 -> 1.20.2, which fixes CVE-2026-116591 /
  GHSA-fpmh-frq8-7rj8 / GO-2026-6865: zstd `DecodeAll` could panic on
  specially crafted two-block frames.
- Go toolchain 1.27.2 -> 1.27.3, which includes security fixes to the
  `crypto/x509` package. The release binary is built with this toolchain.

### Changed

- `tailscale.com` 1.104.1 -> 1.104.5, `golang.org/x/crypto` 0.57.0 -> 0.58.0,
  plus transitive `golang.org/x` updates.
- Refreshed `golang:1.27-alpine` and `alpine:3.24` digests, golangci-lint
  2.14.0 -> 2.15.0.
- Local observability stack: `prom/prometheus` 3.15.0 -> 3.16.0, refreshed
  `grafana/grafana:13.0` digest.
- Helm install instructions point to
  `oci://ghcr.io/sbaerlocher/chart/tsmetrics`.

### Removed

- Unused `InputValidator.ValidateURL`. Its blocklist (RFC1918, CGNAT
  `100.64.0.0/10`) contradicted the device-metrics scraper, which intentionally
  allows those ranges; the scraper's SSRF guard is `validateDeviceMetricsURL`.

### Fixed

- `SCRAPE_INTERVAL` is now read: it sets the background scrape interval
  (default `30s`, range `5s` to `24h`, plain seconds accepted), the scrape
  cycle timeout follows as twice the interval with a 60s floor, and an invalid
  value fails startup.
  Before, the variable was documented and set by the Helm chart and Kustomize
  base but had no effect.
- Removed the `REQUIRE_EXPORTER_TAG` variable from the documentation; it was
  never read. `SCRAPE_TAG` (default `exporter`) selects the scrape targets.
- Standalone mode ignored `CLIENT_METRICS_TIMEOUT` and `MAX_CONCURRENT_SCRAPES`
  for client scrapes (no request timeout), and each scrape cycle built a new
  HTTP client, so keep-alive connections were never reused and leaked.
- Dev environment: dde worktree checkouts run in parallel with the main
  checkout (Traefik routers are named after their host), and the bind mount
  stays owned by the host user, so host git and lefthook no longer fail with
  `EACCES` on root-owned `bin/`, `tmp/` and `.git` files.

## [1.3.2] - 2026-10-13

### Security

- `golang.org/x/net` 0.57.0 -> 0.60.0, which fixes five HTTP/2 and HTTP
  issues: CVE-2026-78659 / GO-2026-6603, CVE-2026-78660 / GO-2026-6610,
  CVE-2026-78669 / GO-2026-6611, CVE-2026-78663 / GO-2026-6612 and
  CVE-2026-97032 / GO-2026-6617, covering unbounded `Request.Trailer`
  memory, malformed framing headers forwarded to HTTP/1 clients,
  SETTINGS-frame CPU exhaustion, double flow-control refunds and a concurrent
  HPACK encoder crash.
- `golang.org/x/crypto` 0.55.0 -> 0.57.0, which fixes CVE-2026-78662 /
  GO-2026-6354 and CVE-2026-56855 / GO-2026-6355: a malicious peer could
  deadlock an `x/crypto/ssh` connection via channel messages before or after
  the channel was established. Both modules come in transitively via
  `tailscale.com`; `govulncheck` reports no vulnerabilities for the binary.

### Changed

- `tailscale.com` 1.102.3 -> 1.104.1, `prometheus/client_golang` 1.24.1 ->
  1.25.0, `golang.org/x/oauth2` 0.36.0 -> 0.37.0, `golang.org/x/time` 0.15.0
  -> 0.16.0, plus transitive updates.
- Go toolchain 1.27.0 -> 1.27.2; refreshed `golang:1.27-alpine` and
  `alpine:3.24` digests, golangci-lint 2.13.2 -> 2.14.0.
- Local observability stack: `prom/prometheus` 3.14.0 -> 3.15.0, refreshed
  `grafana/grafana:13.0` digest.

### Fixed

- Go CI lint no longer fails on Go 1.27.2. `staticcheck` 2026.2.1 could not
  decode the new export data format (`export data version 5 is greater than
  maximum supported version 4`); the reusable workflows are now pinned to
  `sbaerlocher/.github@2026-10-13`, which ships `staticcheck` 2026.2.2.

## [1.3.1] - 2026-08-31

### Security

- `golang.org/x/crypto` 0.54.0 -> 0.55.0, which fixes CVE-2026-56854 /
  GO-2026-6303: in `x/crypto/ssh` the `source-address` critical option was only
  enforced for the public-key callback paths, so a restriction set by the
  password, keyboard-interactive, no-client-auth or GSSAPI callbacks was
  silently ignored. tsmetrics pulls the module in transitively via
  `tailscale.com` and does not call the affected paths -- `govulncheck` reports
  0 vulnerabilities for the binary -- so this hardens the dependency rather than
  closing a reachable hole in the exporter.

### Changed

- `tailscale.com` 1.102.1 -> 1.102.3, `prometheus/client_model` 0.6.2 -> 0.6.3,
  `golang.org/x/text` 0.40.0 -> 0.41.0, `google.golang.org/protobuf` 1.36.11 ->
  1.36.12.
- Go toolchain 1.26.5 -> 1.27.0; dev image `golang:1.26-alpine` ->
  `golang:1.27-alpine`, plus Air and golangci-lint pins.

### Fixed

- Release workflow no longer passes `pre-build-commands:` to
  `release-go.yml`. The input was removed upstream in `sbaerlocher/.github`,
  and since GitHub validates reusable-workflow inputs before dispatch, the
  first v1.3.1 tag push failed with `startup_failure` — no job ran and no log
  was produced. The input existed only to install syft for the `sboms:`
  section in `.goreleaser.yaml`; `release-go.yml@2026-08-31` now installs syft
  itself, so the workaround is dropped rather than replaced.

- CI now pins Go 1.27 in the `pull-request`, `tag` and `nightly-security`
  workflows. Renovate raised `go.mod` to 1.27.0 while the reusable-workflow
  calls still passed `go-version: "1.26"`, and with `GOTOOLCHAIN=local` every
  Go job failed on `go.mod requires go >= 1.27.0 (running go 1.26.7)`. The
  custom manager in `renovate.json` matched only shell-style `*_VERSION=` pins,
  so the annotated `go-version:` keys were invisible to Renovate and drifted
  behind the module on each Go minor; it now also matches annotated
  `*-version:` YAML keys, and `nightly-security.yml` got the marker comment it
  was missing.

## [1.3.0] - 2026-08-04

### Added

- `deploy/observability/alerts.yml`: 8 Prometheus alerting rules over the
  exporter's own health (down, stale scrape, scrape errors) and the tailnet
  (device offline, machine-key expiry, high DERP latency, tailnet-lock error,
  health messages), wired via `rule_files` in `prometheus.yml`.
- Releases ship a syft SPDX SBOM per archive as a release asset.

### Fixed

- Kubernetes state store creation now retries with exponential backoff for
  roughly 90s on startup. A transient API server outage previously killed the
  process immediately, leaving the pod in CrashLoopBackOff even after the API
  server recovered. A permanently unreachable API server still surfaces as a
  CrashLoopBackOff once the attempts are exhausted.
- Release job installs syft, which `.goreleaser.yaml` needs for the `sboms:`
  section. Without it GoReleaser archived the binaries and then aborted with
  `syft: executable file not found in $PATH`, taking the Docker and Helm jobs
  down with it.

### Changed

- `WithJitter` moved from `internal/api/client.go` to `internal/errors` so both
  the API retry loop and the new startup retry share one implementation.

### Security

- Helm chart wires `METRICS_TOKEN` through the chart Secret and container env
  (`tailscale.metricsToken`, plus an ExternalSecret key mapping). The exporter
  enforces Bearer auth on `/metrics` when the variable is set, but the chart
  never bound it, so Helm deployments exposed `/metrics` — including
  `device_user{user_email}`, NodeKeys and external IPs — unauthenticated.
  Empty by default (opt-in), matching the OAuth wiring; operators who want
  the endpoint protected must set the value.

### Dependencies

- Bump Go toolchain, `prom/prometheus`, `prometheus/client_golang`,
  `grafana/grafana` digest, `sbaerlocher/.github` action and presets to
  v2026-08-03, plus non-major transitive bumps via Renovate.

## [1.2.0] - 2026-04-24

### Added

- Local observability compose profile: Prometheus + Grafana wired via
  `docker compose --profile observability up`, auto-provisioned datasource
  and the `tsmetrics-overview` / `tsmetrics-device-details` dashboards.
  `dde project:exec:observability:up|down` plugins start/stop the stack.
- New dev environment on [dde](https://dde.sh) + [just](https://github.com/casey/just):
  containerised toolchain with Air hot-reload, `just dev|test|build|lint`
  recipes, and an onboarding hook that generates `.env` interactively.
- `BIND_HOST` env var overrides the HTTP listen interface. Without it,
  the server auto-detects containerised runtimes via `/.dockerenv`,
  `KUBERNETES_SERVICE_HOST`, and `/proc/self/{cgroup,mountinfo}` (cgroups
  v2 fallback); binds `0.0.0.0` in containers, `127.0.0.1` on a host.
- Tailscale API retry helper: exponential backoff with ±25% jitter for
  network errors, 429 (honours `Retry-After`), and 5xx. Context-aware,
  covered by table-driven tests for each status sequence.
- SSRF block list in the device-metrics scraper: loopback, current-net,
  and link-local (v4+v6) IP literals are rejected even when the
  Tailscale API returns them. RFC1918 and 100.64.0.0/10 stay allowed so
  homelab and Tailscale CGNAT devices continue to scrape.
- Port 5252 egress rule on Helm and Kustomize NetworkPolicy so tsnet
  scrapes can reach each peer's `tailscaled /metrics` endpoint.

### Changed

- `Client.FetchDevices`, `Collector.FetchDevices`, and the background
  scraper all accept a `context.Context`. A 60 s `scrapeCycleTimeout`
  cancels in-flight API retries and device scrapes on shutdown or a
  slow upstream, replacing the fire-and-forget loop.
- `/health` reuses the API client initialised at startup instead of
  rebuilding an `oauth2.Client` per probe; cuts the per-request cost of
  Kubernetes / Prometheus liveness traffic.
- `RateLimiter.Allow` uses an `RWMutex` fast path with an `atomic.Int64`
  timestamp so repeat requests from known clients no longer serialise
  on an exclusive writer.

### Removed

- `Makefile` and `scripts/*.sh` (`build-app.sh`, `setup-env.sh`,
  `start-dev.sh`) in favour of the `just` + dde flow. **Breaking for
  developer workflows:** callers of `make build|test|lint|run` and the
  former bootstrap scripts must switch to `just build|test|lint|dev`.
  The `.dde/hooks/project.up.pre/00-env.sh` hook replaces
  `scripts/setup-env.sh` as the interactive `.env` onboarding entry.

### Fixed

- tsnet scrape URL prefers the MagicDNS FQDN (`dev.Name`) over the
  OS-reported short hostname (`dev.Host`). tsnet's embedded resolver
  has no search domain, so short names timed out with `context deadline
  exceeded` while FQDNs resolved correctly.
- `tsnet_state` path aligned across `docker-compose.yml`, `.env.example`
  and `Dockerfile` on `/tmp/tsnet-tsmetrics`. The previous mismatch
  silently wrote state to the ephemeral container filesystem, forcing
  tsnet to re-authenticate on every restart.
- Helm and Kustomize deployments drop the dead `ENV` env var. After the
  runtime bind-host auto-detection landed it no longer had any effect,
  so shipping it encouraged operators to tune a knob that did nothing.

### Security

- Reject weak `METRICS_TOKEN` values at startup via
  `security.ValidateToken` (minimum length, alphanumeric + `-._`).
  Operators who set the variable obviously want auth enforced; failing
  fast is safer than silently accepting a bypassable token.
- Scraper HTTP request no longer wrapped in a redundant
  `context.WithTimeout` whose `defer cancel()` fired before the caller
  finished reading the body. `http.Client.Timeout` already bounds the
  whole request; the extra context was cancelling body reads mid-stream
  as `context canceled`.
- Retry backoff carries ±25% jitter so multiple exporter instances
  cannot synchronise on a recovering upstream (thundering herd).

### Dependencies

- Bump `grafana/grafana` Docker tag to v13
- Bump Go toolchain to v1.26.2
- Bump Alpine base image digest
- Bump `sbaerlocher/.github` action and presets to v2026-04-23
- Other non-major transitive bumps via Renovate

## [1.1.3] - 2026-04-04

### Fixed

- Set `HOME=/tmp` in Kubernetes deployments to fix `mkdir /nonexistent: read-only file system`
  crash when tsnet runs as nonroot user (65534) in distroless container

## [1.1.2] - 2026-04-04

### Fixed

- Move deferred `server.Close()` to immediately after server creation so
  early-return error paths (e.g. `store.New`, `server.Listen`) clean up properly

## [1.1.1] - 2026-04-04

### Fixed

- Register `kubestore` provider via blank import (`_ "tailscale.com/ipn/store/kubestore"`)
  so `store.New("kube:...")` recognizes the `kube:` prefix at runtime

## [1.1.0] - 2026-04-04

### Added

- Support Kubernetes Secret as tsnet state backend via `TSNET_STATE_SECRET` env var; uses
  Tailscale's built-in `kube:` store prefix (`tailscale.com/ipn/store`) — no PVC required
- Helm: new `storage.type: k8s-secret` (now default) with `storage.kubeSecret` configuration
- Helm: ServiceAccount, Role, and RoleBinding templates for K8s Secret state store access
- Helm: empty state Secret created automatically when `storage.kubeSecret.create: true`
- Kustomize: RBAC resources (ServiceAccount, Role, RoleBinding) in base layer
- `TSNET_STATE_SECRET` fallback: existing `TSNET_STATE_DIR`/PVC path still supported

### Security

- Truncate all API-sourced Prometheus label values to 128 characters to prevent cardinality bombs
  from compromised devices (`truncateLabel` on `d.OS`, `d.User`, `d.ClientVersion`, routes, regions)
- Limit client metrics response body to 10 MB via `io.LimitReader` to prevent OOM from
  malicious device responses
- Remove version, build time, memory usage, goroutine count, and device count from
  unauthenticated `/health` endpoint to prevent information disclosure
- Scope RBAC Role `resourceNames` to only the state Secret for get/update/patch operations
- Add `sizeLimit: 100Mi` to all tmp emptyDir volumes to prevent node disk exhaustion
- Remove open NetworkPolicy ingress rule (`from: []`) that bypassed namespace restrictions
- Add conflict warning when both `TSNET_STATE_SECRET` and `TSNET_STATE_DIR` are set

### Fixed

- Helm Secret name now uses `fullname`-secrets template instead of hardcoded `tsmetrics-secrets`
- Helm Secret keys aligned between `secret.yaml` and `deployment.yaml` secretKeyRef
- Remove `TAILNET_NAME` from ConfigMap (was duplicated with Secret, could cause override conflicts)
- Add `/tmp` emptyDir volume in Helm k8s-secret storage mode (was missing, broke
  `readOnlyRootFilesystem: true`)
- Delete orphaned `pvc.yaml` from production overlay
- Pin Kustomize image tags to `v1.0.4` instead of `latest`
- Remove dead code: `runtime.ReadMemStats`, `bToMb`, `getOnlineDeviceCount` and
  unused `runtime` import from health handler
- Fix `truncateLabel` to slice by runes instead of bytes (UTF-8 safety)

### Changed

- Kustomize production overlay: replaced PVC volume mount with `TSNET_STATE_SECRET` env var
- Helm default `storage.type` changed from `pvc` to `k8s-secret`
- Downgrade kube store internal log level from Info to Debug (noisy Tailscale library logs)

### Dependencies

- Bump `tailscale.com` to v1.96.5

## [1.0.4] - 2026-03-22

### Security

- Activate `SecurityHeadersMiddleware → RateLimitMiddleware → AuthenticationMiddleware` on all
  endpoints in both standalone and tsnet server modes; previously no middleware was applied
- Add opt-in Bearer token authentication via `METRICS_TOKEN` env var; `/metrics` and `/debug`
  now require authorization when the variable is set
- Fix auth whitelist to cover `/startupz` and `/healthz` in addition to `/health`, `/livez`, and
  `/readyz`; Kubernetes startup probes returned 401 with token auth enabled
- Replace timing-unsafe `ValidateToken` map lookup with `SecureValidateToken` constant-time
  comparison; the loop no longer breaks early to prevent timing oracle attacks
- Harden `getClientID` to use `net.SplitHostPort(r.RemoteAddr)` exclusively; `X-Forwarded-For`
  and `X-Real-IP` headers can be forged and were removed from rate-limit identity resolution
- Extend SSRF blocklist to all RFC 1918 ranges, CGNAT `100.64.0.0/10` (Tailscale device IPs),
  `0.0.0.0/8`, loopback, and link-local addresses
- Switch `validateHostname` from a blocklist to an allowlist regexp `[a-zA-Z0-9.\-\[\]:]+`;
  the previous blocklist was missing `/` and `:` allowing potential port manipulation
- Replace `strings.HasPrefix` auth whitelist with exact-match plus sub-path checks to prevent
  future routes like `/health-admin` from silently inheriting the bypass
- Remove internal error details (`err.Error()`) from all health probe JSON responses; errors
  are now logged server-side only
- Fix rate limiter `Cleanup()` float equality from `==` to `>=` so stale per-IP entries are
  reliably removed despite floating-point accumulation

### Fixed

- `getLastScrapeTime()` was returning a hardcoded `time.Now() - 30s` instead of the actual
  last scrape timestamp from the Prometheus gauge
- `getOnlineDeviceCount()` was returning a hardcoded `5` instead of the real device count
- `WriteHealthResponse` was constructing JSON via `fmt.Sprintf` with unsanitised message
  interpolation; replaced with `json.NewEncoder`
- API health check now uses a lightweight `TestConnectivity` call instead of a full device
  fetch, reducing unnecessary API load during health probes
- Add `first_scrape_complete` boolean to `/health` response so consumers can distinguish zero
  online devices from not-yet-scraped state

### Changed

- Add Claude Code Review via shared reusable workflow (`sbaerlocher/.github`)
- Update all shared workflow refs from `2026-03-20` to `2026-03-22`
- Switch Helm CI job from `helm-test.yml` to `ci-gitops.yml`
- Add `status` gate job to allow single required check for branch protection
- Add `CODEOWNERS` assigning all files to `@sbaerlocher`
- Add `.prettierrc` for consistent formatting config

### Dependencies

- Pin `gcr.io/distroless/static-debian12` Docker tag to `a932952`
- Bump alpine Docker image to v3.23
- Update all non-major Go and action dependencies

## [1.0.3] - 2026-03-08

### Changed

- Replace multi-stage Go build Dockerfile with GitHub Release binary download (distroless base image)
- Switch from `scratch` to `gcr.io/distroless/static-debian12:nonroot` for better security scanning
  and built-in nonroot user
- Remove Windows build targets from GoReleaser (linux and darwin only)
- Use CHANGELOG.md for release notes instead of auto-generated commit changelog
- Remove emojis from GoReleaser release template

## [1.0.2] - 2026-03-07

### Security

- Prevent XSS in health probe error responses by using JSON encoding instead of string concatenation
- Add context propagation to all HTTP requests (`http.NewRequestWithContext`)
- Fix potential log injection by sanitizing structured log values
- Fix unchecked error returns on `resp.Body.Close()` and `server.Close()`

### Changed

- Refactor duplicated health probe handlers into shared `healthProbeHandler`
- Remove unused parameters from `initializeHealthChecker`
- Remove always-nil error return from `processDeviceGroup`
- Migrate CI from Dependabot to Renovate with shared workflows

### Dependencies

- Bump Go from 1.25 to 1.26
- Bump tailscale.com from 1.92.4 to 1.96.0
- Bump golang.org/x/oauth2 from 0.34.0 to 0.35.0
- Bump filippo.io/edwards25519 from 1.1.0 to 1.2.0
- Bump golang Docker image from 1.25-alpine to 1.26-alpine

## [1.0.1] - 2025-12-21

### Fixed

- Update Dockerfile git dependency to version 2.52 for Alpine Linux 3.23 compatibility
- Fix CI dependency review to allow Google Patent License for golang.org/x packages

### Changed

- Remove unnecessary ingress resources from Helm charts and Kustomize deployments (tsnet handles external access)

### Dependencies

- Bump golang.org/x/oauth2 from 0.31.0 to 0.34.0
- Bump golang.org/x/time from 0.13.0 to 0.14.0
- Bump tailscale.com from 1.86.5 to 1.92.2
- Bump actions/checkout from 5 to 6
- Bump actions/upload-artifact from 4 to 6
- Bump github/codeql-action from 3 to 4
- Bump helm/kind-action from 1.12.0 to 1.13.0

## [1.0.0] - 2025-09-07

### Added

- **Complete Tailscale Prometheus Exporter**: Comprehensive monitoring solution for Tailscale networks
- **Dual Data Sources**: Combines Tailscale REST API metadata with live device client metrics
- **tsnet Integration**: Optional Tailscale network integration for secure internal access
- **Concurrent Scraping**: Configurable parallel device metrics collection with rate limiting
- **Production-Ready Deployments**:
  - Docker/Docker Compose support with multi-stage builds
  - Kubernetes deployments via Helm charts and Kustomize
  - Systemd service configuration
- **Modern Go Architecture**: Standard Go project structure with clear package boundaries
- **Comprehensive Metrics Collection**:
  - Device management and inventory from Tailscale API
  - Network performance metrics from device clients
  - Connectivity and routing configuration
  - Health monitoring and alerting
- **Security Features**:
  - OAuth2 authentication with Tailscale API
  - Tag-based device filtering and access control
  - Input validation and injection prevention
  - No hardcoded secrets
- **Development Tools**:
  - Live reload development environment
  - Comprehensive test suite
  - CI/CD pipeline with GitHub Actions
  - Automated releases with GoReleaser
- **Documentation**:
  - Complete README with all deployment scenarios
  - Metrics reference and Grafana dashboard examples
  - Troubleshooting guide and migration documentation
  - API reference and advanced usage examples

### Security

- OAuth2 client credentials authentication
- Tag-based access control for device scraping
- Input validation for all external data
- Secure container builds with distroless base images
- Vulnerability scanning in CI/CD pipeline

### Performance

- Connection pooling for HTTP clients
- Configurable concurrent device scraping
- Memory-efficient metrics collection with automatic cleanup
- Optimized Docker builds with layer caching
- Rate limiting and circuit breaker patterns

### Deployment

- Multi-platform support (Linux, macOS on AMD64/ARM64)
- Container images available at ghcr.io/sbaerlocher/tsmetrics
- Helm charts for Kubernetes deployment
- Kustomize overlays for environment-specific configurations
- Comprehensive health checks and monitoring endpoints

[Unreleased]: https://github.com/sbaerlocher/tsmetrics/compare/v2.0.1...HEAD
[2.0.1]: https://github.com/sbaerlocher/tsmetrics/compare/v2.0.0...v2.0.1
[2.0.0]: https://github.com/sbaerlocher/tsmetrics/compare/v1.3.3...v2.0.0
[1.3.3]: https://github.com/sbaerlocher/tsmetrics/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/sbaerlocher/tsmetrics/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/sbaerlocher/tsmetrics/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/sbaerlocher/tsmetrics/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/sbaerlocher/tsmetrics/compare/v1.1.3...v1.2.0
[1.1.3]: https://github.com/sbaerlocher/tsmetrics/compare/v1.1.2...v1.1.3
[1.1.2]: https://github.com/sbaerlocher/tsmetrics/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/sbaerlocher/tsmetrics/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/sbaerlocher/tsmetrics/compare/v1.0.4...v1.1.0
[1.0.4]: https://github.com/sbaerlocher/tsmetrics/compare/v1.0.3...v1.0.4
[1.0.3]: https://github.com/sbaerlocher/tsmetrics/releases/tag/v1.0.3
[1.0.2]: https://github.com/sbaerlocher/tsmetrics/releases/tag/v1.0.2
[1.0.1]: https://github.com/sbaerlocher/tsmetrics/releases/tag/v1.0.1
[1.0.0]: https://github.com/sbaerlocher/tsmetrics/releases/tag/v1.0.0
