#!/usr/bin/env bash
set -euo pipefail

# Can be run from anywhere — always resolves the repository root automatically.
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"

SKIP_FRONTEND=0
for arg in "$@"; do
  case "$arg" in
    --skip-frontend) SKIP_FRONTEND=1 ;;
    -h|--help)
      echo "Usage: $0 [--skip-frontend]"
      echo "Builds AccordBible Web for Linux (amd64/arm64), Windows (amd64/arm64), and macOS (arm64/amd64 + universal) into dist/."
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 1
      ;;
  esac
done

mkdir -p "${DIST_DIR}"

if [[ "${SKIP_FRONTEND}" -eq 0 ]]; then
  echo "==> Building frontend (Vue 3 + Quasar)..."
  (
    cd "${ROOT_DIR}/frontend"
    if [[ ! -d node_modules ]]; then
      npm install
    fi
    npm run build
  )
fi

cd "${ROOT_DIR}"

build_target() {
  local goos="$1"
  local goarch="$2"
  local ext="${3:-}"
  local out="${DIST_DIR}/accordbible-web-${goos}-${goarch}${ext}"
  echo "==> Building ${goos}/${goarch} -> ${out}"
  CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" \
    go build -trimpath -ldflags="-w -s" -o "${out}" .
}

build_target linux amd64
build_target linux arm64
build_target windows amd64 ".exe"
build_target windows arm64 ".exe"
build_target darwin arm64
build_target darwin amd64

if command -v lipo >/dev/null 2>&1; then
  echo "==> Creating macOS universal binary -> ${DIST_DIR}/accordbible-web-darwin-universal"
  lipo -create \
    -output "${DIST_DIR}/accordbible-web-darwin-universal" \
    "${DIST_DIR}/accordbible-web-darwin-arm64" \
    "${DIST_DIR}/accordbible-web-darwin-amd64"
fi

echo ""
echo "==> Build complete:"
ls -lh "${DIST_DIR}"
