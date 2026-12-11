#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

echo "==> Checking that code complies with gofmt requirements..."
unformatted="$(find . -path ./vendor -prune -o -name '*.go' -exec gofmt -l {} +)"
if [[ -n "${unformatted}" ]]; then
    echo "gofmt is required for:"
    echo "${unformatted}"
    echo "Run 'make fmt' to format the code."
    exit 1
fi
