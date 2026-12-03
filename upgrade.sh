#!/usr/bin/env bash
set -euo pipefail

# EMPSec GitHub one-click upgrade script (Release / Tag / branch source tarball)
#
# Preserves (never overwritten or deleted by rsync):
# - config.yaml, config.yaml.*, config.*.fragment.yaml, empsec.env
# - data/, tmp/, log/, chat_uploads/, reports/
# - compiled binaries: empsec, empsec.exe, *.exe
# - toolchain/, .git/, .upgrade-backup/
# - user extensions: knowledge_base/ always; tools/, roles/, skills/ by default
#   (use --sync-assets to let official tools/roles/skills updates through while
#   still protecting locally added assets)
# - build outputs ignored by git: dist/, target/, build/, node_modules/
#
# Works with systemd-managed deployments (the packaged Kali image) as well as
# plain ./run.sh deployments. Private repositories can set GITHUB_TOKEN.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

BINARY_NAME="empsec"
CONFIG_FILE="$ROOT_DIR/config.yaml"
DATA_DIR="$ROOT_DIR/data"
VENV_DIR="$ROOT_DIR/venv"
KNOWLEDGE_BASE_DIR="$ROOT_DIR/knowledge_base"

BACKUP_BASE_DIR="$ROOT_DIR/.upgrade-backup"
UPGRADE_TMP_DIR=""

GITHUB_REPO="EMP233/EMPSec"
DEFAULT_BRANCH="main"
SYSTEMD_UNIT="empsec.service"

TAG=""
BRANCH=""
REF=""
SOURCE_FILE=""
PRESERVE_VENV=1
STOP_SERVICE=1
FORCE_STOP=0
REBUILD=0
DRY_RUN=0
YES=0
SYNC_ASSETS=0
EXPECT_SHA256=""
CHECKSUM_FILE=""
SMOKE=1

usage() {
  cat <<EOF
Usage:
  ./upgrade.sh [--tag vX.Y.Z] [--branch main] [--from-file pkg.tar.gz]
                [--rebuild] [--sync-assets] [--sha256 <hex>] [--no-smoke]
                [--dry-run] [--no-venv] [--no-stop] [--force-stop] [--yes]

Options:
  --tag <tag>          Upgrade to a GitHub Release / Tag (e.g. v1.0.0).
  --branch <branch>    Upgrade to a branch (default: main).
  --from-file <file>   Upgrade from a local source tarball (offline / intranet).
  --rebuild            Rebuild the empsec binary with Go after syncing sources.
                       Only needed when Go sources changed; static assets and
                       agent/tool/role markdown do NOT require a rebuild.
  --sync-assets         Allow official tools/roles/skills updates to replace
                        packaged files. User-added asset files are preserved
                        by an explicit exclude list; without this flag these
                        three directories are fully preserved.
  --sha256 <hex>        Expected SHA256 of the source tarball. Also auto-detected
                        from <pkg>.sha256 or SHA256SUMS next to --from-file.
                        Mismatch aborts before any file is touched.
  --no-smoke            Skip the '-h' smoke test on a rebuilt binary (not recommended).
  --no-venv             Do not preserve venv/.
  --no-stop             Do not try to stop the running service.
  --force-stop         If no process matching current directory is found, also stop
                        any empsec processes (use with caution).
  --dry-run            Show what rsync would change without stopping the service,
                        writing backups, rebuilding or restarting.
  --yes                 Do not ask for confirmation.

Resolution order (when --tag/--branch/--from-file are omitted):
  1. latest GitHub Release  2. latest Git tag  3. main branch (rolling update)

Environment:
  GITHUB_TOKEN          Optional; used for api.github.com to avoid rate limits
                        and to allow private repositories.

Examples:
  ./upgrade.sh --yes
  ./upgrade.sh --tag v1.0.0 --yes
  ./upgrade.sh --from-file /tmp/empsec-source.tar.gz --yes
EOF
}

log() { printf "%s\n" "$*"; }
info() { log "[INFO]  $*"; }
warn() { log "[WARN]  $*"; }
err() { log "[ERROR] $*"; }

have_cmd() { command -v "$1" >/dev/null 2>&1; }

