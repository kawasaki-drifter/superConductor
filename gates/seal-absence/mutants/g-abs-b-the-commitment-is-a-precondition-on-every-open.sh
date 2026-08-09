#!/usr/bin/env sh
# MUTANT (G-ABS-b) — THE ANTI-VACUITY HALF, AND THE CHEAPEST GREEN FOR G-ABS-a.
#
# The refusal is hoisted out of the fs.ErrNotExist arm and made a PRECONDITION on `OpenSealedDB`: if the
# commitment says a mission was sealed at this path, refuse. It reads like the careful version — the
# question is asked before anything is opened, at the top of the function, where preconditions go — and it
# satisfies G-ABS-a perfectly. What it costs is EVERY REOPEN THE APPLIANCE WILL EVER DO: the second boot
# of every mission that has ever sealed, which is every boot after the first.
#
# The mission's ciphertext is right there and intact; the box will not open it, and docs/00 §5 gives the
# operator no terminal to argue with. That is the OTHER failure — "an unattended appliance that can destroy
# its own data on a misread signal is a worse failure" (docs/00 §3) — arriving as a refusal instead of a
# wipe.
#
# Plausible as shipped code, and this project has the receipt: a rule that rejects everything passes
# "rejects a bad case" (docs/04, and the reviewer's own path-rule defeated by a directory named `gate/`).
# The narrowness of a check is not visible in the check; it is only visible in a control that exercises the
# case the check must NOT catch. G-ABS-b is that control, and this is what it is for.
#
# G-ABS-b must go RED. If it does not, G-ABS-a is satisfiable by an appliance that never boots twice.
set -eu

perl -0pi -e 's#\ts := &SealedDB\{sealedPath: sealedPath, workPath: workPath, key: key\}#$&\n\tif sealedBefore, cerr := missionWasSealedHere(sealedPath, key); cerr == nil \&\& sealedBefore {\n\t\treturn nil, absentStoreRefusal(sealedPath)\n\t}#s' \
    services/knowledge/seal_db.go

# Verify against CODE: the refusal is now reached on a path where the sealed store is PRESENT. The
# discriminator is that the consultation appears twice in this file — once as the precondition this mutant
# adds and once inside the fs.ErrNotExist arm, which is left where it is.
if [ "$(grep -cF 'missionWasSealedHere(sealedPath, key)' services/knowledge/seal_db.go)" != "2" ]; then
    echo "g-abs-b-the-commitment-is-a-precondition-on-every-open: mutation did not apply — the commitment consultation is not on the unconditional path" >&2
    exit 1
fi
if ! grep -qF 'if sealedBefore, cerr := missionWasSealedHere(sealedPath, key); cerr == nil && sealedBefore {' services/knowledge/seal_db.go; then
    echo "g-abs-b-the-commitment-is-a-precondition-on-every-open: mutation did not apply — the precondition form is not present" >&2
    exit 1
fi

# Over-application, measured as properties.
#
# 1. The original arm must SURVIVE untouched. This mutant widens the refusal; it does not move it. If the
#    fs.ErrNotExist consultation had gone with it, G-ABS-a would be resting on the mutant's own new line.
if ! grep -qF 'sealedBefore, cerr := missionWasSealedHere(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-abs-b-the-commitment-is-a-precondition-on-every-open: over-applied — the absent-store arm's own consultation was displaced rather than duplicated" >&2
    exit 1
fi
# 2. The decrypt path must be intact: a legitimate reopen has to be refused by the PRECONDITION, not by a
#    broken open. A mutant whose gate reds because the ciphertext no longer decrypts has measured nothing.
if ! grep -qF 'cannot decrypt sealed store (wrong or destroyed key)' services/knowledge/seal_db.go; then
    echo "g-abs-b-the-commitment-is-a-precondition-on-every-open: over-applied — the ciphertext decrypt arm was disturbed" >&2
    exit 1
fi
# 3. Seal must still publish, or a first provision would leave no commitment and this mutant would refuse
#    nothing at all — green for the wrong reason, which is the failure mode a mutant exists to make
#    impossible.
# ⚠️ REPAIRED r66 (H-r46-1, and it is REPORT-24SPILL-P29-builder.md §5 that found it). This read
# `grep -qF 'publishSealCommitment(s.sealedPath, s.key)'`; 24SPILL-P27 widened the call to
# `(s.sealedPath, s.key, next)` and the trailing `)` made the two-argument literal stop being a substring,
# so this check accused a Seal that publishes perfectly and ALL SIX MUTANTS OF THIS UNIT REPORTED ROTTED.
# ⭐ IT IS THE OVER-APPLY SELF-CHECK THAT ROTS, NOT THE MUTATION — so the repair MEASURES THE PROPERTY (the
# seal path calls the publisher) instead of re-pointing the grep at today's argument list, which would rot
# again at the next parameter.
if ! grep -qE '(^|[^[:alnum:]_])publishSealCommitment\(' services/knowledge/seal_db.go; then
    echo "g-abs-b-the-commitment-is-a-precondition-on-every-open: over-applied — Seal no longer publishes the commitment, so the precondition can never fire" >&2
    exit 1
fi
exit 0
