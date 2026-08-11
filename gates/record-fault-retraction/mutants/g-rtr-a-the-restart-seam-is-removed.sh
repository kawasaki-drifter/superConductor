#!/usr/bin/env sh
# MUTANT (G-RTR-a) — THE BOOT SEAM GOES, AND WITH IT THE ONLY ACT THE APPLIANCE NAMES THAT WORKS.
#
# WHAT IS DELETED. `main`'s call to `attestRecord` — `main.go:607`, the seam `rtrActs` maps the act
# *"restart the appliance"* to. The clearing writer survives, and so does the other seam
# (`provision_ingest.go:201`, the destructive act), so the state can still be cleared — by re-provisioning,
# and by nothing else. The appliance goes on printing a remedy whose first two acts now reach nothing at all.
#
# ⭐ WHY THIS IS THE MUTANT AND NOT THE OBVIOUS ONE. Deleting the WRITER would be caught by the arm's
# `NOTHING CLEARS IT` branch, which is loud. This deletes a CALL SITE and leaves the census non-empty — the
# quiet version. What catches it is the arm's LAST check: an act in the table claiming a seam that is not
# there. That check is the half most easily left out of a census (it asks the question in the direction the
# table is wrong, not the direction the code is), and without it `G-RTR-b` would go on driving a restart
# against an appliance that no longer re-asks the question, and report whatever that box happened to answer.
#
# WHY A REAL PERSON SHIPS IT. `24REC-P5`'s finding was a detector with no production caller. This is that
# state restored by one deletion — and there is a standing reason to make it: `VerifyRecord` walks the WHOLE
# chain at every boot, on the critical path of a box under launchd KeepAlive that `main`'s own comments call
# *"not expected to restart"*. "Move the record check off the boot path" is a performance change somebody
# writes on purpose, and every other gate in this arc grades what the appliance SAYS about a fault, not
# whether the boot still asks.
#
# ANCHOR: the call expression itself — code, not prose. `attestRecord` appears in FIVE comments in this file
# and a post-check that counted the bare name would be checking the builder's paragraphs (`docs/04` #5).
# `s.attestRecord(` occurs exactly ONCE in `main.go`, and that once is this line.
#
# EXPECTED RED: G-RTR-a — "1 act(s) in rtrActs claim a clearing seam that is NOT THERE: "restart the
# appliance" claims a clearing seam in main.go".
set -eu
f=cmd/scd/main.go

n="$(grep -cF -- 's.attestRecord(context.Background(), store)' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-the-restart-seam-is-removed: expected exactly one boot-time call to attestRecord in ${f};" >&2
    echo "    found ${n}. The seam moved or was rewritten — re-author this mutant against it." >&2
    exit 1
fi
n="$(grep -cF -- 's.attestRecord(' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-a-the-restart-seam-is-removed: ${f} holds ${n} calls to attestRecord, not 1. This mutant" >&2
    echo "    removes THE seam the restart act claims; with more than one it would remove only some of it." >&2
    exit 1
fi

# ⚠️ ONE LINE, AND NOT /x. The whole statement line goes, blank-line placement unchanged.
perl -0pi -e 's{\n\ts\.attestRecord\(context\.Background\(\), store\)\n}{\n}s;' "${f}"

# VERIFY AGAINST CODE. The CALL must be gone — not the comment above it, which stays and goes on describing
# a check that no longer happens. That divergence is the mutation's point and must not be mistaken for it
# not having landed.
n="$(grep -cF -- 's.attestRecord(' "${f}" || true)"
if [ "${n}" -ne 0 ]; then
    echo "g-rtr-a-the-restart-seam-is-removed: ${n} call(s) to attestRecord survive in ${f}; the deletion" >&2
    echo "    did not land." >&2
    exit 1
fi
if ! grep -qF -- 'func (s *server) attestRecord(' "${f}"; then
    echo "g-rtr-a-the-restart-seam-is-removed: the clearing writer itself is gone from ${f}. This mutant" >&2
    echo "    must remove the SEAM and leave the writer, or it reds on the wrong branch of the census." >&2
    exit 1
fi
if ! grep -qF -- 's.recordFault.Store(nil)' "${f}"; then
    echo "g-rtr-a-the-restart-seam-is-removed: the clearing store is gone from ${f}. Same reason." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-a-the-restart-seam-is-removed: ${f} does not parse after the mutation." >&2
    exit 1
fi