http_get() {
  # $1: url -> JSON/text on stdout. Never fails hard (callers fall back).
  if have_cmd curl; then
    if [[ -n "${GITHUB_TOKEN:-}" && "$1" == https://api.github.com/* ]]; then
      curl -sSL --connect-timeout 10 --max-time 30 \
        -H "Authorization: Bearer ${GITHUB_TOKEN}" -H "Accept: application/vnd.github+json" "$1" 2>/dev/null || true
    else
      curl -sSL --connect-timeout 10 --max-time 30 "$1" 2>/dev/null || true
    fi
  elif have_cmd wget; then
    wget -qO- "$1" 2>/dev/null || true
  fi
}

json_scalar() {
  # $1: python expression operating on parsed object `d`
  python3 -c "import sys,json
try:
    d=json.loads(sys.stdin.read() or '{}')
except Exception:
    sys.exit(0)
$1" 2>/dev/null || true
}

download_tarball() {
  # $1: url, $2: output path. Verifies it is a readable gzip tarball.
  local url="$1" out="$2"
  if have_cmd curl; then
    local -a args=(-fSL --retry 2 --connect-timeout 15 --max-time 240)
    if [[ -n "${GITHUB_TOKEN:-}" && "$url" == https://api.github.com/* ]]; then
      args+=(-H "Authorization: Bearer ${GITHUB_TOKEN}")
    fi
    curl "${args[@]}" -o "$out" "$url" || return 1
  elif have_cmd wget; then
    wget -q -O "$out" "$url" || return 1
  else
    err "curl or wget is required. Please install one of them."
    exit 1
  fi
  [[ -s "$out" ]] || return 1
  tar -tzf "$out" >/dev/null 2>&1 || return 1
  return 0
}

sha256_of() {
  # $1: file -> lowercase hex on stdout
  sha256sum "$1" 2>/dev/null | awk '{print tolower($1)}'
}

verify_tarball_sha256() {
  # $1: tarball path. Uses EXPECT_SHA256 when set; otherwise looks for a
  # sidecar <file>.sha256 or SHA256SUMS next to a --from-file package.
  local tarball="$1" expected="$EXPECT_SHA256" actual
  if [[ -z "$expected" && -n "$SOURCE_FILE" ]]; then
    if [[ -f "${SOURCE_FILE}.sha256" ]]; then
      expected="$(awk 'NR==1{print tolower($1)}' "${SOURCE_FILE}.sha256")"
    elif [[ -f "$(dirname "$SOURCE_FILE")/SHA256SUMS" ]]; then
      expected="$(awk -v b="$(basename "$SOURCE_FILE")" '$2==b || $2=="*"b {print tolower($1); exit}' "$(dirname "$SOURCE_FILE")/SHA256SUMS")"
    fi
  fi
  if [[ -z "$expected" ]]; then
    info "No SHA256 expectation supplied; integrity check skipped."
    info "Tip: generate with 'sha256sum pkg.tar.gz > pkg.tar.gz.sha256' or pass --sha256 <hex>."
    return 0
  fi
  actual="$(sha256_of "$tarball")"
  if [[ -z "$actual" ]]; then
    err "sha256sum not available; cannot verify source package."
    return 1
  fi
  if [[ "${expected//[^0-9a-fA-F]/}" != "$actual" ]]; then
    err "SHA256 mismatch for source package!"
    err "  expected: ${expected}"
    err "  actual:   ${actual}"
    err "Refusing to install an unverified package."
    return 1
  fi
  info "SHA256 verified: ${actual}"
  return 0
}

smoke_test_binary() {
  # $1: binary path. Go's flag package prints usage and exits 0 on -h.
  local bin="$1" output
  if [[ ! -x "$bin" ]]; then
    err "Smoke test failed: ${bin} is not executable."
    return 1
  fi
  output="$("$bin" -h 2>&1)" || {
    err "Smoke test failed: '${bin} -h' exited non-zero."
    printf '%s\n' "$output" | tail -10
    return 1
  }
  if [[ "$output" != *"Usage"* ]]; then
    err "Smoke test failed: '${bin} -h' did not print usage."
    printf '%s\n' "$output" | tail -10
    return 1
  fi
  info "Smoke test passed: '${bin} -h' prints usage."
  return 0
}

is_systemd_managed() {
  have_cmd systemctl || return 1
  local units
  units="$(systemctl list-unit-files "${SYSTEMD_UNIT}" 2>/dev/null || true)"
  [[ "$units" == *"${SYSTEMD_UNIT}"* ]] || return 1
  return 0
}

service_port() {
  local p
  p="$(sed -n 's/^[[:space:]]*port:[[:space:]]*\([0-9][0-9]*\).*/\1/p' "$CONFIG_FILE" 2>/dev/null | head -1)"
  printf '%s' "${p:-8081}"
}

stop_service() {
  if [[ "$STOP_SERVICE" -ne 1 ]]; then
    return 0
  fi

  # Packaged image: the service is managed by systemd. Use systemctl so that
  # the unit stays consistent and Restart=on-failure does not fight us.
  if is_systemd_managed; then
    if systemctl is-active --quiet "${SYSTEMD_UNIT}"; then
      info "Stopping ${SYSTEMD_UNIT} via systemd..."
      systemctl stop "${SYSTEMD_UNIT}" || warn "systemctl stop failed; continuing anyway"
      info "Service stopped."
    else
      info "${SYSTEMD_UNIT} is not active; nothing to stop."
    fi
    return 0
  fi

  local pids=""
  if have_cmd pgrep; then
    pids="$(pgrep -f "${ROOT_DIR}.*${BINARY_NAME}" || true)"
    if [[ -z "$pids" && "$FORCE_STOP" -eq 1 ]]; then
      warn "No ${BINARY_NAME} process found under the current directory. Will try to force-stop all matching processes."
      pids="$(pgrep -f "${BINARY_NAME}" || true)"
    fi
  fi

  if [[ -z "$pids" ]]; then
    info "No ${BINARY_NAME} process detected. Skipping stop step."
    return 0
  fi

  warn "Detected running PID(s): ${pids}"
  for pid in $pids; do
    if kill -0 "$pid" 2>/dev/null; then
      info "Sending SIGTERM to PID=${pid}..."
      kill -TERM "$pid" 2>/dev/null || true
    fi
  done

  local deadline=$((SECONDS + 20))
  while [[ "$SECONDS" -lt "$deadline" ]]; do
    local alive=0
    for pid in $pids; do
      if kill -0 "$pid" 2>/dev/null; then
        alive=1
        break
      fi
    done
    if [[ "$alive" -eq 0 ]]; then
      info "Service stopped."
      return 0
    fi
    sleep 1
  done
  warn "Timed out waiting for processes to exit. Still running PID(s): ${pids}."
  return 0
}

start_service() {
  if is_systemd_managed; then
    info "Starting ${SYSTEMD_UNIT} via systemd..."
    if ! systemctl start "${SYSTEMD_UNIT}"; then
      err "systemctl start failed. Run: systemctl status ${SYSTEMD_UNIT}"
      return 1
    fi
    local port code
    port="$(service_port)"
    for _ in $(seq 1 25); do
      code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "http://127.0.0.1:${port}/" 2>/dev/null || true)"
      if [[ "$code" == "200" ]]; then
        info "Service is ready (HTTP 200 on port ${port})."
        return 0
      fi
      sleep 1
    done
    err "Service did not return HTTP 200 within 25s. Refusing to report success."
    err "Diagnose with: systemctl status ${SYSTEMD_UNIT}; tail -80 ${ROOT_DIR}/log/empsec.log"
    return 1
  fi

  chmod +x ./run.sh
  if ! ./run.sh; then
    err "run.sh failed to start the service."
    return 1
  fi
  # Plain deployments: verify HTTP readiness too, so a failed start is never
  # reported as a successful upgrade.
  local port code
  port="$(service_port)"
  for _ in $(seq 1 25); do
    code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "http://127.0.0.1:${port}/" 2>/dev/null || true)"
    if [[ "$code" == "200" ]]; then
      info "Service is ready (HTTP 200 on port ${port})."
      return 0
    fi
    sleep 1
  done
  err "Service did not return HTTP 200 within 25s on port ${port}."
  return 1
}

backup_dir_tgz() {
  local label="$1" path="$2"
  if [[ -e "$path" ]]; then
    info "Backing up ${label} -> ${BACKUP_BASE_DIR}/$(basename "$path").tgz"
    tar -czf "${BACKUP_BASE_DIR}/$(basename "$path").tgz" -C "$ROOT_DIR" "$(basename "$path")" || true
  fi
}

backup_config() {
  if [[ -f "$CONFIG_FILE" ]]; then
    cp -a "$CONFIG_FILE" "${BACKUP_BASE_DIR}/config.yaml"
  fi
}

ensure_git_style_env() {
  if [[ ! -f "$CONFIG_FILE" ]]; then
    err "Could not find ${CONFIG_FILE}. Please verify you are in the correct project directory."
    exit 1
  fi
}

confirm_or_exit() {
  if [[ "$YES" -eq 1 ]]; then
    return 0
  fi
  if [[ ! -t 0 ]]; then
    err "Non-interactive terminal detected. Please add --yes to continue."
    exit 1
  fi
  warn "About to perform upgrade from ${GITHUB_REPO}:"
  info " - Preserve config.yaml and generated settings: yes"
  info " - Preserve data/ tmp/ log/ chat_uploads/ reports/: yes"
  info " - Preserve compiled binaries and toolchain/: yes"
  info " - Preserve knowledge_base/: yes"
  if [[ "$SYNC_ASSETS" -eq 1 ]]; then
    info " - Sync official tools/ roles/ skills/: yes (user-added assets protected)"
  else
    info " - Preserve tools/ roles/ skills/: yes"
  fi
  info " - Stop/start service: ${STOP_SERVICE}"
  info " - Rebuild binary: ${REBUILD}"
  echo ""
  read -r -p "Continue? (y/N) " ans
  if [[ "${ans:-N}" != "y" && "${ans:-N}" != "Y" ]]; then
    err "Cancelled."
    exit 1
  fi
}

resolve_ref() {
  if [[ -n "$SOURCE_FILE" ]]; then
    [[ -f "$SOURCE_FILE" ]] || { err "Source tarball not found: ${SOURCE_FILE}"; exit 1; }
    REF="local"
    info "Using local source package: ${SOURCE_FILE}"
    return 0
  fi

  if [[ -n "$TAG" ]]; then
    REF="refs/tags/${TAG}"
    info "Using specified tag: ${TAG}"
    return 0
  fi

  if [[ -n "$BRANCH" ]]; then
    REF="refs/heads/${BRANCH}"
    info "Using specified branch: ${BRANCH}"
    return 0
  fi

  # 1) latest published Release
  local json t
  json="$(http_get "https://api.github.com/repos/${GITHUB_REPO}/releases/latest")"
  t="$(printf '%s' "$json" | json_scalar "print(d.get('tag_name','') if isinstance(d,dict) else '')")"
  if [[ -n "$t" ]]; then
    TAG="$t"
    REF="refs/tags/${TAG}"
    info "Latest Release: ${TAG}"
    return 0
  fi

  # 2) latest Git tag (tag without a Release object still works)
  json="$(http_get "https://api.github.com/repos/${GITHUB_REPO}/tags?per_page=1")"
  t="$(printf '%s' "$json" | json_scalar "print(d[0].get('name','') if isinstance(d,list) and d else '')")"
  if [[ -n "$t" ]]; then
    TAG="$t"
    REF="refs/tags/${TAG}"
    info "Latest Tag: ${TAG}"
    return 0
  fi

  # 3) rolling update from the default branch
  REF="refs/heads/${DEFAULT_BRANCH}"
  warn "No Release/Tag found. Falling back to branch ${DEFAULT_BRANCH} (rolling update)."
}

update_config_version() {
  local new_tag="$1"
  python3 - "$CONFIG_FILE" "$new_tag" <<'PY'
import re, sys
path, tag = sys.argv[1], sys.argv[2]
with open(path, "r", encoding="utf-8") as f:
    lines = f.readlines()
out, replaced = [], False
for line in lines:
    if re.match(r'^\s*version\s*:', line):
        out.append('version: "%s"\n' % tag)
        replaced = True
    else:
        out.append(line)
if not replaced:
    out.insert(0, 'version: "%s"\n' % tag)
with open(path, "w", encoding="utf-8") as f:
    f.writelines(out)
PY
}

sync_code() {
  local new_src_dir="$1"

  if ! have_cmd rsync; then
    err "rsync not found. Please install rsync and retry."
    exit 1
  fi

  # Everything below is user data, generated data, locally built binaries or
  # build output ignored by git. --exclude keeps them untouched (rsync --delete
  # will NOT remove excluded paths).
  local -a ex
  ex+=( --exclude=.upgrade-backup/ )
  ex+=( --exclude=.git/ )
  ex+=( --exclude=config.yaml )
  ex+=( --exclude=config.yaml.* )
  ex+=( --exclude=config.*.fragment.yaml )
  ex+=( --exclude=empsec.env )
  ex+=( --exclude=data/ )
  ex+=( --exclude=tmp/ )
  ex+=( --exclude=log/ )
  ex+=( --exclude=chat_uploads/ )
  ex+=( --exclude=reports/ )
  ex+=( --exclude=toolchain/ )
  # Runtime-required front-end libraries (never delete even if a release omits them).
  ex+=( --exclude=web/static/vendor/ )
  ex+=( --exclude=dist/ )
  ex+=( --exclude=target/ )
  ex+=( --exclude=build/ )
  ex+=( --exclude=.build/ )
  ex+=( --exclude=node_modules/ )
  ex+=( --exclude=empsec )
  ex+=( --exclude=empsec.exe )
  ex+=( --exclude='*.exe' )
  ex+=( --exclude='*.db' )
  ex+=( --exclude='*.db-wal' )
  ex+=( --exclude='*.db-shm' )
  ex+=( --exclude='*.log' )
  ex+=( --exclude='*.backup' )
  ex+=( --exclude='*.bak' )
  ex+=( --exclude='*.tar.gz' )
  ex+=( --exclude='*.b64' )
  ex+=( --exclude='_github_pat.txt' )

  if [[ "$SYNC_ASSETS" -eq 1 ]]; then
    # Let official tools/roles/skills files through, but keep every locally added
    # asset that has no counterpart in the incoming source. rsync --delete would
    # otherwise wipe user recipes/roles/skills on upgrade.
    local -a user_assets=()
    local d entry base rel
    for d in tools roles skills; do
      [[ -d "$ROOT_DIR/$d" && -d "$new_src_dir/$d" ]] || continue
      while IFS= read -r -d '' entry; do
        rel="${entry#./}"
        if [[ ! -e "$new_src_dir/$d/$rel" ]]; then
          user_assets+=( "$d/$rel" )
        fi
      done < <(cd "$ROOT_DIR/$d" && find . -type f -print0 2>/dev/null || true)
      while IFS= read -r -d '' entry; do
        base="${entry#./}"
        base="${base%/}"
        base="${base##*/}"
        if [[ ! -e "$new_src_dir/$d/$base" ]]; then
          user_assets+=( "$d/$base/" )
        fi
      done < <(cd "$ROOT_DIR/$d" && find . -mindepth 1 -maxdepth 1 -type d -print0 2>/dev/null || true)
    done
    for entry in "${user_assets[@]}"; do
      ex+=( "--exclude=/$entry" )
    done
    if [[ ${#user_assets[@]} -gt 0 ]]; then
      info "--sync-assets: protecting ${#user_assets[@]} locally added asset path(s)."
    fi
    info "--sync-assets: official tools/roles/skills updates enabled."
  else
    ex+=( --exclude=tools/ )
    ex+=( --exclude=roles/ )
    ex+=( --exclude=skills/ )
  fi

  if [[ "$PRESERVE_VENV" -eq 1 ]]; then
    ex+=( --exclude=venv/ )
  fi
  if [[ -d "$KNOWLEDGE_BASE_DIR" ]]; then
    ex+=( --exclude=knowledge_base/ )
  fi

  if [[ "$DRY_RUN" -eq 1 ]]; then
    info "DRY-RUN: listing rsync changes only (no files touched)..."
    rsync -a --delete --dry-run --itemize-changes "${ex[@]}" "${new_src_dir}/" "${ROOT_DIR}/"
    return 0
  fi

  info "Syncing sources (rsync --delete, user data and binaries protected)..."
  rsync -a --delete "${ex[@]}" "${new_src_dir}/" "${ROOT_DIR}/"
  chmod +x "${ROOT_DIR}/upgrade.sh" "${ROOT_DIR}/run.sh" 2>/dev/null || true
}

restore_binary() {
  # Restore ${BINARY_NAME}.old over the live binary (used on failed start).
  local live="${ROOT_DIR}/${BINARY_NAME}" old="${ROOT_DIR}/${BINARY_NAME}.old"
  if [[ ! -f "$old" ]]; then
    err "Rollback failed: ${BINARY_NAME}.old not found."
    return 1
  fi
  cp -f "$old" "$live" && chmod 755 "$live"
  info "Rolled back to previous binary from ${BINARY_NAME}.old."
  return 0
}

rebuild_binary() {
  if ! have_cmd go; then
    err "Go not found. Cannot rebuild. Install Go or omit --rebuild."
    exit 1
  fi
  local live="${ROOT_DIR}/${BINARY_NAME}"
  local staged="${ROOT_DIR}/${BINARY_NAME}.new"
  local old="${ROOT_DIR}/${BINARY_NAME}.old"
  info "Rebuilding ${BINARY_NAME} (go build -trimpath -ldflags='-s -w')..."
  rm -f "$staged"
  ( cd "$ROOT_DIR" && GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" \
      go build -trimpath -ldflags="-s -w" -o "$staged" ./cmd/server ) || {
    err "Build failed. The previous binary is still in place; check the build log above."
    rm -f "$staged"
    exit 1
  }
  chmod +x "$staged"
  if [[ "$SMOKE" -eq 1 ]]; then
    if ! smoke_test_binary "$staged"; then
      err "Smoke test failed; previous binary kept. Use --no-smoke to bypass (not recommended)."
      rm -f "$staged"
      exit 1
    fi
  else
    warn "Smoke test skipped via --no-smoke."
  fi
  # Only overwrite the rollback point after the new binary passes all checks.
  if [[ -f "$live" ]]; then
    cp -p "$live" "$old"
    info "Previous binary saved as ${BINARY_NAME}.old for rollback."
  fi
  mv -f "$staged" "$live"
  chmod 755 "$live"
  info "Binary rebuilt and staged (previous version available as ${BINARY_NAME}.old)."
}

main() {
  ensure_git_style_env

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --tag)
        TAG="${2:-}"; shift 2 ;;
      --branch)
        BRANCH="${2:-}"; shift 2 ;;
      --from-file)
        SOURCE_FILE="${2:-}"; shift 2 ;;
      --rebuild)
        REBUILD=1; shift 1 ;;
      --sync-assets)
        SYNC_ASSETS=1; shift 1 ;;
      --sha256)
        EXPECT_SHA256="${2:-}"; shift 2 ;;
      --no-smoke)
        SMOKE=0; shift 1 ;;
      --no-venv)
        PRESERVE_VENV=0; shift 1 ;;
      --no-stop)
        STOP_SERVICE=0; shift 1 ;;
      --force-stop)
        FORCE_STOP=1; shift 1 ;;
      --dry-run)
        DRY_RUN=1; shift 1 ;;
      --yes)
        YES=1; shift 1 ;;
      -h|--help)
        usage; exit 0 ;;
      *)
        err "Unknown parameter: $1"; usage; exit 1 ;;
    esac
  done

  if [[ -n "$TAG" && -n "$BRANCH" ]]; then
    err "--tag and --branch are mutually exclusive."
    exit 1
  fi

  if [[ -n "$EXPECT_SHA256" ]] && \
     { [[ ${#EXPECT_SHA256} -ne 64 ]] || [[ "$EXPECT_SHA256" == *[!0-9a-fA-F]* ]]; }; then
    err "--sha256 must be a 64-character hex digest."
    exit 1
  fi

  if [[ "$DRY_RUN" -eq 1 ]]; then
    YES=1
    STOP_SERVICE=0
  fi

  confirm_or_exit
  stop_service
  resolve_ref

  if [[ "$DRY_RUN" -eq 0 ]]; then
    local ts
    ts="$(date +"%Y%m%d_%H%M%S")"
    BACKUP_BASE_DIR="${BACKUP_BASE_DIR}/${ts}"
    mkdir -p "$BACKUP_BASE_DIR"

    info "Backing up into: ${BACKUP_BASE_DIR}"
    backup_config
    backup_dir_tgz "data" "$DATA_DIR"
    if [[ "$PRESERVE_VENV" -eq 1 ]]; then
      backup_dir_tgz "venv" "$VENV_DIR"
    elif [[ -d "$VENV_DIR" ]]; then
      warn "With --no-venv: removing old venv/ (run.sh will re-install Python deps)."
      rm -rf "$VENV_DIR"
    fi
    if [[ -d "$KNOWLEDGE_BASE_DIR" ]]; then
      backup_dir_tgz "knowledge_base" "$KNOWLEDGE_BASE_DIR"
    fi
    for d in tools roles skills; do
      if [[ -d "$ROOT_DIR/$d" ]]; then
        backup_dir_tgz "$d" "$ROOT_DIR/$d"
      fi
    done
  fi

  UPGRADE_TMP_DIR="$(mktemp -d)"
  trap 'rm -rf "${UPGRADE_TMP_DIR:-}" >/dev/null 2>&1 || true' EXIT

  local tarball="${UPGRADE_TMP_DIR}/source.tar.gz"
  if [[ -n "$SOURCE_FILE" ]]; then
    info "Copying local source package..."
    cp -f "$SOURCE_FILE" "$tarball"
    tar -tzf "$tarball" >/dev/null 2>&1 || { err "Not a valid gzip tarball: ${SOURCE_FILE}"; exit 1; }
  else
    local short_ref="${TAG:-${BRANCH:-$DEFAULT_BRANCH}}"
    local url1="https://codeload.github.com/${GITHUB_REPO}/tar.gz/${REF}"
    local url2="https://api.github.com/repos/${GITHUB_REPO}/tarball/${short_ref}"
    info "Downloading source package: ${url1}"
    if ! download_tarball "$url1" "$tarball"; then
      warn "codeload failed (or blocked). Falling back to GitHub API: ${url2}"
      if ! download_tarball "$url2" "$tarball"; then
        err "Could not download a valid source tarball. Check network, GITHUB_REPO, or use --from-file."
        exit 1
      fi
    fi
  fi

  if ! verify_tarball_sha256 "$tarball"; then
    exit 1
  fi

  info "Extracting source package..."
  tar -xzf "$tarball" -C "$UPGRADE_TMP_DIR"

  local extracted_dir
  extracted_dir="$(ls -d "${UPGRADE_TMP_DIR}"/*/ 2>/dev/null | head -n 1 || true)"
  if [[ -z "$extracted_dir" || ! -f "${extracted_dir}/run.sh" || ! -f "${extracted_dir}/go.mod" ]]; then
    err "run.sh / go.mod not found in the extracted package. Refusing to sync."
    exit 1
  fi

  sync_code "$extracted_dir"

  if [[ "$DRY_RUN" -eq 1 ]]; then
    info "Dry-run complete. No files changed, service untouched, no backup written."
    exit 0
  fi

  if [[ "$REBUILD" -eq 1 ]]; then
    rebuild_binary
  else
    info "Binary preserved (static assets / agent cards / tools need no rebuild)."
    info "If Go sources changed, re-run with --rebuild or rebuild manually."
  fi

  # Only write a real version tag into config.yaml; branch rolling updates keep
  # the existing version field untouched.
  if [[ -n "$TAG" && -f "$CONFIG_FILE" ]]; then
    info "Updating config.yaml version field to: ${TAG}"
    update_config_version "$TAG"
  fi

  info "Upgrade complete. Starting service..."
  if start_service; then
    info "Upgrade complete and service verified healthy."
    return 0
  fi

  err "Upgrade FAILED: service did not become healthy."
  if [[ "$REBUILD" -eq 1 && -f "${ROOT_DIR}/${BINARY_NAME}.old" ]]; then
    if restore_binary; then
      warn "Retrying service start with the previous binary..."
      if start_service; then
        err "Recovered: previous binary restored and service healthy."
        exit 1
      fi
    fi
    err "Rollback start also failed. Manual recovery required:"
    err "  cp ${BINARY_NAME}.old ${BINARY_NAME} && systemctl restart ${SYSTEMD_UNIT}"
  elif [[ "$REBUILD" -eq 0 ]]; then
    warn "No rebuild was performed; source files were updated but the binary is unchanged."
    warn "If Go sources changed, re-run with --rebuild after fixing the startup issue."
  fi
  exit 1
}

main "$@"
