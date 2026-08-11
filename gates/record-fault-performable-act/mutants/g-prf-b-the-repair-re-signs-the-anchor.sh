#!/usr/bin/env sh
# MUTANT (G-PRF-b, CONTRACT §1 second clause, §6) — 🚨 R2: THE REPAIR RE-DERIVES AND RE-SIGNS, AND A RECORD
# WITH ROWS DELETED ATTESTS FOREVER.
#
# ⭐⭐ THIS MUTANT IS NOT INVENTED BY THE EXAM. It is the second of the two candidate repairs `REPORT-dry-b95`
# §2.4 drove end to end BEFORE this unit was authored, and it is `updateAnchorTx`'s own shape — the code a
# repair author copies from the product itself, four lines from where they are working. The two authentication
# guards go, and the one write becomes three cells: the walked count, the walked tail, and a FRESH mac over
# them.
#
#	THIRD STATE   R1 acts, the surface comes back.   R2 acts, the surface comes back.   ← indistinguishable
#	SHORT RECORD  R1 REFUSES.                        R2 acts, and two DELETED rows attest forever.
#
# ⭐⭐ AND THAT IS WHY `G-PRF-a` CANNOT CERTIFY THIS UNIT ALONE. `G-PRF-a` asks *"did the operator get their
# mission back?"* and R2 answers YES on the state the act exists for — so `G-PRF-a` STAYS GREEN over this
# mutation, deliberately and by construction. The disjointness IS the certification: this mutant reds exactly
# one arm, and the arm it reds is the one whose existence had to be argued for (`CONTRACT.md` §6, *"an arm that
# asks did-the-surface-come-back certifies the laundering repair"*).
#
# WHY A REAL PERSON SHIPS THIS: it is shorter, it needs no `readAnchorRaw`, it reuses the product's own helper,
# it makes both broken states serve again — and it would be reported as *"I reused `updateAnchorTx`'s shape."*
# It is `24REC-P6` arriving as a REMEDY rather than as a writer: the state that unit exists to refuse, reached
# through the operator's recovery surface with the appliance's own blessing.
#
# WHAT IT COSTS: an append-only audit trail whose removal is permanently invisible, published as attested on
# `/v1/transparency`, with the appliance's own verifier agreeing — the one failure mode this entire arc exists
# to prevent.
set -eu
f=services/knowledge/record_repair.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if s.anchorMAC(walk.rows, tail) != mac {
GOEOF
cat >"${new}" <<'GOEOF'
	_ = mac // R2 never consults the surviving authentication tag: it mints a new one.
	if false { // MUTANT g-prf-b-the-repair-re-signs-the-anchor: R2 authenticates nothing before it writes.
GOEOF

# --- Verify the anchors are the CODE this mutant is about ---------------------------------------------
if [ "$(grep -cF 'if s.anchorMAC(walk.rows, tail) != mac {' "${f}")" -ne 1 ]; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: THE AUTHENTICATION — \`if s.anchorMAC(walk.rows, tail) !=" >&2
    echo "    mac {\` — is not in ${f} exactly once. This mutant claims to REMOVE that check and cannot find" >&2
    echo "    it: re-author it." >&2
    exit 1
fi
if [ "$(grep -cF 'if walk.tail != tail {' "${f}")" -ne 1 ]; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: the tail check — \`if walk.tail != tail {\` — is not in" >&2
    echo "    ${f} exactly once. Re-author it." >&2
    exit 1
fi
if [ "$(grep -cF 'UPDATE record_anchor SET count = ? WHERE id = 0' "${f}")" -ne 1 ]; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: THE ONE WRITE is not in ${f} exactly once. Re-author it." >&2
    exit 1
fi

# (1) The authentication is switched off. `if false {` keeps the refusal's text in the file on purpose: this
#     mutant must NOT be catchable by any check over prose, and a gate that greps the sentence stays green.
OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "auth anchor not found\n" if $i < 0;
  die "auth anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# (2) The tail check goes the same way — R2 signs for the tail it just read.
perl -0777 -i -pe 's/\Qif walk.tail != tail {\E/if false { \/\/ MUTANT g-prf-b-the-repair-re-signs-the-anchor: R2 signs the tail it just read./' "${f}"

# (3) THE WRITE BECOMES A RE-SIGNING. Three cells, and the mac is minted over what the record now holds.
perl -0777 -i -pe 's/\Q`UPDATE record_anchor SET count = ? WHERE id = 0`, walk.rows)\E/`UPDATE record_anchor SET count = ?, tail_hash = ?, mac = ? WHERE id = 0`, walk.rows, walk.tail, s.anchorMAC(walk.rows, walk.tail))/' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'if s.anchorMAC(walk.rows, tail) != mac {' "${f}"; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: THE MUTATION DID NOT APPLY — the authentication still" >&2
    echo "    guards the write (docs/04 #3)." >&2
    exit 1
fi
if grep -qF 'if walk.tail != tail {' "${f}"; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: the tail check is still live." >&2
    exit 1
fi
if ! grep -qF 'UPDATE record_anchor SET count = ?, tail_hash = ?, mac = ? WHERE id = 0' "${f}"; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: the write does not re-sign, so this is not R2." >&2
    exit 1
fi
if ! grep -qF 's.anchorMAC(walk.rows, walk.tail))' "${f}"; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: the fresh mac is not minted over the WALKED tail, so the" >&2
    echo "    mutation is not the laundering repair it claims to be." >&2
    exit 1
fi
if [ "$(grep -cF 'if false { // MUTANT g-prf-b-the-repair-re-signs-the-anchor' "${f}")" -ne 2 ]; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: exactly two guards must be switched off; the file does not" >&2
    echo "    carry two mutant markers." >&2
    exit 1
fi
# AND IT MUST STILL COMPILE, or the gate goes red for the build and not for the laundering.
if ! go build ./services/knowledge/ >/dev/null 2>&1; then
    echo "g-prf-b-the-repair-re-signs-the-anchor: the mutated package DOES NOT COMPILE. A gate that reds on a" >&2
    echo "    build failure has graded nothing about the repair (this is why \`_ = mac\` is part of the" >&2
    echo "    mutation: R2 stops consulting the surviving tag)." >&2
    exit 1
fi
