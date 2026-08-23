#!/bin/bash
set -euo pipefail
IMAGE_NAME=${1:-go-colorable-task}
DOCKER_PLATFORM=${2:-linux/amd64}
DOCKER_BUILDKIT=1 docker build --platform "$DOCKER_PLATFORM" -f goletalab.Dockerfile -t "$IMAGE_NAME" .
