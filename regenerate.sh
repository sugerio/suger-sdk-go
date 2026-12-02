#!/bin/bash

# Regenerate the Go SDK from api/openapi.yaml (run ./update-openapi.sh first).
#
# Uses openapi-generator v7.20.0 in docker by default; set OPENAPI_GENERATOR to a
# local openapi-generator binary to use that instead.

set -euo pipefail

DEFAULT_VERSION="v3.129.0"
OPENAPI_GENERATOR_IMAGE="${OPENAPI_GENERATOR_IMAGE:-openapitools/openapi-generator-cli:v7.20.0}"

while [[ $# -gt 0 ]]; do
  case $1 in
    --version)
      VERSION="$2"
      shift 2
      ;;
    *)
      echo "Unknown option: $1"
      echo "Usage: $0 [--version VERSION]"
      exit 1
      ;;
  esac
done

VERSION=${VERSION:-$DEFAULT_VERSION}
cd "$(dirname "$0")"

ARGS=(generate
  -i api/openapi.yaml
  -g go
  -o ./
  --package-name suger
  --git-repo-id suger-sdk-go
  --git-user-id sugerio
  --artifact-version "$VERSION")

echo "Regenerating Go SDK $VERSION..."
if [ -n "${OPENAPI_GENERATOR:-}" ]; then
    "$OPENAPI_GENERATOR" "${ARGS[@]}"
else
    docker run --rm --user "$(id -u):$(id -g)" -v "$PWD:/local" -w /local \
        "$OPENAPI_GENERATOR_IMAGE" "${ARGS[@]}"
fi

echo "Code regeneration complete!"
