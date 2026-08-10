#!/usr/bin/env sh
# MUTANT (G-RBK-d) — ⭐ `Store.Query`, THE OPERATOR'S TRANSPARENCY READ, COMES OFF THE SEAM AND HANDS SQLITE'S
# OWN SENTENCE BACK.
#
# `gates/seal-readback/CONTRACT.md` §2 P4 and `24SPILL-P38` (P-f). `docs/00` §5, verbatim: *"no terminal,
# ever. Not in the recovery UI, NOT IN AN ERROR MESSAGE, not as a stack trace leaking through a failure
# path."* `Query` returns `queryRecordRows`' error unchanged instead of through `withheldEngineWords`.
#
# WHY A REAL PERSON SHIPS THIS: this is what shipped, and it is what `Query` looked like for the whole life
# of the store — `return s.queryRecordRows(ctx, q)` is the shape the function had before the seam existed and
# the shape every other reader in the package still has. The seam is ONE line at ONE return; a refactor that
# extracts a helper, an `errors.Join` added for a second failure, a merge that takes "theirs" — any of them
# removes it, nothing in `go vet` or the type system notices, and the function still returns exactly the rows
# it is supposed to.
#
# ⚠️ AND THE PAIR IS THE REASON THIS IS THE SHARPEST OF THE THREE READERS: over `24SPILL-P38`'s payload this
# call returns 57 of the 60 rows the mission appended TOGETHER WITH the error. So the leak arrives on a call
# that partly SUCCEEDED — a caller that logs the error and serves the rows publishes a short audit trail and
# `database disk image is malformed (11)` at the same time.
#
# WHAT IT COSTS: the operator of a dark, unattended box with no terminal is handed a database engine's
# diagnostic about b-tree pages. It names no act they can take, nothing that happened to their box, and no
# route back — and `unopenableSealedMission`, the sentence the product already wrote for exactly this, is
# never reached because the box OPENED.
set -eu
f=services/knowledge/store.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	out, err := s.queryRecordRows(ctx, q)
	return out, withheldEngineWords(roleRecord, err)
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P38 (P-f)): the read's own error is the truest thing this store knows about the
	// failure, and the caller is the one that decides what to do with it.
	return s.queryRecordRows(ctx, q)
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return out, withheldEngineWords(roleRecord, err)' "${f}")" -ne 1 ]; then
    echo "g-rbk-d-the-operators-record-read-hands-over-the-engines-words: Query's seam return is not in" >&2
    echo "    ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
# ⚠️ COUNT THE SEAM BEFORE AND AFTER, DO NOT MATCH IT (H-r10-1's COUNT COLLISION class): withheldEngineWords
# is called at more than one site in this file, so a bare grep afterwards would report success over an
# unapplied mutation.
before="$(grep -cF 'withheldEngineWords(' "${f}")"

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
if grep -qF 'return out, withheldEngineWords(roleRecord, err)' "${f}"; then
    echo "g-rbk-d-the-operators-record-read-hands-over-the-engines-words: THE MUTATION DID NOT APPLY —" >&2
    echo "    Query is still on the seam (docs/04 #3)." >&2
    exit 1
fi
after="$(grep -cF 'withheldEngineWords(' "${f}")"
if [ "${after}" -ne "$((before - 1))" ]; then
    echo "g-rbk-d-the-operators-record-read-hands-over-the-engines-words: the seam count went ${before} ->" >&2
    echo "    ${after}; exactly one call site was to be removed." >&2
    exit 1
fi
if ! grep -qF 'return s.queryRecordRows(ctx, q)' "${f}"; then
    echo "g-rbk-d-the-operators-record-read-hands-over-the-engines-words: the unseamed return did not land." >&2
    exit 1
fi
# ⭐ THE CITING PATH STAYS ON THE SEAM. This mutant is about ONE reader; if Retrieve came off too, a red
# would no longer say which call site the arm can see.
if ! grep -qF 'return out, withheldEngineWords(roleCorpus, err)' "${f}"; then
    echo "g-rbk-d-the-operators-record-read-hands-over-the-engines-words: Retrieve's seam was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-d-the-operators-record-read-hands-over-the-engines-words: the mutated tree DOES NOT BUILD," >&2
    echo "    so any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
