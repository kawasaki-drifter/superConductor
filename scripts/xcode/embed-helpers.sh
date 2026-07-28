#!/bin/bash
# embed-helpers.sh — final build phase of the superConductor (shell) target. The shell is the outer app;
# this phase drops the three helper executables the bundle carries into Contents/MacOS/ so the finished
# superConductor.app holds FOUR individually-present executables (shell + scd + superd + recovery), then
# codesigns each helper (inside-out; the outer app is sealed by Xcode's own CodeSign that runs after this).
#
# scd carries the keychain-access-group entitlement (and ONLY scd — SESSION-BUNDLE-SKELETON §2.4); superd
# and the recovery shell get the plain hardened-runtime signature. Entitlement plists are passed in by env
# so signing stays declarative:
#   SC_SCD_ENTITLEMENTS      — path to scd's entitlements plist (optional; unset = sign without)
#   SC_HELPER_ENTITLEMENTS   — path to superd/recovery entitlements plist (optional)
#
# When code signing is disabled (an unsigned structural build, CODE_SIGNING_ALLOWED=NO), it copies only —
# so the 4-executable layout can be verified before signing identity is in play.
set -euo pipefail

macos_dir="${TARGET_BUILD_DIR:?}/${EXECUTABLE_FOLDER_PATH:?}"   # superConductor.app/Contents/MacOS
built="${BUILT_PRODUCTS_DIR:?}"

echo "embed-helpers.sh: embedding helpers into $macos_dir"
mkdir -p "$macos_dir"

# The three helpers, by their product name in BUILT_PRODUCTS_DIR. scd/superd come from the go-build
# targets; superConductorRecovery is the recovery tool target's product.
helpers=(scd superd superConductorRecovery)

sign_one() {
  local path="$1" entitlements="$2"
  if [ "${CODE_SIGNING_ALLOWED:-NO}" != "YES" ] || [ -z "${EXPANDED_CODE_SIGN_IDENTITY:-}" ]; then
    echo "embed-helpers.sh: signing disabled — copied $(basename "$path") unsigned"
    return 0
  fi
  local args=(--force --options runtime --timestamp=none
              --sign "${EXPANDED_CODE_SIGN_IDENTITY}")
  [ -n "$entitlements" ] && args+=(--entitlements "$entitlements")
  echo "embed-helpers.sh: codesign $(basename "$path") ${entitlements:+with $(basename "$entitlements")}"
  /usr/bin/codesign "${args[@]}" "$path"
}

for h in "${helpers[@]}"; do
  src="$built/$h"
  [ -f "$src" ] || { echo "embed-helpers.sh: expected helper '$src' not found (did its target build?)" >&2; exit 4; }
  dst="$macos_dir/$h"
  /bin/cp -f "$src" "$dst"
  if [ "$h" = "scd" ]; then
    sign_one "$dst" "${SC_SCD_ENTITLEMENTS:-}"
  else
    sign_one "$dst" "${SC_HELPER_ENTITLEMENTS:-}"
  fi
done

echo "embed-helpers.sh: embedded ${#helpers[@]} helpers:"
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
