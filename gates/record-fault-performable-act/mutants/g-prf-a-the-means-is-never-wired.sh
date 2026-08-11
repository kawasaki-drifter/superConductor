#!/usr/bin/env sh
# MUTANT (G-PRF-a, CONTRACT §1 §5) — 🚨 THE ACT EXISTS, THE FLAG EXISTS, AND THE CHANNELS NEVER HAND IT OVER.
#
# `recordRepairStore` is never set on the unsealed branch, so `s.recordRepairStore == ""` and BOTH channels
# take the sealed-configuration sentence: they name the two acts, they say the command "is not available in
# this configuration", and they carry NO `SC-REPAIR-ACT:` line. The repair is built, shipped, dispatched and
# unreachable by the operator who needs it.
#
# ⭐ THIS IS `24REC-P15` ITSELF, REPRODUCED AS ONE DELETED ASSIGNMENT. The finding was never "the code cannot
# do it" — `record_chain.go` could always authenticate a walked count. It was that an operator holding only
# what the appliance said had no way to reach it. `CONTRACT.md` §1 puts the whole property in the second
# clause: **the means must be on the channel that names it.**
#
# WHY A REAL PERSON SHIPS THIS: the assignment sits inside one arm of a two-arm `if` about mission keys, twelve
# lines from `provisionSealedStore`, and every test of the repair itself — `go test ./cmd/scd -run
# TestP15RecordRepairSentence`, and every direct invocation of `-repair-record-anchor` — passes unchanged,
# because the act is perfect. Only a box in the fault state, read by an operator, can tell.
#
# ⚠️ AND NOTE WHAT DOES *NOT* GO RED: the surviving sentence is TRUE about a sealed box and merely false about
# this one, so nothing that greps prose can see it. `G-PRF-a` sees it because it carries out what it was handed
# and then asks the surface for the mission (CONTRACT §5: the marker is how an arm FINDS the line and never how
# an arm grades it).
#
# WHAT IT COSTS: exactly what `24REC-P15` cost — the appliance's only non-destructive remedy has no means, the
# 503 stays after the restart it prescribes, and five surfaces refuse permanently over one damaged cell.
set -eu
f=cmd/scd/main.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
		// AND ON THIS BOX THE RECORD REPAIR IS PERFORMABLE, SO THE REFUSALS BELOW MAY HAND IT OVER
		// (24REC-P15, gates/record-fault-performable-act). It is set HERE — inside the branch that decided
		// what kind of store this is — rather than derived later from `sealed == nil`, so that the fact the
		// two channels publish is the fact this line established.
		recordRepairStore = storePath
GOEOF
cat >"${new}" <<'GOEOF'
		// MUTANT g-prf-a-the-means-is-never-wired (24REC-P15): the assignment that arms the record-repair
		// command on an unsealed box is gone. The act, the flag and the dispatch are all still here; the
		// channels that name the act now take the "not available in this configuration" branch and hand the
		// operator no command at all.
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'recordRepairStore = storePath' "${f}")" -ne 1 ]; then
    echo "g-prf-a-the-means-is-never-wired: the wiring this mutant deletes —" >&2
    echo "    \`recordRepairStore = storePath\` — is not in ${f} exactly once. Re-author it." >&2
    exit 1
fi
if ! grep -qF 'recordRepairStore: recordRepairStore}' "${f}"; then
    echo "g-prf-a-the-means-is-never-wired: the server no longer carries recordRepairStore, so deleting the" >&2
    echo "    assignment is not the defect this mutant claims to be. Re-author it." >&2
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

# --- Verify against CODE, never against the comment ---------------------------------------------------
if grep -qF 'recordRepairStore = storePath' "${f}"; then
    echo "g-prf-a-the-means-is-never-wired: THE MUTATION DID NOT APPLY — the assignment is still in ${f}" >&2
    echo "    (docs/04 #3: a mutant that mutates nothing and reports success)." >&2
    exit 1
fi
if ! grep -qF 'MUTANT g-prf-a-the-means-is-never-wired' "${f}"; then
    echo "g-prf-a-the-means-is-never-wired: the replacement block is not in ${f}." >&2
    exit 1
fi
if [ "$(grep -cF 'recordRepairStore := ""' "${f}")" -ne 1 ]; then
    echo "g-prf-a-the-means-is-never-wired: the declaration that leaves this box UNARMED is not present" >&2
    echo "    exactly once, so the mutated box may not take the no-command branch at all." >&2
    exit 1
fi
