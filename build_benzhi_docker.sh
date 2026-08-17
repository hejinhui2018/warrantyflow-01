#!/usr/bin/env bash
set -euo pipefail
platform="${1:-linux/amd64}"
tag="${2:-warrantyflow-01:local}"
docker buildx build --platform "$platform" -f benzhi.Dockerfile -t "$tag" --load .

