#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
EMPSec launcher wrapper.

Purpose: inject MEMORY_MCP_TOKEN into the child process environment only.
The token is read from CherryStudio's local sqlite at runtime, never written
to any config file, never printed, never passed on the command line.

Preflight checks are intentionally strict: they turn a confusing runtime
panic into an actionable message. Output is ASCII-only to avoid Windows
console codepage issues.

Usage:
    python run_with_token.py            # plain HTTP (default)
    python run_with_token.py --https    # HTTPS (self-signed cert)
"""

import json
import os
import sqlite3
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
EXE = ROOT / "empsec.exe"
CFG = ROOT / "config.yaml"
TOKEN_DB = Path(r"C:/Users/HP/AppData/Roaming/CherryStudio/Data/cherrystudio.sqlite")
STUB_MARKER = b"Binary was compiled with 'CGO_ENABLED=0'"


def fail(msg):
    print("[precheck] " + msg, file=sys.stderr)
    sys.exit(1)


# --- 1) binary checks -------------------------------------------------------
if not EXE.exists():
    fail("empsec.exe not found. Build first: go build -o empsec.exe cmd/server/main.go")

with EXE.open("rb") as f:
    blob = f.read()
if STUB_MARKER in blob:
    fail(
        "This exe is a CGO_ENABLED=0 stub build: go-sqlite3 is non-functional,\n"
        "  so database init will fail at startup. A C compiler (MinGW-w64 gcc) is required.\n"
        "  Fix: install/add gcc to PATH, then rebuild with:\n"
        "      set CGO_ENABLED=1\n"
        "      go build -o empsec.exe cmd/server/main.go\n"
        "  (Alternative: switch to a pure-Go sqlite driver -- code change, needs sign-off.)"
    )

# --- 2) config checks (cloud KB is OPTIONAL, never a startup prerequisite) --
if not CFG.exists():
    print("[precheck] config.yaml missing; the binary will create it from config.example.yaml on first start.")
else:
    text = CFG.read_text(encoding="utf-8", errors="replace")
    if "memory-mcp" not in text:
        print("[precheck] WARNING: config.yaml has no memory-mcp server -> cloud KB will NOT be mounted.")
        print("           Merge the external_mcp block from L0_external_mcp_片段.yaml (lines 18-44).")
    if "${MEMORY_MCP_TOKEN}" not in text and "Authorization" in text:
        print("[precheck] WARNING: Authorization may hold a literal token. Keep it as ${MEMORY_MCP_TOKEN}.")

# --- 3) token: memory only --------------------------------------------------
if not TOKEN_DB.exists():
    fail("token source not found: " + str(TOKEN_DB))
con = sqlite3.connect(str(TOKEN_DB))
row = con.execute("SELECT headers FROM mcp_server WHERE name='agent-memory'").fetchone()
con.close()
if not row:
    fail("agent-memory entry not found in CherryStudio sqlite")
auth = json.loads(row[0]).get("Authorization", "")
token = auth[7:].strip() if auth.lower().startswith("bearer ") else auth.strip()
if not token:
    fail("empty Authorization value")

env = os.environ.copy()
env["MEMORY_MCP_TOKEN"] = token  # process memory only
# Override the retrieval source here if needed (config file stays untouched):
# env["MEMORY_MCP_URL"] = "http://resource.emp233.top:16666/mcp"

mode = "--https" if "--https" in sys.argv else "--http"
print("[launch] MEMORY_MCP_TOKEN injected (memory only, not written to disk or printed)")
print("[launch] cwd=" + str(ROOT) + "  mode=" + mode)
print("[launch] open " + ("http" if mode == "--http" else "https") + "://127.0.0.1:8080/")
print("[launch] first run prints the generated admin password in this console")
try:
    subprocess.run([str(EXE), mode, "-config", "config.yaml"], cwd=str(ROOT), env=env)
except KeyboardInterrupt:
    print("\n[stopped]")
