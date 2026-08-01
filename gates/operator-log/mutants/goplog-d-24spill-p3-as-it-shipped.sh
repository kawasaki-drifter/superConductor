#!/usr/bin/env sh
# MUTANT (G-OPLOG-d) — 24SPILL-P3 EXACTLY AS b49 SHIPPED IT: an unopenable diagnostic sink kills the box,
# and the one sentence explaining why goes to the null device.
#
# The whole degraded branch — the DEGRADED-SERVING message, the durable note under the run dir, and the
# fallback of the child's descriptors to superd's own stream — is replaced by the `log.Fatalf` that b49
# actually wrote. Nothing else moves: the sink is still opened at the same place, with the same mode, and
# a successful open still behaves identically. ONE VARIABLE.
#
# WHY THIS IS A REAL, SHIPPABLE DEFECT AND WAS ONE FOR A WHOLE ROUND. `log.Fatalf` on a failed open is the
# reflex, and on any box with a console it is defensible. On THIS box it is not: neither committed plist
# sets StandardErrorPath, so superd's own fd 2 IS /dev/null (H-oplog-2), and docs/00 §5 forbids a terminal
# — so the appliance exits 1 with the explanation written to nothing. Composed with launchd KeepAlive that
# is a silent boot loop: it never serves and it never says why, and the operator has no way at all to
# learn that a directory, a fifo, a permissions change or a full volume at one path stopped their box.
# The prover measured EXIT=1, no message anywhere, zero children.
#
# THE MUTANT MUST KILL BOTH ARMS, AND THAT IS WHY IT IS THIS EDIT AND NOT A SMALLER ONE. G-OPLOG-d asserts
# a DISJUNCTION — SERVE, or SAY WHY — because 24SPILL-P3 routes fail-closed-vs-degraded to the operator.
# Removing only the fallback would leave the note, and the gate would be green and RIGHT to be. So the
# defect this mutant reproduces is the one the row is actually about: NEITHER OF THEM. Anything less is a
# mutant testing the reviewer's preference rather than the contract's clause.
#
# G-OPLOG-d must go RED. G-OPLOG-a and G-OPLOG-b must stay GREEN — their runs open the sink successfully,
# so they never reach this branch, and if they go red this mutant has damaged delivery instead of the
# refusal and is not the defect it claims to be.
set -eu

perl -0777 -pi -e 's#\t\tdegraded := fmt\.Sprintf\(.*?\t\tdiag = os\.Stderr\n#\t\tlog.Fatalf("opening supervised target log: %v", err)\n#s' cmd/superd/main.go

# Verify against CODE, not against the comment above it: BOTH arms must be gone and the Fatalf present.
if grep -qF 'diag = os.Stderr' cmd/superd/main.go; then
    echo "goplog-d-24spill-p3-as-it-shipped: mutation did not apply — the SERVE arm (fallback descriptor) survives" >&2
    exit 1
fi
if grep -qF 'DEGRADED, SERVING' cmd/superd/main.go; then
    echo "goplog-d-24spill-p3-as-it-shipped: mutation did not apply — the SAY-WHY arm (the durable note) survives" >&2
    exit 1
fi
if ! grep -qF 'log.Fatalf("opening supervised target log: %v", err)' cmd/superd/main.go; then
    echo "goplog-d-24spill-p3-as-it-shipped: mutation did not apply — the shipped Fatalf is absent" >&2
    exit 1
fi
exit 0
