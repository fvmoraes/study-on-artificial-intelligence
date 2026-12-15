#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test ./...
for lab in 02_math 03_regression 04_classification 05_xor 06_optimization 07_signals 08_tinyml 09_language 10_transformer 11_quantization 13_audio; do
  printf '\n=== %s ===\n' "$lab"
  (cd "labs/$lab" && go run .)
done
