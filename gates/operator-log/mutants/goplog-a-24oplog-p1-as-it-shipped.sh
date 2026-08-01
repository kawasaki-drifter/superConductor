#!/usr/bin/env sh
# MUTANT (G-OPLOG-a) — 24OPLOG-P1 EXACTLY AS IT SHIPPED, and it shipped for four rounds. The spawn
# leaves BOTH of the child's descriptors unassigned: `c.Stdout, c.Stderr = s.diag, s.diag` becomes
# `_ = s.diag`, so the sink is still opened, still owned by the daemon, still in the struct — and
# never reaches the child. os/exec then opens /dev/null for fd 1 and fd 2, which is not "inherit":
# it is a discard the caller cannot see, and the prover measured it as `dev=200 ino=336 Character
# Device` through this very call.
#
# THIS IS A REAL, SHIPPABLE DEFECT AND WAS ONE: a refactor that carries a diagnostic sink into a
# struct field and forgets the one line that hands it to the child leaves every log.Printf in the
# supervised service written to nothing — including "BOOT SWEEP FAILED (24STAGE-P1) — a PRIOR
# mission's plaintext may still be readable" and "OPERATOR ZEROIZE AUTHORISED BUT INCOMPLETE
# (24ZERO-P2)", the honest-failure self-disclosures of two HIGH rows. A fail-safe that announces
# "I may have failed" into the null device reports success.
#
# `_ = s.diag` keeps the field referenced so cmd/superd STILL BUILDS — a mutant that only breaks the
# compile tests the compiler, not the gate. G-OPLOG-a must go RED on BOTH fd 1 and fd 2 (each equal
# to the live /dev/null control the child reads in the same instant). G-OPLOG-b goes red too, on both
# markers; that is not this mutant's assertion and is recorded here rather than claimed by the .gate.
set -eu

perl -pi -e 's#^\tc\.Stdout, c\.Stderr = s\.diag, s\.diag$#\t_ = s.diag#' cmd/superd/main.go

# Verify against CODE, not against the comment above it: the descriptors must no longer be handed over.
if grep -qF 'c.Stdout, c.Stderr = s.diag, s.diag' cmd/superd/main.go; then
    echo "goplog-a-24oplog-p1-as-it-shipped: mutation did not apply — the assignment is still present" >&2
    exit 1
fi
if ! grep -qF '_ = s.diag' cmd/superd/main.go; then
    echo "goplog-a-24oplog-p1-as-it-shipped: mutation did not apply — the replacement line is absent" >&2
    exit 1
fi
exit 0
