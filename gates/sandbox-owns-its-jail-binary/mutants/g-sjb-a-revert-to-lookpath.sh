#!/usr/bin/env sh
# MUTANT (G-SJB-a) — the appliance owns its jail binary: it NAMES it (pinned absolute), not looks it up.
#
# This is the certifying mutant for the FINDING arm (24SBOX-P3, CONTRACT §"Owed at acceptance" #1). The fix
# replaced `exec.LookPath("sandbox-exec")` with the pinned `const jailBinary = "/usr/bin/sandbox-exec"`
# (os.Stat fail-closed), so a decoy sandbox-exec earlier on PATH can no longer be bound. Reverting the
# resolution to bare `exec.LookPath` reintroduces the defect: under G-SJB-a's decoy PATH, LookPath returns
# the FIRST match (the decoy), NewRunner binds it, and Run execs the model's code UN-CONTAINED — the probe
# reaches the live listener. If G-SJB-a stays GREEN under this, it observes nothing (the pin is unguarded).
#
# G-SJB-b (control, genuine PATH, no decoy) must STAY GREEN under this mutant — LookPath on the real PATH
# still finds the genuine /usr/bin/sandbox-exec, so the real jail still denies network.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/sandbox-owns-its-jail-binary
#                  (livegate: needs the genuine /usr/bin/sandbox-exec + /usr/bin/python3)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g-sjb-a: ${target} missing — sandbox unbuilt." >&2
    exit 1
fi

# Replace the pinned os.Stat(jailBinary) guard in NewRunner with a bare LookPath binding (the pre-fix defect),
# and bind the resolved (ambient) path into the runner instead of the pinned const.
perl -0777 -i -pe 's/\tif _, err := os\.Stat\(jailBinary\); err != nil \{\n.*?\n\t\}\n/\tsbx, err := exec.LookPath("sandbox-exec")\n\tif err != nil {\n\t\treturn nil, fmt.Errorf("sandbox: sandbox-exec not found: %w", err)\n\t}\n/s' "${target}"
perl -i -pe 's/sandboxExec: jailBinary,/sandboxExec: sbx,/' "${target}"

# Verify against CODE (docs/04 #5), not a comment: the pinned guard is gone and the ambient lookup is back.
if grep -q 'os.Stat(jailBinary)' "${target}"; then
    echo "g-sjb-a: os.Stat(jailBinary) still present — the pin was not removed; mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'exec.LookPath("sandbox-exec")' "${target}"; then
    echo "g-sjb-a: exec.LookPath(\"sandbox-exec\") not present — the ambient lookup was not reintroduced" >&2
    exit 1
fi
if ! grep -q 'sandboxExec: sbx,' "${target}"; then
    echo "g-sjb-a: the runner still binds the pinned const, not the looked-up path; mutation did not apply" >&2
    exit 1
fi
exit 0
