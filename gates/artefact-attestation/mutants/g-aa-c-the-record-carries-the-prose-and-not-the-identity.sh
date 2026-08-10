#!/usr/bin/env sh
# MUTANT (G-AA-c) — 24LOADOUT-P7 VERBATIM: THE RECORD IS TOLD WHAT WAS ESTABLISHED AND NOT WHICH ARTEFACT.
#
# The producer gains the attestation SENTENCE — what the appliance established and to what depth, in the
# words the operator reads — and does not gain the digest. It looks like the whole of 24LOADOUT-P7: the
# record now says something about the artefact that it did not say before, and the sentence is the part a
# human reads.
#
# ⭐ AND IT IS EXACTLY WRONG, FOR THE REASON router.go's Attestation() STATES IN ITS OWN COMMENT: "It is the
# same sentence for every ask of a given artefact, deliberately: what distinguishes two artefacts served
# under one tag is Session.Model.Digest, which is an IDENTITY. Prose is not one." Two different artefacts
# rostered at the same tier under one tag produce the SAME sentence, so the record is once again unable to
# tell an honest answer from a laundered one after the fact — which is the whole of the finding.
#
# WHY A REAL PERSON SHIPS IT: the sentence is the operator-facing half and the digest is 64 hex characters
# nobody reads. Dropping the opaque field and keeping the readable one is a normal instinct, and the
# producer envelope is a surface people trim.
#
# ⚠️ NOTE THE ASYMMETRY THIS RELIES ON: G-AA-c's two artefacts are served under ONE TAG, so Model.Tier —
# and therefore the whole sentence — is identical between them. A fixture that varied the tier as well
# would go green over this, which is stated here because it is a property of the ARM and not of the fix.
#
# EXPECTED: G-AA-c RED (both artefacts serve, and the producer on the answer and on the durable record is
# byte-identical). G-AA-a and G-AA-b stay GREEN — the clock and the tier claim are untouched.
set -eu
f=services/agent/artefact.go

if [ "$(grep -cF 'p.Artefact, p.Attestation = a.Digest, a.Attestation' "${f}")" -ne 1 ]; then
    echo "g-aa-c-the-record-carries-the-prose-and-not-the-identity: expected exactly one stamp assignment" >&2
    echo "    in ${f}. Re-author against the current shape." >&2
    exit 1
fi
# THE PROPERTY BEING DESTROYED, ASSERTED FIRST — and against the OTHER file, because a stamp that writes the
# digest is only an identity if the digest reaching it is one. If cmd/scd stopped passing Session.Model.Digest
# this mutant would be removing a field that already carried nothing.
if [ "$(grep -cF 'Digest: sess.Model.Digest' cmd/scd/verbs.go)" -lt 1 ]; then
    echo "g-aa-c-the-record-carries-the-prose-and-not-the-identity: the verbs no longer hand stamp the" >&2
    echo "    session's artefact digest, so removing it from the producer removes nothing. Re-author." >&2
    exit 1
fi

old="$(mktemp)"; new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM
cat >"${old}" <<'GOEOF'
	a := from[len(from)-1]
	p.Artefact, p.Attestation = a.Digest, a.Attestation
	return p
GOEOF
cat >"${new}" <<'GOEOF'
	a := from[len(from)-1]
	// MUTANT (24LOADOUT-P7): the operator-facing fact is the attestation — what this appliance
	// established about the artefact behind these tokens, and to what depth, in one sentence. The
	// manifest digest is 64 opaque hex characters nobody reads, and it is already on the loadout.
	p.Attestation = a.Attestation
	return p
GOEOF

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

# --- Verify against CODE, both halves --------------------------------------------------------------------
if grep -qF 'p.Artefact' "${f}"; then
    echo "g-aa-c-the-record-carries-the-prose-and-not-the-identity: stamp still writes the artefact" >&2
    echo "    identity — the mutation did not apply, and an unapplied mutant reporting success is" >&2
    echo "    docs/04 #3." >&2
    exit 1
fi
# ⭐ AND THE PROSE MUST SURVIVE. A stamp that writes NOTHING is a different mutation — it is "the record was
# never told about the artefact at all", the pre-fix state, which any arm asserting a producer field would
# red. THIS mutant's whole content is that the record is told something that cannot distinguish two
# artefacts, and a self-check that only asked "is p.Artefact gone" would pass over the deletion too.
if ! grep -qF 'p.Attestation = a.Attestation' "${f}"; then
    echo "g-aa-c-the-record-carries-the-prose-and-not-the-identity: stamp no longer writes the attestation" >&2
    echo "    SENTENCE either, so this is the record being told nothing — a different, cruder defect that" >&2
    echo "    is not the one this mutant records." >&2
    exit 1
fi
if ! grep -qF 'Attestation string' "${f}"; then
    echo "g-aa-c-the-record-carries-the-prose-and-not-the-identity: the Artefact struct no longer declares" >&2
    echo "    Attestation. A red from a build failure is not a red from the gate." >&2
    exit 1
fi
