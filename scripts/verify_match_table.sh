#!/usr/bin/env bash
set -uo pipefail
export GO111MODULE=off
PROGS=(
  10-log-scan 11-lru-cache-sim 12-worker-pool-pipeline 13-concurrent-http-server
  14-parallel-merge-sort 15-atomic-ring-contention 16-file-indexer-search
  17-lz77-compress 18-mini-kv-engine
)
printf "| program | lang | golden | got | match |\n"
printf "|---|---|---|---|---|\n"
for d in "${PROGS[@]}"; do
  golden=$(grep -o 'checksum=[0-9a-f]*' "/workspace/programs/$d/golden/verify/result.txt" | cut -d= -f2)
  for lang in go rust cpp java; do
    base="/workspace/programs/$d/$lang"
  out=""
    case $lang in
      go) out=$(cd "$base" && go run main.go --mode=verify 2>/dev/null | grep -o 'checksum=[0-9a-f]*' | cut -d= -f2) ;;
      rust)
        bin="/tmp/vrfy-${d}-${lang}"
        (cd "$base" && rustc -O -o "$bin" main.rs >/dev/null 2>&1)
        out=$(cd "$base" && "$bin" --mode=verify 2>/dev/null | grep -o 'checksum=[0-9a-f]*' | cut -d= -f2)
        ;;
      cpp)
        bin="/tmp/vrfy-${d}-${lang}"
        (cd "$base" && g++ -std=c++20 -O2 -pthread -o "$bin" main.cpp >/dev/null 2>&1)
        out=$(cd "$base" && "$bin" --mode=verify 2>/dev/null | grep -o 'checksum=[0-9a-f]*' | cut -d= -f2)
        ;;
      java)
        (cd "$base" && javac Main.java >/dev/null 2>&1)
        out=$(cd "$base" && java Main --mode=verify 2>/dev/null | grep -o 'checksum=[0-9a-f]*' | cut -d= -f2)
        ;;
    esac
    if [ "$out" = "$golden" ]; then m="yes"; else m="NO"; fi
    printf "| %s | %s | %s | %s | %s |\n" "$d" "$lang" "$golden" "${out:-ERR}" "$m"
  done
done