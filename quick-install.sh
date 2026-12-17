#!/usr/bin/env bash
# Build the current DNS-MI source and pass the binary to the interactive system installer.
set -euo pipefail

REPO=https://github.com/mhsnzar309-netizen/DNS-MI.git
ROOT=/opt/dns-mi/toolchain
GO_VERSION=1.27.4
NODE_VERSION=22.16.0

say(){ printf '\n[DNS-MI] %s\n' "$*"; }
die(){ printf '[DNS-MI] ERROR: %s\n' "$*" >&2; exit 1; }
[ "$(id -u)" = 0 ] || die 'Run with sudo.'
[ "$(uname -s)" = Linux ] || die 'Linux is required.'
[ -e /dev/tty ] || die 'Run in a terminal to answer the installer questions.'
case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64; NODE_ARCH=x64 ;;
  aarch64|arm64) ARCH=arm64; NODE_ARCH=arm64 ;;
  *) die "Unsupported architecture: $(uname -m)" ;;
esac
command -v systemctl >/dev/null 2>&1 || die 'systemd is required.'

missing=()
for tool in curl git tar xz sha256sum; do command -v "$tool" >/dev/null 2>&1 || missing+=("$tool"); done
if ((${#missing[@]})); then
  if command -v apt-get >/dev/null 2>&1; then
    apt-get update -qq
    DEBIAN_FRONTEND=noninteractive apt-get install -y -qq ca-certificates curl git tar xz-utils
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y ca-certificates curl git tar xz
  else
    die "Install required tools first: ${missing[*]}"
  fi
fi

mkdir -p "$ROOT"
if ! "$ROOT/go/bin/go" version 2>/dev/null | grep -q "go$GO_VERSION"; then
  say "Installing Go $GO_VERSION toolchain."
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${ARCH}.tar.gz" -o "$tmp/go.tar.gz"
  rm -rf "$ROOT/go"
  mkdir -p "$ROOT/go"
  tar -xzf "$tmp/go.tar.gz" --strip-components=1 -C "$ROOT/go"
  rm -rf "$tmp"
  trap - EXIT
fi

if ! "$ROOT/node/bin/node" --version 2>/dev/null | grep -Eq '^v(20|21|22|23|24)\.'; then
  say "Installing Node.js $NODE_VERSION toolchain."
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-${NODE_ARCH}.tar.xz" -o "$tmp/node.tar.xz"
  rm -rf "$ROOT/node"
  mkdir -p "$ROOT/node"
  tar -xJf "$tmp/node.tar.xz" --strip-components=1 -C "$ROOT/node"
  rm -rf "$tmp"
  trap - EXIT
fi
export PATH="$ROOT/go/bin:$ROOT/node/bin:$PATH"
export GOTOOLCHAIN=local

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
say 'Downloading DNS-MI source.'
git clone --depth 1 "$REPO" "$work/DNS-MI"
cd "$work/DNS-MI"
say 'Building panel and Linux binaries.'
printf '\n1\n\n' | ./build.sh
say 'Launching the setup wizard.'
DNS_UI_BIN="$PWD/dist/dns-ui-linux-$ARCH" ./install.sh </dev/tty
