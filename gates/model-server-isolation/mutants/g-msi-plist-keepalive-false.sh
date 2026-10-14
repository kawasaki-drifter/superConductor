#!/usr/bin/env sh
# MUTANT for G-MSI-plist (CONTRACT.md §2): the committed plist's top-level KeepAlive must be true —
# without it the appliance-owned agent can exit once and silently stop isolating the appliance from the
# host's shared Ollama forever (the test's own stated reason, g_msi_test.go).
#
# THE DEFECT: KeepAlive flips to false. A single crash or exit of the bundled agent then permanently
# re-exposes the appliance to whatever the host's shared ollama serve is doing — exactly the starvation
# incident 24SERVE-P2 exists to prevent, just delayed past the first process exit.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/packaging/launchagents/com.superconductor.ollama.plist"

if ! grep -qF '<key>KeepAlive</key>' "${f}"; then
  echo "mutant g-msi-plist-keepalive-false: KeepAlive key not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/(<key>KeepAlive<\/key>\s*)<true\s*\/>/${1}<false\/>/' "${f}"

if ! grep -qF '<false/>' "${f}" || ! grep -B1 -A0 '<false/>' "${f}" | grep -qF '<key>KeepAlive</key>'; then
  echo "mutant g-msi-plist-keepalive-false: KeepAlive was not flipped to false — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the plist's top-level KeepAlive is now false"
