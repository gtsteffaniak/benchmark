#!/usr/bin/env bash
set -euo pipefail

LOCK_FILE="${BENCHMARK_LOCK_FILE:-/run/lock/benchmarks/host.lock}"
STALE_SEC="${BENCHMARK_STALE_SEC:-7200}"
LOG_TAG="benchmark-watchdog"

now_epoch() { date +%s; }

log() {
  logger -t "$LOG_TAG" "$*"
  echo "$*"
}

if [[ ! -e "$LOCK_FILE" ]]; then
  log "ok: lock file absent ($LOCK_FILE)"
  exit 0
fi

# If lock is not held, nothing to do.
if ! flock -n "$LOCK_FILE" -c true 2>/dev/null; then
  mtime=$(stat -c %Y "$LOCK_FILE" 2>/dev/null || echo 0)
  age=$(( $(now_epoch) - mtime ))
  if (( age > STALE_SEC )); then
    log "warn: lock held >${STALE_SEC}s (age=${age}s); inspect holder"
    if command -v lsof >/dev/null 2>&1; then
      lsof "$LOCK_FILE" 2>/dev/null || true
    fi
    # Do not break the lock automatically; operator must confirm.
    exit 2
  fi
  log "ok: lock active (age=${age}s)"
  exit 0
fi

log "ok: lock file present but not held"
exit 0