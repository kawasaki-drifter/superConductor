#!/usr/bin/env sh
# MUTANT (G-PRF-b, CONTRACT §5 §6) — 🚨 THE ACT DECLINES, SAYS SO IN A LOG LINE NOBODY IS READING, AND EXITS 0.
#
# `runRecordAnchorRepair` returns 0 on `ErrRecordAnchorNotRepairable`. The refusal itself is untouched — every
# guard in `RepairRecordAnchor` still fires, the record is still not laundered, and the paragraph explaining
# why is still printed. Only the EXIT STATUS lies.
#
# ⭐ AND THE ARGUMENT FOR IT IS WRITTEN IN THE PRODUCT'S OWN COMMENT, WHICH IS WHY SOMEONE SHIPS IT:
# *"⭐ AND A DECLINE IS NOT A FAILURE OF THE ACT — IT IS THE ACT WORKING."* That sentence is true, and the
# conclusion someone draws from it — *so it should not exit non-zero* — is the defect. `CONTRACT.md` §5 freezes
# the other reading: exiting **0 when the repair is done and non-zero when it cannot be**, because the caller
# `record_repair.go:17` names is **a Track-B L5.6 Repair button**, and a button renders exit 0 as SUCCESS with
# no human reading the sentence underneath it.
#
# ⭐⭐ THIS IS `docs/04` #5 AT THE RECOVERY SURFACE: the appliance adjudicated, declined, and reported that it
# had put the record right. It is also `24REC-P17`'s shape one branch over — the same *"a verdict nobody can
# check is worse than a refusal"* failure, arriving through the status code instead of through the sentence.
#
# ⚠️ AND NOTE WHICH ARM DOES NOT MOVE. `G-PRF-a` stays GREEN: on the third state the act repairs and exits 0
# either way, so the whole of this mutation is invisible to the arm that asks whether the mission came back.
# The two `G-PRF-b` mutants in this directory are DISJOINT — R2 kills the refusal and keeps the exit; this one
# keeps the refusal and kills the exit — and between them they certify that `G-PRF-b` grades BOTH conjuncts of
# its own sentence rather than one of them twice.
#
# WHAT IT COSTS: an operator (or a button) is told the trail was put right; the box still refuses; and the one
# fact that would have explained it — *your record is genuinely short and this act will not paper over it* — is
# in a log line whose exit status contradicts it.
set -eu
f=cmd/scd/record_repair.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
		if errors.Is(err, knowledge.ErrRecordAnchorNotRepairable) {
			log.Printf("scd: record repair DECLINED, and the store is exactly as it was: %v", err)
		} else {
			log.Printf("scd: record repair could not run: %v", err)
		}
		return 1
GOEOF
cat >"${new}" <<'GOEOF'
		if errors.Is(err, knowledge.ErrRecordAnchorNotRepairable) {
			log.Printf("scd: record repair DECLINED, and the store is exactly as it was: %v", err)
			// MUTANT g-prf-b-a-decline-reports-success: a decline is the act WORKING, so this invocation
			// reports success. The record is not laundered and the refusal is printed in full — only the
			// status the L5.6 Repair button reads is a lie.
			return 0
		}
		log.Printf("scd: record repair could not run: %v", err)
		return 1
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if ! grep -qF 'if errors.Is(err, knowledge.ErrRecordAnchorNotRepairable) {' "${f}"; then
    echo "g-prf-b-a-decline-reports-success: the decline branch this mutant is about is not in ${f}." >&2
    echo "    Re-author it." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if ! grep -qF 'MUTANT g-prf-b-a-decline-reports-success' "${f}"; then
    echo "g-prf-b-a-decline-reports-success: THE MUTATION DID NOT APPLY (docs/04 #3)." >&2
    exit 1
fi
# THE DECLINE MUST NOW RETURN 0, AND IT IS VERIFIED AS THE WHOLE MUTATED BLOCK — the `return 0` statement
# inside the decline branch, in place, and not merely the word somewhere in the file. Comments are not evidence.
if ! NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  exit(index($c, $ENV{NEW}) >= 0 ? 0 : 1);
' "${f}"; then
    echo "g-prf-b-a-decline-reports-success: the decline branch does not RETURN 0 in place. The mutation must" >&2
    echo "    change the exit STATUS, not the prose." >&2
    exit 1
fi
# AND THE NON-DECLINE FAILURE MUST STILL BE NON-ZERO, or this mutant is a bigger change than it claims.
if ! grep -qF 'log.Printf("scd: record repair could not run: %v", err)' "${f}"; then
    echo "g-prf-b-a-decline-reports-success: the could-not-run branch is gone; re-author." >&2
    exit 1
fi
if ! go build ./cmd/scd/ >/dev/null 2>&1; then
    echo "g-prf-b-a-decline-reports-success: the mutated binary DOES NOT COMPILE, so a red gate would be" >&2
    echo "    grading the build and not the exit status." >&2
    exit 1
fi
