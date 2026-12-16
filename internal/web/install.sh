#!/usr/bin/env sh
# MotlySCL CLI Installer (Linux x86_64 AppImage & macOS 11+ Universal .app)
# Open-source GPL-3.0 (https://github.com/motly-suana/MotlySCL)
# Independent project — not affiliated with SoundCloud.
# Verifies SHA-256 against official GitHub Release SHA256SUMS.txt before installing.
set -eu

REPO_BASE="https://github.com/motly-suana/MotlySCL"
TAG="${1:-${MOTLY_VERSION:-}}"

if [ -n "$TAG" ]; then
  if ! printf '%s\n' "$TAG" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$'; then
    echo "ERROR: Invalid version tag '$TAG' (expected vX.Y.Z or vX.Y.Z-rc.N)." >&2
    exit 2
  fi
  DOWNLOAD_BASE="$REPO_BASE/releases/download/$TAG"
else
  DOWNLOAD_BASE="$REPO_BASE/releases/latest/download"
fi

OS="$(uname -s)"
ARCH="$(uname -m)"

case "$OS" in
  Linux)
    case "$ARCH" in
      x86_64|amd64) ASSET="MotlySCL-x86_64.AppImage" ;;
      *)
        echo "ERROR: Prebuilt Linux AppImage targets x86_64 (found '$ARCH')." >&2
        echo "Build from source: cd desktop && cargo build --release --locked" >&2
        exit 1
        ;;
    esac
    ;;
  Darwin)
    case "$ARCH" in
      arm64|x86_64) ASSET="MotlySCL-macos.zip" ;;
      *)
        echo "ERROR: Unsupported macOS architecture '$ARCH'." >&2
        exit 1
        ;;
    esac
    ;;
  *)
    echo "ERROR: Unsupported OS '$OS'. Use install.ps1 on Windows." >&2
    exit 1
    ;;
esac

fetch_file() {
  url="$1"
  out="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --proto '=https' --tlsv1.2 -o "$out" "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -q --https-only -O "$out" "$url"
  else
    echo "ERROR: Neither curl nor wget is available." >&2
    exit 1
  fi
}

compute_sha256() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{print tolower($1)}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{print tolower($1)}'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 "$file" | awk '{print tolower($NF)}'
  else
    echo "ERROR: No SHA-256 tool found (need sha256sum, shasum, or openssl)." >&2
    exit 1
  fi
}

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/motlyscl-install.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT INT TERM

echo "MotlySCL — Native Rust SoundCloud client (GPL-3.0, independent of SoundCloud)"
echo "==> Downloading $ASSET and SHA256SUMS.txt..."
fetch_file "$DOWNLOAD_BASE/SHA256SUMS.txt" "$TMP_DIR/SHA256SUMS.txt"
fetch_file "$DOWNLOAD_BASE/$ASSET" "$TMP_DIR/$ASSET"

EXPECTED_SHA="$(awk -v target="$ASSET" '{
  name = $2
  sub(/^\*/, "", name)
  if (name == target) {
    print tolower($1)
    exit
  }
}' "$TMP_DIR/SHA256SUMS.txt")"

if [ -z "$EXPECTED_SHA" ]; then
  echo "ERROR: $ASSET entry not found in SHA256SUMS.txt." >&2
  exit 1
fi

ACTUAL_SHA="$(compute_sha256 "$TMP_DIR/$ASSET")"
if [ "$ACTUAL_SHA" != "$EXPECTED_SHA" ]; then
  echo "ERROR: SHA-256 mismatch for $ASSET!" >&2
  echo "  expected: $EXPECTED_SHA" >&2
  echo "  actual:   $ACTUAL_SHA" >&2
  exit 1
fi
echo "==> SHA-256 verified ($ACTUAL_SHA)"

if [ "$OS" = "Linux" ]; then
  INSTALL_DIR="${MOTLY_INSTALL_DIR:-$HOME/.local/bin}"
  mkdir -p "$INSTALL_DIR"
  TARGET_BIN="$INSTALL_DIR/motly-scl"
  chmod 0755 "$TMP_DIR/$ASSET"
  mv -f "$TMP_DIR/$ASSET" "$TARGET_BIN"
  echo "==> Installed to $TARGET_BIN"
  case ":${PATH:-}:" in
    *":$INSTALL_DIR:"*)
      echo "==> Launch with: motly-scl"
      ;;
    *)
      echo "==> Launch with: $TARGET_BIN"
      echo "    Tip: add '$INSTALL_DIR' to your PATH to run 'motly-scl' directly."
      ;;
  esac
else
  if ! command -v ditto >/dev/null 2>&1; then
    echo "ERROR: macOS 'ditto' utility is required to extract $ASSET." >&2
    exit 1
  fi
  UNPACK_DIR="$TMP_DIR/unpack"
  mkdir -p "$UNPACK_DIR"
  ditto -xk "$TMP_DIR/$ASSET" "$UNPACK_DIR"
  if [ ! -d "$UNPACK_DIR/MotlySCL.app" ]; then
    echo "ERROR: MotlySCL.app not found inside $ASSET." >&2
    exit 1
  fi
  if [ -n "${MOTLY_APP_DIR:-}" ]; then
    APP_PARENT="$MOTLY_APP_DIR"
  elif [ -w "/Applications" ]; then
    APP_PARENT="/Applications"
  else
    APP_PARENT="$HOME/Applications"
  fi
  mkdir -p "$APP_PARENT"
  TARGET_APP="$APP_PARENT/MotlySCL.app"
  rm -rf "$TARGET_APP"
  ditto "$UNPACK_DIR/MotlySCL.app" "$TARGET_APP"
  echo "==> Installed to $TARGET_APP"
  echo "==> Launch with: open -a \"$TARGET_APP\""
fi
