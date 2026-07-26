#!/usr/bin/env bash
# Phase 10 WS4 — the PERSISTENT Secure-Enclave key on-hardware gate (the load-bearing WS4 residual).
#
# Proves, from a REAL signed .app bundle with an embedded provisioning profile carrying the Team-ID
# keychain-access-group, that a PERMANENT (keychain-persisted) SE key: (a) creates without
# errSecMissingEntitlement, (b) is non-extractable, and (c) PERSISTS ACROSS PROCESSES — by creating it in
# one process and finding+signing with it in a SECOND process of the same bundle, then deleting and
# confirming gone. This is the property the WS2 ephemeral gate structurally cannot show.
#
# WHY A PROVISIONING PROFILE IS REQUIRED (measured 2026-07-14, see OPEN-QUESTIONS D3):
#   - permanent SE key WITHOUT keychain-access-groups → errSecKeychainDenied -34018 (no group to persist in)
#   - permanent SE key WITH keychain-access-groups but NO embedded provisioning profile → AMFI SIGKILL 137
#   AMFI only honors the restricted keychain-access-groups entitlement when it is authorized by an embedded
#   provisioning profile. A FREE Apple-Development account CAN mint a "Mac Development" profile (via Xcode
#   automatic signing signed in with the Apple ID, or the developer portal) — no paid account/notarization.
#
# One-time setup (Dave, interactive — needs the Apple ID):
#   1. In Xcode: a macOS target, Team = your account's Team ID (e.g. AJSNGY33QQ — NOT the cert-CN DUQ6HW6GK5), bundle id com.superconductor.app,
#      Signing & Capabilities → + Keychain Sharing → group com.superconductor.app. Build once so Xcode
#      generates + downloads the Mac Development provisioning profile.
#   2. Find it: ls ~/Library/MobileDevice/Provisioning\ Profiles/*.provisionprofile  (or Xcode DerivedData).
#   3. Run:
#      SC_SIGN_IDENTITY="Apple Development: you@example.com (DUQ6HW6GK5)" \
#      SC_PROVISION_PROFILE="/path/to/dev.provisionprofile" \
#      SC_SE_ACCESS_GROUP="AJSNGY33QQ.com.superconductor.app" \
#      ./scripts/se-persistent-hardware-test.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
: "${SC_SIGN_IDENTITY:?set SC_SIGN_IDENTITY to your Apple Development identity}"
: "${SC_PROVISION_PROFILE:?set SC_PROVISION_PROFILE to a Mac Development .provisionprofile authorizing the keychain group}"
: "${SC_SE_ACCESS_GROUP:?set SC_SE_ACCESS_GROUP to TEAMID.com.superconductor.app}"
[ -f "$SC_PROVISION_PROFILE" ] || { echo "provisioning profile not found: $SC_PROVISION_PROFILE" >&2; exit 1; }

tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
app="$tmp/SEPersistGate.app"
mkdir -p "$app/Contents/MacOS"

echo "== build the persistent-key gate binary =="
( cd "$ROOT" && CGO_ENABLED=1 go build -o "$app/Contents/MacOS/se-persist-gate" ./packaging/se-persist-gate )

cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleExecutable</key><string>se-persist-gate</string>
  <key>CFBundleIdentifier</key><string>com.superconductor.app</string>
  <key>CFBundlePackageType</key><string>APPL</string>
</dict></plist>
PLIST
cp "$SC_PROVISION_PROFILE" "$app/Contents/embedded.provisionprofile"
cat > "$tmp/ent.plist" <<ENT
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>keychain-access-groups</key><array><string>${SC_SE_ACCESS_GROUP}</string></array>
</dict></plist>
ENT

echo "== sign the .app bundle (identity + entitlements + embedded profile) =="
codesign --force --options runtime --entitlements "$tmp/ent.plist" --sign "$SC_SIGN_IDENTITY" "$app"

bin="$app/Contents/MacOS/se-persist-gate"
echo "== (proc 1) create the permanent SE key =="
"$bin" create
echo "== (proc 2, FRESH process) find + sign with the PERSISTED key =="
"$bin" use
echo "== (proc 3) delete the key (crypto-shred) =="
"$bin" delete
echo "== (proc 4, FRESH process) confirm gone =="
"$bin" checkgone

echo
echo "PERSISTENT SE KEY GATE PASSED — permanent SE key creates (no errSecMissingEntitlement), is"
echo "non-extractable, persists across processes, and deletes. WS4 persistent-custody residual CLOSED."
