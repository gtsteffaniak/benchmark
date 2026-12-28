# benchmark

Polyglot performance harness for comparing implementations of the same workloads across Go, Rust, C++ (GCC), Java, and Python toolchains.

## Operating model

1. **Config** — `config/toolchains.yaml` (33 pinned versions), `config/programs.yaml` (18 workloads), and `config/profiles.yaml` (`verify`, `explore`, `compare`, `full`) define what runs and how aggressively to sample.
2. **Plan** — `bench-runner plan` builds a `manifest/v1` matrix from changed paths under `programs/` or from `Makefile` filters (`BENCH_LANG`, `VER`, `PROG`, `PROFILE`).
3. **Admission** — Host runs acquire `/run/lock/benchmarks/host.lock` via `flock`; busy hosts return `deferred_busy` and journal the event.
4. **Verify** — Programs print a `RESULT` line; the harness checks `programs/<id>/golden/verify/` expectations (exact/hash/numeric tolerance).
5. **Measure** — `bench-timer` wraps child processes with `CLOCK_MONOTONIC` wall time and `wait4` rusage; the sampler interleaves rounds and applies bootstrap CIs in `compare` / `full`.
6. **Report** — `bench-runner report` writes `results/<manifest>/report.json` and updates `site/data/report.json`, including deltas against the previous published report.
7. **Site** — `bench-runner site` publishes `site/data/report.json`. Every push to `main` runs all 33 toolchain versions against all 18 workloads on one GitHub Actions runner. Each version runs in its configured Docker image. Pages uses the full inventory with one golden verification sample per cell. Missing, duplicate or failed measurements block publication. The generated report ships in the Pages artifact and leaves the checked-in sample unchanged. Run the same workflow manually on a branch to refresh the report and populate **Differences from latest main** (baseline = `origin/main:site/data/report.json`); branch builds upload a `site-<branch>` artifact only.

## Quick start

```bash
make doctor
make plan PROFILE=verify BENCH_LANG=go VER=1.22.12 PROG=01-hello-startup
make verify BENCH_LANG=go PROG=01-hello-startup
make serve
make site
make test vet
```

Derived Rust `1.101.0` builds from `docker/rust-1.101.0.Dockerfile`. Host setup is documented in `ops/host-provisioning.md`.

## Layout

| Path | Purpose |
|------|---------|
| `harness/` | Go module (`github.com/gtsteffaniak/benchmark/harness`); CI uses latest stable Go |
| `bin/` | `make build-tools` → `bench-runner`, `bench-watchdog`, `bench-timer` |
| `config/` | YAML registries and JSON schemas |
| `results/` | Manifests, JSONL trials, reports (gitignored) |
| `programs/` | Per-language implementations (added separately) |
| `site/` | Published report data |

## Makefile variables

- `PROFILE` — `verify` (default), `explore`, `compare`, `full`
- `BENCH_LANG` — `go`, `rust`, `cpp`, `java`, `python`
- `VER` — toolchain id from `toolchains.yaml`
- `PROG` — program id from `programs.yaml`