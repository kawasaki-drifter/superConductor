#!/usr/bin/env sh
# MUTANT (G-OPLOG-b) — THE PAIR. The supervisor hands its child real descriptors and never reads
# them: the assignment becomes `c.StdoutPipe()` / `c.StderrPipe()` with both read ends discarded.
#
# THIS IS THE COMMONEST WAY THIS PROPERTY IS GOT WRONG, and it is the reason the descriptor and the
# delivery are two gates and not one. The child's fd 1 and fd 2 are now pipes — NOT the null device —
# so a supervisor that checked only "is my child's stderr /dev/null?" is satisfied while every byte
# the child writes sits in a kernel buffer nobody will ever read, and is lost when the pipe is
# collected. The product's own comment at this site names this exact shape as what it forecloses;
# this mutant is that comment's claim, executed instead of read.
#
# WHAT MUST HAPPEN, and both halves are the point:
#   G-OPLOG-a stays GREEN  — the descriptors are open and are not the null device. A gate that went
#                            red here would be reporting the wrong finding.
#   G-OPLOG-b goes RED     — neither marker reaches anything the product wrote: not the daemon's own
#                            output, not any file under SUPERD_RUN_DIR.
# The .gate names only b, because a's greenness is not a red and the runner judges reds. It is
# asserted by hand at acceptance and recorded in REVIEW-24SPILL-P1-oplog-accept.md §2.
set -eu

perl -pi -e 's#^\tc\.Stdout, c\.Stderr = s\.diag, s\.diag$#\t_, _ = c.StdoutPipe()\n\t_, _ = c.StderrPipe()#' cmd/superd/main.go

# Verify against CODE: the sink must no longer be handed over, and pipes must be in its place.
if grep -qF 'c.Stdout, c.Stderr = s.diag, s.diag' cmd/superd/main.go; then
    echo "goplog-b-a-pipe-nobody-drains: mutation did not apply — the assignment is still present" >&2
    exit 1
fi
if ! grep -qF '_, _ = c.StderrPipe()' cmd/superd/main.go; then
    echo "goplog-b-a-pipe-nobody-drains: mutation did not apply — no undrained stderr pipe" >&2
    exit 1
fi
if ! grep -qF '_, _ = c.StdoutPipe()' cmd/superd/main.go; then
    echo "goplog-b-a-pipe-nobody-drains: mutation did not apply — no undrained stdout pipe" >&2
    exit 1
fi
exit 0
