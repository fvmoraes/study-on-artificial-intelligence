#!/usr/bin/env bash
# EN: Stop on errors, unset variables or failed pipeline commands.
# PT: Interrompe em erros, variáveis indefinidas ou falhas em comandos de pipeline.
set -euo pipefail
# EN: Resolve the repository root independently of the caller directory.
# PT: Resolve a raiz do repositório independentemente do diretório de chamada.
cd "$(dirname "$0")/.."
# EN: Run all Go package tests before demonstrations.
# PT: Executa testes de todos os pacotes Go antes das demonstrações.
go test ./...
# EN: Run each standalone lab from its own directory so relative exports work.
# PT: Executa cada laboratório em seu diretório para que exportações relativas funcionem.
for lab in 02_math 03_regression 04_classification 05_xor 06_optimization 07_signals 08_tinyml 09_language 10_transformer 11_quantization 13_audio; do
  printf '\n=== %s ===\n' "$lab"
  (cd "labs/$lab" && go run .)
done
