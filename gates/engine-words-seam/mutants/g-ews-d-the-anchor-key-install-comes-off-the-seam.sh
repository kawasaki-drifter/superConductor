#!/usr/bin/env sh
# MUTANT (G-EWS-d) — ⭐⭐ THE BUILDER'S OWED MUTANT, `CONTRACT` §6.5, AND IT IS THE BEST MUTANT IN THIS
# DIRECTORY BECAUSE IT WAS THE BUILDER'S. `REPORT-engine-words-seam-builder.md` §5 names it, argues it and —
# this is the part that matters — MEASURES it: put `Store.Append` on the seam and leave
# `Store.InstallAnchorKey` off it, and ALL THREE FROZEN ARMS STAY GREEN.
#
#	$ go test -tags gate -count=1 ./gates/engine-words-seam/
#	ok  	superconductor/gates/engine-words-seam	7.549s          <-- ALL THREE ARMS GREEN
#
# The reviewer re-measured that independently at acceptance before writing `G-EWS-d` (7.224 s, `ok`), because
# a handback taken on trust is a report and reports are not evidence. `G-EWS-d` and `CONTRACT` §2 P7 exist
# BECAUSE OF THIS MUTANT — it is not a mutant found for an arm, it is an arm written for a mutant.
#
# ⭐ WHAT IT DEMONSTRATES IS THE UNIT'S OWN LAW AT NINETY DEGREES (`H-b82-5`). The reviewer's change-log 1
# (ii) REFLECTED over the entry points, on the argument that a hand-written list is a sample of a class — and
# then §2 P2 hand-listed TWO PAGES. A property quantified over a product of two sets needs both to be
# classes, and `24SPILL-P43`'s law does not care which axis is sampled. `InstallAnchorKey`'s read refuses on
# a THIRD page, so the census was a class in one dimension and a sample in the other.
#
# WHY A REAL PERSON SHIPS THIS: ⚠️ IT IS THE FIX THE GATE ASKS FOR. Every arm is green, both of the finding's
# measured sentences are gone, `24SPILL-P43` closes, and the leak that remains is on the one method nobody
# thinks of as a reader. ⚠️ AND IT IS THE STRICTLY BETTER OF THE TWO OBVIOUS MUTANTS — reverting `Append`'s
# own seam grades an arm already known to work; this one grades the arm's DOMAIN.
#
# WHAT IT COSTS: `record keyed-marker read: database disk image is malformed (11)`, handed to the operator on
# EVERY OPEN OF EVERY KEYED STORE — every boot of every sealed mission, which puts it on the operator's path
# more often than any reader is. Measured by the builder at page 6 of an honest 60-row mission, and by
# `G-EWS-d` at page 6 of its own. `docs/00` §5: "no terminal, ever … not in an error message."
set -eu
f=services/knowledge/record_chain.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	return withheldEngineWords(roleRecord, s.ensureKeyedGenesis(context.Background()))
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P43 / CONTRACT §2 P7): the finding is about the record's READERS and its WRITER. This
	// installs a key; it is not a reader, and the two damage sites the gate drives never reach it.
	return s.ensureKeyedGenesis(context.Background())
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'return withheldEngineWords(roleRecord, s.ensureKeyedGenesis(context.Background()))' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: InstallAnchorKey's seam return is not in" >&2
    echo "    ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func (s *Store) ensureKeyedGenesis(' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: the unseamed body this mutant calls directly" >&2
    echo "    is not where it expects it." >&2
    exit 1
fi
# ⚠️ COUNT THE SEAM BEFORE AND AFTER, DO NOT MATCH IT. record_chain.go carries TWO seam call sites —
# InstallAnchorKey and VerifyRecord — which is exactly the collision that rotted
# gates/seal-readback/mutants/g-rbk-d-the-records-own-verification-*.sh (H-b82-1) when this very fix landed.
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
if grep -qF 'return withheldEngineWords(roleRecord, s.ensureKeyedGenesis(context.Background()))' "${f}"; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: THE MUTATION DID NOT APPLY —" >&2
    echo "    InstallAnchorKey is still on the seam (docs/04 #3)." >&2
    exit 1
fi
after="$(grep -cF 'withheldEngineWords(' "${f}")"
if [ "${after}" -ne "$((before - 1))" ]; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: the seam count in ${f} went ${before} ->" >&2
    echo "    ${after}; exactly one call site was to be removed." >&2
    exit 1
fi
if ! grep -qF 'return s.ensureKeyedGenesis(context.Background())' "${f}"; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: the unseamed return did not land." >&2
    exit 1
fi
# ⭐ AND THE RECORD'S VERIFICATION STAYS ON THE SEAM, in this same file. This mutant is about ONE call site:
# the whole demonstration is that the arms cannot see THIS one while seeing the others.
if ! grep -qF 'return withheldEngineWords(roleRecord, s.verifyRecord(ctx))' "${f}"; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: VerifyRecord's seam was disturbed." >&2
    exit 1
fi
# ⭐ AND THE WRITER STAYS ON THE SEAM — the point of this mutant is that the FINDING'S OWN FIX IS INTACT and
# the leak is somewhere the exam's damage never looked. If Append came off, the red would be the old finding.
if ! grep -qF 'return withheldEngineWords(roleRecord, s.appendEnvelope(ctx, e))' services/knowledge/store.go; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: Append's seam was disturbed, so a red would" >&2
    echo "    be evidence about 24SPILL-P43's original two sites and not about the domain." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-ews-d-the-anchor-key-install-comes-off-the-seam: the mutated tree DOES NOT BUILD, so any red" >&2
    echo "    is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi
