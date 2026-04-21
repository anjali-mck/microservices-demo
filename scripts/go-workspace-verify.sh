#!/usr/bin/env bash
# Single-pass Go build / vet / test for all modules listed in go.work (repo root).
# Keeps one module graph load and shared build cache instead of N× cd + go vet.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [[ ! -f go.work ]]; then
  echo "go.work not found at repo root (${ROOT})" >&2
  exit 1
fi

mapfile -t PATTERNS < <(awk '/^\t\.\// { gsub(/^\t/, ""); print $0 "/..." }' go.work)

if [[ ${#PATTERNS[@]} -eq 0 ]]; then
  echo "no ./ use paths found in go.work" >&2
  exit 1
fi

go build "${PATTERNS[@]}"
go vet "${PATTERNS[@]}"
go test "${PATTERNS[@]}"
