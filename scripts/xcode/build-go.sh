#!/bin/bash
# build-go.sh — invoked by the scd / superd Xcode targets to produce the Go executable that the bundle
# embeds in Contents/MacOS/. It invokes the EXISTING Go build (docs/00 §6 row 2026-07-27: "external-build
# targets invoking the EXISTING Go builds"); it does NOT reinvent scd/superd's build.
#
# It honours ${SCD_BUILD_TAGS} exactly like scripts/run.sh (docs/08 §3, verbs-substance CONTRACT D-1): if
# set, the fixture-tagged daemon builds; if UNSET (the shipping case — `xcodebuild` never sets it), the
# production binary builds and the NATSEC invariant holds mechanically (a shippable bundle cannot contain
# the fixture path). The bundle build leaves it unset by default.
#
# Usage: build-go.sh <scd|superd> [output_path]
#   output_path — where to write the binary (default $BUILT_PRODUCTS_DIR/<name>). The scd.app target passes
#                 its bundle inner exec path so the Go binary IS scd.app's profile-covered main executable.
# Env (Xcode-provided): SRCROOT, BUILT_PRODUCTS_DIR. Optional: SCD_BUILD_TAGS, SC_GO (go binary override).
set -euo pipefail

name="${1:?usage: build-go.sh <scd|superd> [output_path]}"
case "$name" in
  scd|superd) ;;
  *) echo "build-go.sh: unknown Go target '$name' (expected scd or superd)" >&2; exit 2 ;;
esac

# Resolve the go binary — Xcode's build PATH is minimal and usually omits the Go install dir.
resolve_go() {
  if [ -n "${SC_GO:-}" ] && [ -x "${SC_GO}" ]; then echo "${SC_GO}"; return; fi
  if command -v go >/dev/null 2>&1; then command -v go; return; fi
  for c in "$HOME/.local/go/bin/go" /usr/local/go/bin/go /opt/homebrew/bin/go "$HOME/go/bin/go"; do
    [ -x "$c" ] && { echo "$c"; return; }
  done
  echo "build-go.sh: cannot find the 'go' binary (set SC_GO to its path)" >&2
  exit 3
}
GO="$(resolve_go)"

srcroot="${SRCROOT:?SRCROOT must be set by Xcode}"
out="${2:-${BUILT_PRODUCTS_DIR:?BUILT_PRODUCTS_DIR must be set by Xcode}/$name}"
cd "$srcroot"

echo "build-go.sh: building ./cmd/$name with $("$GO" version) tags='${SCD_BUILD_TAGS:-<none>}' -> $out"
mkdir -p "$(dirname "$out")"
if [ -n "${SCD_BUILD_TAGS:-}" ]; then
  "$GO" build -tags "${SCD_BUILD_TAGS}" -o "$out" "./cmd/$name"
else
  "$GO" build -o "$out" "./cmd/$name"
fi
echo "build-go.sh: wrote $out"
