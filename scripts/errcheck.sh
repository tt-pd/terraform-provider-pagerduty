#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

ERRCHECK_VERSION="${ERRCHECK_VERSION:-v1.30.0}"

echo "==> Checking for unchecked errors with errcheck ${ERRCHECK_VERSION}..."
GOFLAGS= go run "github.com/kisielk/errcheck@${ERRCHECK_VERSION}" \
    -ignoretests \
    -ignore 'github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema:Set' \
    -ignore 'bytes:.*' \
    -ignore 'io:Close|Write' \
    ./...
