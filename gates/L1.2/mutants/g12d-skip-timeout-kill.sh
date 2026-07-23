#!/usr/bin/env sh
# MUTANT (G1.2d) — the wall-clock watchdog kills a runaway.
#
# Neuter the SIGKILL on Wall expiry: the `case <-wall.C:` arm no longer sets Timeout, kills the
# group, or breaks the loop. A 30s sleep under a 2s wall then either finishes on its own or the
# gate's own 30s ctx backstop ends the Run — outcome is NOT `timeout`, so G1.2d goes red (either on
# the outcome check or the elapsed-bound check). If the gate stayed green, it would not be observing
# the kill.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (livegate)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12d: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

perl -0777 -i -pe 's!\t\tcase <-wall\.C:\n\t\t\tkilled = Timeout\n\t\t\tkillGroup\(pid\)\n\t\t\t<-done\n\t\t\tbreak loop\n!\t\tcase <-wall.C:\n\t\t\t// MUTANT-md wall watchdog neutered\n!' "${target}"

# Verify against CODE (docs/04 #5): the marker is present AND the timeout assignment is gone.
if ! grep -q 'MUTANT-md wall watchdog neutered' "${target}"; then
    echo "g12d: the skip-timeout mutation did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if grep -q 'killed = Timeout' "${target}"; then
    echo "g12d: 'killed = Timeout' still present — the wall-kill arm was not neutered" >&2
    exit 1
fi
exit 0
