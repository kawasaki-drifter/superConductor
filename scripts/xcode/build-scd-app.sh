#!/bin/bash
# build-scd-app.sh — runs in the scd (native app) target AFTER compile/link, BEFORE Xcode's CodeSign.
# It overwrites scd.app's main executable (the Swift stub from scdHost/main.swift) with the real Go scd
# binary, so Xcode signs scd.app with the Go binary as its profile-covered main executable. This is what
# lets scd hold the keychain-access-group entitlement for Secure-Enclave DEK custody without an AMFI
# SIGKILL — a bare Contents/MacOS/scd helper gets no provisioning-profile coverage and is killed at exec.
#
# It invokes the EXISTING Go build (build-go.sh, honouring SCD_BUILD_TAGS — unset = production binary).
#
# It also builds the self-knowledge store here (docs/00 §6, TASKS.md "Self-knowledge corpus" arc,
# step 1) — the same "already builds scd" phase, so the corpus is built at package time and its
# digest falls under the bundle signature rather than being embedded at first boot. A missing
# resident embed model fails this phase LOUDLY (build-self-knowledge.sh's own exit), not silently:
# a bundle that ships without self-knowledge must not build clean.
set -euo pipefail
exec_path="${TARGET_BUILD_DIR:?}/${EXECUTABLE_PATH:?}"   # <...>/scd.app/Contents/MacOS/scd
# 24BUILD-P1: the Xcode build system leaves the scdHost Swift stub here as a universal (x86_64+arm64)
# Mach-O; `go build -o` refuses to overwrite it in place ("exists and is not an object file"). Removing
# it first lets go build create a fresh file rather than trying to clobber a format it doesn't recognize.
rm -f "$exec_path"
"${SRCROOT:?}/scripts/xcode/build-go.sh" scd "$exec_path"
echo "build-scd-app.sh: scd.app main executable is now the Go scd binary ($exec_path)"

sk_out="${BUILT_PRODUCTS_DIR:?}/self-knowledge.db"
if command -v just >/dev/null 2>&1; then
  ( cd "${SRCROOT:?}" && just build-self-knowledge "$sk_out" )
else
  bash "${SRCROOT:?}/scripts/build-self-knowledge.sh" "$sk_out"
fi
echo "build-scd-app.sh: self-knowledge store built at $sk_out"
