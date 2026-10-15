#!/usr/bin/env sh
# MUTANT for G-MSI-plist (CONTRACT.md §2): the committed plist's EnvironmentVariables.OLLAMA_HOST must
# be the EXACT value G-MSI-endpoint measures (127.0.0.1:41434) — the two gates must never drift to two
# different frozen numbers (CONTRACT.md §1's own named failure mode).
#
# THE DEFECT: the plist's own OLLAMA_HOST drifts to a different port than the one cmd/scd/endpoint.go
# actually resolves to. A bundled ollama agent bound to the wrong port serves nothing scd ever asks for
# — the exact two-unlinked-knobs shape 24SPILL-P14 already named once in this appliance.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/packaging/launchagents/com.superconductor.ollama.plist"

if ! grep -qF '<string>127.0.0.1:41434</string>' "${f}"; then
  echo "mutant g-msi-plist-host-drifts-from-frozen-port: frozen OLLAMA_HOST value not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -pi -e 's/<string>127\.0\.0\.1:41434<\/string>/<string>127.0.0.1:51434<\/string>/' "${f}"

if grep -qF '<string>127.0.0.1:41434</string>' "${f}"; then
  echo "mutant g-msi-plist-host-drifts-from-frozen-port: the frozen OLLAMA_HOST value is still present — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF '<string>127.0.0.1:51434</string>' "${f}"; then
  echo "mutant g-msi-plist-host-drifts-from-frozen-port: the drifted value was not written — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the plist's OLLAMA_HOST now drifts to 127.0.0.1:51434, away from the frozen 41434"
