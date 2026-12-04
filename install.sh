#!/bin/bash
# EMPSec one-line installer for Linux (systemd).
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/EMP233/EMPSec/main/install.sh | bash
#   bash install.sh v1.0.0-empsec          # install a specific release
#   EMPSec_INSTALL_DIR=/opt/empsec bash install.sh
#
# Existing config.yaml, empsec.env and data/ are never overwritten.

set -euo pipefail

REPO="EMP233/EMPSec"
INSTALL_DIR="${EMPSec_INSTALL_DIR:-/opt/empsec}"
VERSION="${1:-${EMPSec_VERSION:-latest}}"
SERVICE="empsec"

info() { printf '\033[0;34m[i]\033[0m %s\n' "$1"; }
ok() { printf '\033[0;32m[+]\033[0m %s\n' "$1"; }
warn() { printf '\033[1;33m[!]\033[0m %s\n' "$1"; }
fail() { printf '\033[0;31m[x]\033[0m %s\n' "$1" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || fail "run as root (sudo bash install.sh)"

for tool in curl tar; do
    command -v "$tool" >/dev/null 2>&1 || fail "missing required tool: $tool"
done

case "$(uname -m)" in
    x86_64|amd64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) fail "unsupported architecture: $(uname -m)" ;;
esac

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

if [ "$VERSION" = "latest" ]; then
    info "resolving latest release tag"
    curl -fsSL --retry 3 -o "${TMP}/release.json" "https://api.github.com/repos/${REPO}/releases/latest" \
        || fail "could not query GitHub releases API"
    VERSION="$(awk -F'"' '/"tag_name"/ {print $4; exit}' "${TMP}/release.json")"
    [ -n "$VERSION" ] || fail "could not resolve latest release tag"
fi

ASSET="EMPSec-${VERSION}-linux-${ARCH}.tar.gz"
BASE="https://github.com/${REPO}/releases/download/${VERSION}"

info "downloading ${ASSET}"
curl -fsSL --retry 3 -o "${TMP}/${ASSET}" "${BASE}/${ASSET}" || fail "download failed: ${ASSET}"
curl -fsSL --retry 3 -o "${TMP}/${ASSET}.sha256" "${BASE}/${ASSET}.sha256" || fail "download failed: ${ASSET}.sha256"

info "verifying SHA256"
EXPECT="$(awk '{print $1}' "${TMP}/${ASSET}.sha256")"
ACTUAL="$(sha256sum "${TMP}/${ASSET}" | awk '{print $1}')"
[ "$EXPECT" = "$ACTUAL" ] || fail "SHA256 mismatch (expected ${EXPECT}, got ${ACTUAL})"
ok "checksum verified"

if systemctl list-unit-files "${SERVICE}.service" >/dev/null 2>&1; then
    info "stopping existing ${SERVICE} service"
    systemctl stop "$SERVICE" || true
fi

info "installing to ${INSTALL_DIR}"
mkdir -p "$INSTALL_DIR"
tar -xzf "${TMP}/${ASSET}" -C "$TMP"
SRC="${TMP}/EMPSec"
[ -d "$SRC" ] || fail "unexpected archive layout (missing EMPSec/)"

# Keep user-owned files intact on upgrades.
for keep in config.yaml empsec.env data tmp log chat_uploads; do
    if [ -e "${INSTALL_DIR}/${keep}" ]; then
        warn "keeping existing ${keep} (not overwritten)"
        rm -rf "${SRC}/${keep}"
    fi
done

cp -a "${SRC}/." "${INSTALL_DIR}/"
mkdir -p "${INSTALL_DIR}"/{data,tmp,log,chat_uploads}
chmod +x "${INSTALL_DIR}/empsec" "${INSTALL_DIR}/upgrade.sh" "${INSTALL_DIR}/run.sh" 2>/dev/null || true

if [ ! -f "${INSTALL_DIR}/config.yaml" ]; then
    cp "${INSTALL_DIR}/config.example.yaml" "${INSTALL_DIR}/config.yaml"
    ok "created default config.yaml (edit before first login)"
fi

cat > "/etc/systemd/system/${SERVICE}.service" <<EOF
[Unit]
Description=EMPSec
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=${INSTALL_DIR}
EnvironmentFile=-${INSTALL_DIR}/empsec.env
ExecStart=/bin/sh -c 'exec ${INSTALL_DIR}/empsec -config ${INSTALL_DIR}/config.yaml \$EMPSec_ARGS >> ${INSTALL_DIR}/log/empsec.log 2>&1'
Restart=on-failure
RestartSec=5
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now "$SERVICE" >/dev/null
sleep 2
if systemctl is-active --quiet "$SERVICE"; then
    ok "service is active"
else
    warn "service failed to start; check: journalctl -u ${SERVICE} -n 50"
fi

PORT="$(grep -m1 '^  port:' "${INSTALL_DIR}/config.yaml" | awk '{print $2}' | tr -d ' ')"
PORT="${PORT:-8080}"
printf '\n'
ok "EMPSec ${VERSION} installed"
echo "  URL      : http://<host>:${PORT}/"
echo "  Logs     : ${INSTALL_DIR}/log/empsec.log"
echo "  Config   : ${INSTALL_DIR}/config.yaml"
echo "  Upgrade  : cd ${INSTALL_DIR} && ./upgrade.sh --yes"
echo "  Note     : first-run admin password is printed once in the startup log"
