#!/bin/bash
# build-scd-app.sh — runs in the scd (native app) target AFTER compile/link, BEFORE Xcode's CodeSign.
# It overwrites scd.app's main executable (the Swift stub from scdHost/main.swift) with the real Go scd
# binary, so Xcode signs scd.app with the Go binary as its profile-covered main executable. This is what
# lets scd hold the keychain-access-group entitlement for Secure-Enclave DEK custody without an AMFI
# SIGKILL — a bare Contents/MacOS/scd helper gets no provisioning-profile coverage and is killed at exec.
#
# It invokes the EXISTING Go build (build-go.sh, honouring SCD_BUILD_TAGS — unset = production binary).
set -euo pipefail
exec_path="${TARGET_BUILD_DIR:?}/${EXECUTABLE_PATH:?}"   # <...>/scd.app/Contents/MacOS/scd
"${SRCROOT:?}/scripts/xcode/build-go.sh" scd "$exec_path"
echo "build-scd-app.sh: scd.app main executable is now the Go scd binary ($exec_path)"
