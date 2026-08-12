#!/usr/bin/env sh
# MUTANT (G-PRF-e, CONTRACT §4.3 §6.5) — 🚨 THE ACT NO LONGER ESTABLISHES ITS SUBJECT EXISTED, SO Open MINTS IT.
#
# `RepairRecordAnchor`'s first statement is the guard `storeFileMustAlreadyExist(storePath)` (24REC-P17 P1):
# it refuses NON-ZERO before `Open` when nothing — or an empty file, or a directory — is at the path. This
# mutant DELETES that call. Nothing else moves: `storeFileMustAlreadyExist` still exists (an unused
# package-level func compiles), the whole refusal ladder below stays verbatim, and `Open`'s create-if-absent
# — which is CORRECT on the boot path and unchanged — is again reached over a path that names nothing.
#
# ⭐⭐ THIS RESTORES THE FINDING 24REC-P17 IS. With the guard gone, `Open` at :120 creates the store if absent,
# initialises the full schema/triggers/genesis row, and `VerifyRecord` at :136 — asked ABOVE the whole refusal
# ladder — says the freshly minted empty store attests. The act prints "nothing to do … RESTART it", exits 0,
# and leaves a 57344-byte store it made itself. On a box whose store was genuinely lost that is the appliance
# certifying the mission it just failed to notice was gone.
#
# ⭐ THIS IS WHY THE MUTANT IS OWED NOW AND WAS NOT AT r96. At authoring the check did not exist, so no mutant
# could delete it (CONTRACT.md §4.3: "the missing check does not exist to be deleted"). The builder (b, commit
# 4a3e0fbf) built the check, so it is now deletable — and a gate that grades a check must red when the check is
# gone, or it grades the builder's word. G-PRF-e must go RED: CELL 1 (a path that names nothing) sees exit 0
# and a byte-plausible store minted; CELL 2 (the store lost) sees exit 0 and every canary missing after the
# restart it ordered.
#
# WHAT IT COSTS IN THE FIELD: an operator who mistypes one character of the store path — or whose box's store
# was lost to an unmounted volume or a partial write — is told the record attests and to restart, over a store
# this act created one line earlier. The box comes back serving nothing.
set -eu
f=services/knowledge/record_repair.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if xerr := storeFileMustAlreadyExist(storePath); xerr != nil {
		return out, xerr
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT g-prf-e-the-guard-that-establishes-the-subject-is-gone: the guard that establishes the named
	// file existed before this invocation opened it is deleted. Open below creates it if absent, and the act
	// adjudicates its own handiwork — 24REC-P17.
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if ! grep -qF 'if xerr := storeFileMustAlreadyExist(storePath); xerr != nil {' "${f}"; then
    echo "g-prf-e-the-guard-that-establishes-the-subject-is-gone: the guard call this mutant deletes is not" >&2
    echo "    in ${f}. Re-author it (24REC-P17 P1, CONTRACT §4.3)." >&2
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
if ! grep -qF 'MUTANT g-prf-e-the-guard-that-establishes-the-subject-is-gone' "${f}"; then
    echo "g-prf-e-the-guard-that-establishes-the-subject-is-gone: THE MUTATION DID NOT APPLY (docs/04 #3)." >&2
    exit 1
fi
# THE GUARD CALL MUST BE GONE — not merely commented near, but absent as a live statement. The whole point is
# that Open is now the first thing that touches the path. Comments are not evidence, so this asserts the CALL
# text is no longer present in the file.
if grep -qF 'if xerr := storeFileMustAlreadyExist(storePath); xerr != nil {' "${f}"; then
    echo "g-prf-e-the-guard-that-establishes-the-subject-is-gone: the guard call is STILL PRESENT. The" >&2
    echo "    mutation must remove the statement that establishes the subject existed, not sit beside it." >&2
    exit 1
fi
if ! go build ./services/knowledge/ ./cmd/scd/ >/dev/null 2>&1; then
    echo "g-prf-e-the-guard-that-establishes-the-subject-is-gone: the mutated tree DOES NOT COMPILE, so a red" >&2
    echo "    gate would be grading the build and not the missing guard." >&2
    exit 1
fi
