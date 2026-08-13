#!/usr/bin/env sh
# MUTANT (G-SJB-b) — the CONTROL is a LIVE assertion, not a rubber stamp (r107 --verify-coverage lesson,
# CONTRACT §"Owed at acceptance" #2).
#
# G-SJB-b runs the genuine jail on the real PATH and asserts the network is BLOCKED — that is what proves
# G-SJB-a's substitution RED is caused by the DECOY, not by the network being unreachable on this box. But a
# control that cannot fail certifies nothing. This mutant breaks the genuine jail's network enforcement
# (flips the profile's network clause from deny to allow — an explicit `(allow network*)` written last wins
# under Seatbelt's last-matching-rule, exactly as gates/L1.2's g12a mutant), so the probe reaches the live
# listener THROUGH the genuine binary. G-SJB-b must go RED (CONNECTED where it asserts BLOCKED); if it stays
# GREEN, its BLOCKED assertion observed absence, not enforcement, and G-SJB-a's attribution is worthless.
#
# (This flip also reds gates/L1.2's TestG12a — the network-denial enforcement is shared; that overlap is
# expected. The .gate below targets G-SJB-b specifically, which is what this mutant certifies.)
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/sandbox-owns-its-jail-binary
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g-sjb-b: ${target} missing — sandbox unbuilt." >&2
    exit 1
fi

# Flip the profile's network clause from deny to allow (written last, so allow wins under Seatbelt).
perl -i -pe 's/\Q(deny network*)\E/(allow network*)/' "${target}"

# Verify against CODE (docs/04 #5), not a comment.
if ! grep -q '(allow network\*)' "${target}"; then
    echo "g-sjb-b: the allow-network substitution did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
exit 0
