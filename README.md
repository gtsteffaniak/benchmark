<div align="center">

# Polyglot Benchmark

Reproducible **stdlib-only** polyglot harness comparing **Go**, **Rust**, **C++ (GCC)**, **Java**, and **Python** across **33** pinned toolchain versions and **18** symmetrical workloads—measured in isolated runs with Docker toolchain images, cgroup-aware reporting, and a single-host admission lock.

[![verify](https://github.com/gtsteffaniak/benchmark/actions/workflows/verify.yml/badge.svg)](https://github.com/gtsteffaniak/benchmark/actions/workflows/verify.yml)
[![pages](https://github.com/gtsteffaniak/benchmark/actions/workflows/pages.yml/badge.svg)](https://github.com/gtsteffaniak/benchmark/actions/workflows/pages.yml)
[![Go](https://img.shields.io/badge/Go-1.21–1.28-00ADD8?logo=go&logoColor=white)](config/toolchains.yaml)
[![Rust](https://img.shields.io/badge/Rust-1.96–1.101-black?logo=rust&logoColor=white)](config/toolchains.yaml)
[![C++](https://img.shields.io/badge/GCC-11–16-00599C?logo=cplusplus&logoColor=white)](config/toolchains.yaml)
[![Java](https://img.shields.io/badge/Java-21–27-007396?logo=openjdk&logoColor=white)](config/toolchains.yaml)
[![Python](https://img.shields.io/badge/Python-3.10–3.15-3776AB?logo=python&logoColor=white)](config/toolchains.yaml)
[![Docker](https://img.shields.io/badge/Docker-4%20c%20%2F%204%20GiB-2496ED?logo=docker&logoColor=white)](ops/host-provisioning.md)
[![Live report](https://img.shields.io/badge/📊_live_report-gtsteffaniak.github.io%2Fbenchmark-2ea043)](https://gtsteffaniak.github.io/benchmark/)

**[📊 Live benchmark report](https://gtsteffaniak.github.io/benchmark/)** · [Languages & versions](#languages--versions) · [Workloads](#workloads) · [Quick start](#quick-start) · [Profiles & CI](#profiles--ci)

</div>

---

## Live report

> [!TIP]
> **[📊 View the live benchmark report →](https://gtsteffaniak.github.io/benchmark/)**
> Interactive charts, sortable tables, per-version comparisons, and a full program × toolchain matrix—refreshed from the latest published `site/data/report.json` on each `main` deploy.

| Site view | What you get |
|---|---|
| **Overview** | Run summary (pass rate, coverage, elapsed time), machine & protocol cards, language/version filters, and bar charts for average warm runtime, dev build time, artifact size, cold start, and CPU % |
| **Tables** | Sortable **Full results** grid with category filter, program search, per-column metrics, and language toggles |
| **Graphs** | Per-program bar charts for any metric (warm runtime, P95, startup, dev build, artifact KiB, user CPU, CPU %) with category filter and optional all-programs grid |
| **Version compare** | For one language: run time per program across measured compiler versions (table + line chart, step deltas vs the previous column) |
| **Version trends** | Line chart of average warm run time per measured compiler version for a chosen language |
| **Matrix** | Heat-tinted **program × toolchain** table of warm runtime (ms), with Java warm values net of JVM startup on `01-hello-startup` |

Local preview: `make serve` then open `http://127.0.0.1:8765/`.

## Languages & versions

**33** pinned toolchain rows live in [`config/toolchains.yaml`](config/toolchains.yaml) (lockfile: [`config/toolchains.lock.json`](config/toolchains.lock.json)). Container image tags and probe commands are authoritative in that file; majors below are the human-readable spans.

| Language | Versions (count) | Major range | Notes |
|---|---:|---|---|
| 🐹 **Go** | 8 | **1.28** RC · **1.27–1.21** | `1.28rc1` is preview; `1.22.12` is the CI **verify** pin |
| 🦀 **Rust** | 6 | **1.101–1.96** | `1.101.0` is **derived** ([`docker/rust-1.101.0.Dockerfile`](docker/rust-1.101.0.Dockerfile)); `1.96.1` is the verify pin |
| ⚙️ **C++ (GCC)** | 6 | **16–11** | Images `gcc:16.2.0` … `gcc:11.5.0`; verify pin `gcc-13.5.0` |
| ☕ **Java** (Temurin) | 7 | **27–21** | Eclipse Temurin JDK images; verify pin `temurin-21` |
| 🐍 **Python** | 6 | **3.15–3.10** | `python3` in container; verify pin `3.12.16` |

> [!NOTE]
> **Clang** is disabled in the registry (`clang.enabled: false`). Every workload is implemented with each language’s **standard library only**—no external crates, packages, or databases.

## What's measured & isolation

| Signal | Emoji | Details |
|---|---|---|
| **Dev & release build time** | 🏗️ | Fresh compile per trial in verify; cached binaries optional in longer profiles |
| **Artifact / binary size** | 📦 | Dev (and release) artifact bytes—native binaries, Java `.class` trees, Python source where applicable |
| **Cold startup** | 🚀 | `01-hello-startup` measures process launch; Java warm metrics subtract this JVM tax per version |
| **Warm steady-state runtime** | ⏱️ | Median wall time (`bench-timer` + `CLOCK_MONOTONIC`); bootstrap CIs in `compare` / `full` |
| **Peak memory (max RSS)** | 🧠 | From `wait4` rusage where available |
| **CPU usage** | 🔥 | User + system time; CPU % in reports |
| **Determinism** | ✅ | `RESULT` line + golden expectations under `programs/<id>/golden/` (exact, hash, or tolerance) |
| **Host admission** | 🔒 | `flock` on `/run/lock/benchmarks/host.lock`; busy hosts defer with `deferred_busy` |
| **Container isolation** | 🐳 | Toolchain **container** driver + Docker images; reports surface cgroup CPU/RAM limits and network-isolation flags when the host records them (`BENCH_NETWORK_NONE` / `BENCH_CONTAINER_NETWORK`) |

Benchmark hosts are provisioned for repeatable runs (see [`ops/host-provisioning.md`](ops/host-provisioning.md)): Docker Engine 24+, dedicated lock directory, and toolchain installs matching the YAML registry.

## Workloads

**18** symmetrical programs in [`config/programs.yaml`](config/programs.yaml)—each implemented under `programs/<id>/{go,rust,cpp,java,python}/` with shared fixtures and golden output.

| ID | Category | Description |
|---|---|---|
| `01-hello-startup` | smoke | Print one exact startup line and exit with a `RESULT` line |
| `02-cli-arg-parser` | parse | Parse argv vectors from a fixture; accumulate flags, values, and positionals |
| `03-binary-trees` | alloc | Allocate and traverse perfect binary trees; checksum visit order |
| `04-primes-sieve` | compute | Sieve of Eratosthenes; count primes and xor-sum checksum below limit |
| `05-nbody` | compute | Five-body gravitational simulation with fixed timestep |
| `06-matrix-mul` | compute | Dense matrix multiply **C = A × B** with deterministic **A**, **B** |
| `07-graph-dijkstra` | graph | Dijkstra shortest paths from node 0 on a directed graph fixture |
| `08-json-parse-gen` | parse | Parse JSON subset, transform values, re-serialize deterministically |
| `09-csv-aggregation` | io | Stream CSV rows; aggregate sum/count per category key |
| `10-log-scan` | io | Scan HTTP log lines; tokenize, top-K paths, nearest-rank p95 latency |
| `11-lru-cache-sim` | datastructures | Replay PUT/GET ops against a fixed-capacity LRU |
| `12-worker-pool-pipeline` | concurrency | Bounded worker pool processes deterministic items |
| `13-concurrent-http-server` | network | Loopback HTTP/1.1 server plus pinned load driver |
| `14-parallel-merge-sort` | concurrency | Parallel merge sort `int64` values with fixed partitions |
| `15-atomic-ring-contention` | concurrency | Mutex-protected bounded ring buffer transfers |
| `16-file-indexer-search` | io | Index corpus files and rank search queries |
| `17-lz77-compress` | io | LZ77 round-trip with CRC32 validation |
| `18-mini-kv-engine` | storage | Deterministic KV WAL replay with compaction |

## Quick start

From the repo root (requires Go on the host to run the harness module):

```bash
make doctor
make plan PROFILE=verify BENCH_LANG=go VER=1.22.12 PROG=01-hello-startup
make verify BENCH_LANG=go PROG=01-hello-startup
make serve          # preview site/ at http://127.0.0.1:8765/
make report         # after a bench run: results → site/data/report.json
make site           # publish site data for main
make test vet
```

| Target | Purpose |
|---|---|
| `make doctor` | Host + Docker + registry sanity check |
| `make plan` | Emit `manifest/v1` matrix (respects filters below) |
| `make pull-images` | Pull container images referenced by toolchains |
| `make fixtures` | Stage program fixtures for the selected matrix |
| `make verify` | Correctness-only run (`PROFILE=verify` by default) |
| `make bench` / `make bench-final` | Timed trials |
| `make compare` | A/B comparison with bootstrap CIs (`compare` profile) |
| `make resume` | Continue an interrupted manifest |
| `make report` | Build `results/<manifest>/report.json` and refresh site data |
| `make site` | Publish `site/data/report.json` (with `--main` semantics) |
| `make serve` | Static server for `site/` on port **8765** |
| `make clean` | Remove scratch artifacts |
| `make test` / `make vet` | Go harness tests |
| `make build-tools` | Binaries in `bin/`: `bench-runner`, `bench-watchdog`, `bench-timer` |

**Makefile filters** (optional on any `RUNNER_FLAGS` target):

| Variable | Values | Default |
|---|---|---|
| `PROFILE` | `verify`, `explore`, `compare`, `full` | `verify` |
| `BENCH_LANG` | `go`, `rust`, `cpp`, `java`, `python` | all in matrix |
| `VER` | Toolchain id from `toolchains.yaml` | all selected versions |
| `PROG` | Program id from `programs.yaml` | all programs |

> [!IMPORTANT]
> Heavy runs take a global host lock. Only one benchmark job should own the machine at a time; see admission notes in [`ops/host-provisioning.md`](ops/host-provisioning.md).

## Profiles & CI

Sampling behavior is defined in [`config/profiles.yaml`](config/profiles.yaml):

| Profile | Trials × samples | Rounds | Interleave | Bootstrap CIs | Noise policy |
|---|---:|---:|---|---|---|
| **verify** | 1 × 1 | 1 | no | — | ignore |
| **explore** | 2 × 3 | 1 | yes | — | warn (CV) |
| **compare** | 3 × 7 | 2 | yes | 2000 @ 95% | reject |
| **full** | 5 × 11 | 3 | yes | 5000 @ 95% | strict reject |

| Workflow | Trigger | Role |
|---|---|---|
| [`verify.yml`](.github/workflows/verify.yml) | `push` to `main`, PRs, `workflow_dispatch` | Harness tests and correctness gates |
| [`pages.yml`](.github/workflows/pages.yml) | `push` to `main`, `workflow_dispatch` | Deploy GitHub Pages report at **[gtsteffaniak.github.io/benchmark](https://gtsteffaniak.github.io/benchmark/)** |

Pushes to `main` refresh the live site from `site/data/report.json`. Run **`pages`** manually on a branch to regenerate the report and populate **Differences from latest main** (baseline `origin/main:site/data/report.json`); branch builds upload a `site-<branch>` artifact only.

### How a run flows

1. **Config** — registries under `config/` define toolchains, programs, and profiles.
2. **Plan** — `bench-runner plan` builds the matrix from `programs/` changes or Makefile filters.
3. **Verify** — programs emit a `RESULT` line; harness checks golden expectations.
4. **Measure** — `bench-timer` records wall time and rusage; sampler interleaves rounds in longer profiles.
5. **Report** — `bench-runner report` writes JSON under `results/` and updates `site/data/report.json`.
6. **Site** — Pages workflow publishes the interactive report.

## Repository layout

| Path | Purpose |
|---|---|
| [`harness/`](harness/) | Go module `github.com/gtsteffaniak/benchmark/harness` — runner, adapters, report pipeline |
| [`bin/`](bin/) | `make build-tools` → `bench-runner`, `bench-watchdog`, `bench-timer` |
| [`config/`](config/) | YAML registries + JSON schemas in [`config/schemas/`](config/schemas/) |
| [`programs/`](programs/) | Per-language implementations, fixtures, and golden output per workload |
| [`site/`](site/) | Static report UI (`index.html`, `app.js`, `data/report.json`) |
| [`docker/`](docker/) | Derived toolchain images (e.g. Rust `1.101.0`) |
| [`ops/host-provisioning.md`](ops/host-provisioning.md) | Linux host setup, lock path, watchdog install |
| `results/` | Manifests, JSONL trials, reports (gitignored) |