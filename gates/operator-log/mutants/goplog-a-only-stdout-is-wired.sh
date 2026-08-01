#!/usr/bin/env sh
# MUTANT (G-OPLOG-a) — HALF THE FIX. Only stdout is wired: `c.Stdout, c.Stderr = s.diag, s.diag`
# becomes `c.Stdout, c.Stderr = s.diag, nil`, so fd 1 reaches the daemon's sink and fd 2 is the null
# device again.
#
# THE DEFECT IS SHIPPABLE AND IS THE MOST LIKELY ONE OF THE THREE. Wiring stdout and forgetting
# stderr looks fixed from every direction a human checks it: the supervised child's normal output
# lands in the file, `tail -f` shows a running service, and the ONLY thing lost is the stream a Go
# service writes its diagnostics to. `log.Printf` writes to fd 2 by default and all 26 sites in
# cmd/scd use it, so this mutant loses precisely the messages 24OPLOG-P1 is about while leaving
# behind a log file that proves the fix "works".
#
# It is also the mutant that makes the gate's per-descriptor loop mean something: a G-OPLOG-a that
# asked about "the child's output" as one thing, or that stopped at the first descriptor it liked,
# would be green here. G-OPLOG-a must go RED on fd 2 and stay quiet about fd 1 — the failure text
# names which descriptor. G-OPLOG-b also reds, on markerErr alone; the .gate asserts the descriptor
# arm, and b's half is recorded in REVIEW-24SPILL-P1-oplog-accept.md §2 rather than claimed here.
set -eu

perl -pi -e 's#^\tc\.Stdout, c\.Stderr = s\.diag, s\.diag$#\tc.Stdout, c.Stderr = s.diag, nil#' cmd/superd/main.go

# Verify against CODE: stderr must be nil and stdout must still be wired — a mutation that dropped
# both would be the "as it shipped" mutant wearing this one's name, and would certify the wrong thing.
if grep -qF 'c.Stdout, c.Stderr = s.diag, s.diag' cmd/superd/main.go; then
    echo "goplog-a-only-stdout-is-wired: mutation did not apply — the assignment is unchanged" >&2
    exit 1
fi
if ! grep -qF 'c.Stdout, c.Stderr = s.diag, nil' cmd/superd/main.go; then
    echo "goplog-a-only-stdout-is-wired: mutation did not apply — stdout+nil-stderr line absent" >&2
    exit 1
fi
exit 0
