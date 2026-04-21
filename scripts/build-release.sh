#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FRONTEND_DIR="${ROOT_DIR}/frontend"
BACKEND_DIR="${ROOT_DIR}/backend"
OUTPUT_DIR="${ROOT_DIR}/release"

mkdir -p "${OUTPUT_DIR}"

echo "[1/3] Building frontend assets"
(
  cd "${FRONTEND_DIR}"
  npm run build
)

echo "[2/3] Running backend tests"
(
  cd "${BACKEND_DIR}"
  GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" go test ./...
)

echo "[3/3] Building backend binary"
(
  cd "${BACKEND_DIR}"
  CGO_ENABLED=0 go build -o "${OUTPUT_DIR}/manyclustermanager" ./cmd/server
)

echo "Release artifacts written to ${OUTPUT_DIR}"
