# Host provisioning

Benchmark hosts run the Go harness (`harness/cmd/bench-runner`) under a single global admission lock so only one heavy benchmark job owns the machine at a time.

## Requirements

- Linux amd64 with `cgroup` v2 and enough RAM for the largest program tier (recommend ≥ 32 GiB for `full` profile).
- Docker Engine 24+ for derived Rust `1.101.0` and optional isolated builds.
- `flock` and `systemd` (journal access for admission auditing).
- Toolchains installed to match `config/toolchains.yaml` and pinned by `config/toolchains.lock.json`.

## Lock directory

```bash
sudo mkdir -p /run/lock/benchmarks
sudo chown benchmark:benchmark /run/lock/benchmarks
sudo chmod 0755 /run/lock/benchmarks
```

The harness uses `/run/lock/benchmarks/host.lock` via `flock(2)`.

## Toolchain layout

| Language | Install notes |
|----------|----------------|
| Go | Multiple versions via `go install golang.org/dl/goX.Y.Z@latest` and `goX.Y.Z download` |
| Rust | `rustup` with channels listed in toolchains; build `docker/rust-1.101.0.Dockerfile` for `1.101.0` |
| C++ | GCC multilib packages `gcc-11` … `gcc-16` |
| Java | Temurin or distro packages; set `JAVA*_HOME` env vars from toolchains |
| Python | `deadsnakes` or pyenv builds for 3.9–3.14 |

## System tuning (optional)

- Disable CPU frequency scaling during `full` runs: `cpupower frequency-set -g performance`.
- Pin IRQs and isolate CPUs only on dedicated benchmark metal; document changes in the run manifest.
- Set `vm.swappiness=1` to reduce swap noise during long trials.

## Watchdog

Build and install the Go watchdog (`harness/cmd/bench-watchdog`):

```bash
make build-tools
sudo install -m 0755 bin/bench-watchdog /usr/local/bin/bench-watchdog
```

Run from cron or a systemd timer:

```bash
bench-watchdog
bench-watchdog --ensure   # provisioning: create lock parent directory
```

The watchdog checks for stale lock holders without breaking an active `flock`, exiting `2` when inspection is required.

## Smoke check

From the repo root:

```bash
make doctor
make verify BENCH_LANG=go PROG=01-hello-startup
```