#!/bin/bash
set -eu

# MinIO Bucket Initialization Script
# This script creates the required bucket in MinIO after it starts

echo "Waiting for MinIO to be ready..."
sleep 10

# Require an independently installed client; do not download and run unverified tools.
command -v mc >/dev/null || exit 1
: "${MINIO_ROOT_USER:?required}" "${MINIO_ROOT_PASSWORD:?required}" "${S3_BUCKET:?required}"
mc alias set local http://minio:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD"
mc mb --ignore-existing "local/$S3_BUCKET"
