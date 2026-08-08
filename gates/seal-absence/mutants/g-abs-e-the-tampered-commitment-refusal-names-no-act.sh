#!/usr/bin/env sh
# MUTANT (G-ABS-e) — THE REFUSAL THAT NAMES A CAUSE AND NO ACT. 24SPILL-P26, restored at one site.
#
# The recovery sentence is stripped from the branch a commitment that does not open under this mission's key
# lands on — the Decrypt arm of `missionWasSealedHere`. That is the exact pre-fix state at 2804337b for the
# shape the prover measured: 96 random bytes planted at `store.db.mission` by any writer of the run dir, on
# a box that has never been provisioned, ⇒ DID NOT SERVE, permanently, with the refusal naming only the
# artefact that caused it. The other three branches keep their route, so the mutation is a REGRESSION AT ONE
# SITE and not a repeal of the fix — which is the shape a real one takes.
#
# ⭐ A FIX AT ONE SITE IS A HYPOTHESIS ABOUT A CLASS, run backwards: the fix was applied to four returns
# because the class is what matters, and this mutant asks whether the exam can still see the class losing a
# member. A future refusal added to this function with no recovery sentence is the same defect and the same
# red.
#
# ⭐ A REFUSAL THAT NAMES A CAUSE AND NO ACT IS HOW A FAIL-CLOSED BECOMES A BRICK. The refusal itself is NOT
# touched: fail-closed over a path that may hold a sealed mission is CONTRACT.md §2's deliberate choice and
# it is right. What the mutation removes is the operator's way out — and two ROUTINE operator flows land
# here, re-missioning a run directory and key rotation, on a box docs/00 §5 gives no terminal.
#
# G-ABS-e must go RED. G-ABS-a/-b/-c/-d must NOT: none of them plants a foreign commitment, which is the
# whole reason this arm was added to a frozen unit.
set -eu

# ⚠️ THE LINE BREAK AND ITS INDENT LIVE OUTSIDE \Q...\E. The `\n%s` in the middle of the pattern is
# DIFFERENT: that one is inside the Go string literal, so the source really does contain a backslash and an
# `n`, and \Q quoting the backslash is what makes it match. Both spellings appear in one pattern here, which
# is exactly the trap.
perl -0pi -e 's#\Q"same as for an absent one — refuse, never degrade to open (24SPILL-P24).\n%s", path, derr, sealedPath,\E\n\t\t\t\QcommitmentRecoveryRoute(sealedPath))\E#"same as for an absent one — refuse, never degrade to open (24SPILL-P24)", path, derr, sealedPath)#s' \
    services/knowledge/seal_commitment.go

# Verify against CODE. The refusal must still be there — the mutant removes the ACT, not the refusal — and
# it must no longer carry the route.
if ! grep -qF 'does not open under this mission'"'"'s "+' services/knowledge/seal_commitment.go; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: mutation broke the wrong thing — the does-not-decrypt refusal itself must survive" >&2
    exit 1
fi
if ! grep -qF 'refuse, never degrade to open (24SPILL-P24)", path, derr, sealedPath)' services/knowledge/seal_commitment.go; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: mutation did not apply — the does-not-decrypt branch still ends with a recovery route" >&2
    exit 1
fi
# Counted, not matched. `commitmentRecoveryRoute(sealedPath))` appears at four call sites before this
# mutation and must appear at three after it — a bare -qF would report success on the three survivors and
# certify a mutation that never landed (H-r10-1's COUNT COLLISION class). The `))` is deliberate: it counts
# CALL SITES and not the definition line or the doc comment above it.
if [ "$(grep -cF 'commitmentRecoveryRoute(sealedPath))' services/knowledge/seal_commitment.go)" != "3" ]; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: mutation did not apply cleanly — expected exactly three surviving recovery-route call sites, so either nothing landed or more than one branch was stripped" >&2
    exit 1
fi

# Over-application, measured as properties.
# The recovery sentence itself must survive — this mutant removes ONE call, never the function; a deleted
# helper would red the arm for a reason indistinguishable from a build break.
if ! grep -qF 'func commitmentRecoveryRoute(sealedPath string) string {' services/knowledge/seal_commitment.go; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: over-applied — the recovery sentence was deleted rather than dropped from one branch" >&2
    exit 1
fi
# The absent-store branch is G-ABS-e's own CONTROL. If it lost its route the arm would fail in SETUP and
# would have measured its own extractor rather than the product.
if ! grep -qF 'func absentStoreRefusal(' services/knowledge/seal_commitment.go && ! grep -rqF 'func absentStoreRefusal(' services/knowledge/; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: over-applied — the absent-store refusal was disturbed; it is this arm's control" >&2
    exit 1
fi
# And the fail-closed decision itself must be untouched: the mutant's claim is about the MESSAGE, so a box
# that stopped refusing would red this arm for the opposite reason.
if ! grep -qF 'return nil, absentStoreRefusal(sealedPath)' services/knowledge/seal_db.go; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: over-applied — the boot no longer refuses an absent sealed store" >&2
    exit 1
fi
if ! grep -qF 'sealedBefore, cerr := missionWasSealedHere(sealedPath, key)' services/knowledge/seal_db.go; then
    echo "g-abs-e-the-tampered-commitment-refusal-names-no-act: over-applied — the commitment is no longer consulted" >&2
    exit 1
fi
exit 0
