#!/usr/bin/env bash
# DNS-MI v0.1.0. Keep hashes pinned to the assets for this release.
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo 'Run as root.' >&2; exit 1; }
[ -d /run/systemd/system ] || { echo 'DNS-MI requires Linux with systemd.' >&2; exit 1; }
case "$(uname -m)" in
  x86_64|amd64) arch=amd64; digest=505fa71d5abfdc46d161acf7f01879dac5ed925fd88c9f3741a4a9f4115d1dc3 ;;
  aarch64|arm64) arch=arm64; digest=850ace087e0676d14f22541812d10e83354b8c15c50de7ad43e618114343d9a6 ;;
  *) echo 'Unsupported CPU' >&2; exit 1 ;;
esac
base=https://raw.githubusercontent.com/mhsnzar309-netizen/DNS-MI/278b5fd8eb462bfd22413313a6012fe6e95a1644
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
cd "$stage"
echo "[DNS-MI] Downloading v0.1.0 for Linux $arch"
for file in install.sh "dns-ui-linux-$arch"; do
  path="$file"
  if [ "$file" != install.sh ]; then path="dist/$file"; fi
  curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "$base/$path" -o "$file"
done
printf '%s  %s\n' d6d4865e4a6bc7027a73b906050646a7d8095180388a8c6099087ea6700566a3 install.sh "$digest" "dns-ui-linux-$arch" | sha256sum -c -
DNS_UI_BIN="$stage/dns-ui-linux-$arch" bash install.sh </dev/tty
