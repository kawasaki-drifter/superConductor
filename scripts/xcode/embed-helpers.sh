#!/bin/bash
# embed-helpers.sh — final build phase of the superConductor (shell) target. The shell is the outer app;
# this phase drops the helper executables the bundle carries into Contents/MacOS/ so the finished
# superConductor.app holds FOUR executables (shell + scd + superd + recovery).
#
#   - scd is a NESTED .app (Contents/MacOS/scd.app) — it needs its OWN embedded provisioning profile so
#     AMFI authorises its keychain-access-group for Secure-Enclave DEK custody (a bare Contents/MacOS
#     helper is SIGKILLed). scd.app is built + signed by its own Xcode target; here it is COPIED verbatim,
#     never re-signed (that would break its profile-backed signature).
#   - superd and the recovery shell are bare helpers, copied + signed with a plain hardened-runtime
#     signature (no keychain group — only scd needs it, §2.4).
# The outer app is sealed by Xcode's own CodeSign, which runs after this phase.
#
#   SC_HELPER_ENTITLEMENTS — optional entitlements plist for superd/recovery (unset = sign without).
# When signing is disabled (unsigned structural build), it copies only.
set -euo pipefail

macos_dir="${TARGET_BUILD_DIR:?}/${EXECUTABLE_FOLDER_PATH:?}"   # superConductor.app/Contents/MacOS
built="${BUILT_PRODUCTS_DIR:?}"

echo "embed-helpers.sh: embedding helpers into $macos_dir"
mkdir -p "$macos_dir"

sign_one() {
  local path="$1" entitlements="$2"
  if [ "${CODE_SIGNING_ALLOWED:-NO}" != "YES" ] || [ -z "${EXPANDED_CODE_SIGN_IDENTITY:-}" ]; then
    echo "embed-helpers.sh: signing disabled — copied $(basename "$path") unsigned"
    return 0
  fi
  local args=(--force --options runtime --timestamp
              --sign "${EXPANDED_CODE_SIGN_IDENTITY}")
  [ -n "$entitlements" ] && args+=(--entitlements "$entitlements")
  echo "embed-helpers.sh: codesign $(basename "$path") ${entitlements:+with $(basename "$entitlements")}"
  /usr/bin/codesign "${args[@]}" "$path"
}

# scd.app — nested app carrying the keychain-access-group entitlement for SE custody.
# Copy the whole bundle, then re-sign with the outer identity + scd's own entitlements so the
# outer app's CodeSign step seals a consistent CDHash. Without re-signing here, the outer
# seal records scd.app's CDHash at copy-time, but any modification (e.g. Xcode post-processing)
# causes `codesign --verify --deep` to report 'file modified'.
[ -d "$built/scd.app" ] || { echo "embed-helpers.sh: expected $built/scd.app not found (did the scd target build?)" >&2; exit 4; }
rm -f "$macos_dir/scd"        # drop any stale bare-scd from an earlier build shape
rm -rf "$macos_dir/scd.app"
/bin/cp -R "$built/scd.app" "$macos_dir/scd.app"
sign_one "$macos_dir/scd.app" "${SRCROOT}/packaging/entitlements/scd.entitlements"
echo "embed-helpers.sh: embedded + re-signed scd.app"

# self-knowledge.db — the appliance's own pre-built documentation store (docs/00 §6, TASKS.md
# "Self-knowledge corpus" arc). Built by build-scd-app.sh's phase into BUILT_PRODUCTS_DIR; copied
# into Contents/RESOURCES, which is where a bundle's non-code payload belongs.
#
# NOT Contents/MacOS. That is a CODE directory: codesign requires every file in it to be signable as
# code, and a .db is not, so the outer CodeSign step fails the WHOLE bundle with "code object is not
# signed at all ... In subcomponent: .../Contents/MacOS/self-knowledge.db" (measured 2026-08-25 —
# the arc's spec said "beside scd.app, not into Contents/Resources" and had it exactly backwards).
#
# The signature still covers it: CodeSign seals Contents/Resources into the bundle's CodeResources
# manifest by digest, which is the correct integrity mechanism for data — the file is tamper-evident
# without having to be a Mach-O.
[ -f "$built/self-knowledge.db" ] || { echo "embed-helpers.sh: expected $built/self-knowledge.db not found (did the scd target's build phase run?)" >&2; exit 4; }
resources_dir="${TARGET_BUILD_DIR:?}/${UNLOCALIZED_RESOURCES_FOLDER_PATH:?}"
mkdir -p "$resources_dir"
rm -f "$macos_dir/self-knowledge.db"   # drop any stale copy from the earlier, unsignable placement
/bin/cp -f "$built/self-knowledge.db" "$resources_dir/self-knowledge.db"
echo "embed-helpers.sh: embedded self-knowledge.db into Contents/Resources"

# superd + recovery — bare helpers, copy + sign.
for h in superd superConductorRecovery; do
  src="$built/$h"
  [ -f "$src" ] || { echo "embed-helpers.sh: expected helper '$src' not found (did its target build?)" >&2; exit 4; }
  dst="$macos_dir/$h"
  /bin/cp -f "$src" "$dst"
  sign_one "$dst" "${SC_HELPER_ENTITLEMENTS:-}"
done

echo "embed-helpers.sh: Contents/MacOS now holds:"
ls -1 "$macos_dir"

# The governed LaunchAgent plists (§2.3): embed at Contents/Library/LaunchAgents/ where SMAppService
# looks for them. Committed, bundle-relative artifacts — copied verbatim, never rewritten.
contents_dir="$(dirname "$macos_dir")"                 # superConductor.app/Contents
agents_dir="$contents_dir/Library/LaunchAgents"
src_agents="${SRCROOT:?}/packaging/launchagents"
mkdir -p "$agents_dir"
for plist in "$src_agents"/com.superconductor.superd.plist "$src_agents"/com.superconductor.recovery.plist; do
  [ -f "$plist" ] || { echo "embed-helpers.sh: missing governed plist '$plist'" >&2; exit 5; }
  /bin/cp -f "$plist" "$agents_dir/"
done
echo "embed-helpers.sh: embedded LaunchAgent plists:"
ls -1 "$agents_dir"
