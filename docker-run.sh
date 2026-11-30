#!/bin/sh

set -e

IMAGE_NAME="invisibits"
CONTAINER_NAME="invisibits"
PORT="${PORT:-8080}"


echo "Building Invisibits Docker image..."

docker build -t "$IMAGE_NAME" .

echo "Starting Invisibits on port $PORT..."

docker run --rm \
    --name "$CONTAINER_NAME" \
    -p "$PORT:8080" \
    -e PORT=8080 \
    "$IMAGE_NAME"  \
    "$@"