#!/usr/bin/env sh
# MUTANT (G-KS-e, arm 2 — THE ORDINARY COLLISION, THE FLOOR) — THE SET THE RECORD'S CLAIM IS RESOLVED
# AGAINST STOPS BEING THE SET THE CALL RETURNS, AND EVERY RECORD FALLS SILENT.
#
# `kept` — the projection of the partition that pass 2b resolves against — keeps EVERY admitted label
# instead of only the shown ones. The switch below is untouched, so the chunks the model sees and the
# known-set the call returns do not change by one entry: the ONLY thing that moves is what the resolver is
# asked against while the record is being composed.
#
# AND THAT IS ENOUGH TO DESTROY THE RECORD, WHICH IS THE POINT. With `[X]` still in `kept`, a citation of
# `[X]` has TWO candidates in that set — itself and `X` — so `ResolveCitation` REFUSES, exactly as
# `24GROUND-P3` requires it to. `survivorFound[i]` goes false, the honest-silence branch fires, and the
# record for the most ordinary collision there is says the chunk that keeps its place CANNOT BE NAMED. It
# can: `ResolveCitation("[X]", known)` against the set the call actually returned is `("X", true)`.
#
# THIS IS THE DIVERGENCE THE BUILDER'S OWN §2 TABLE CLAIMS IS GATED, AND NOTHING HAD FIRED IT. b43 argued
# that projecting `kept` from `shown` is safe because both directions of a disagreement are ARMS rather than
# arguments — `kept ⊋ known` reds `G-KS-d` arm 1, `kept ⊊ known` reds `G-KS-e` arm 1(b) and arm 2. The
# argument is sound and the first half of it is WRONG ABOUT WHICH ARM: over-wide `kept` does not make the
# record name a chunk that went, it makes the record name NOBODY, and `G-KS-d` arm 1 is a PROHIBITION that
# naming nobody discharges perfectly. It is arm 2 of THIS gate that catches it. A claim in a report is not
# evidence; this is the measurement, and it lands one gate over from where the report put it.
#
# IT IS A REAL SHIPPABLE DEFECT AND NOT AN EXAM TRICK. `kept` is three lines of projection guarded by a
# closure whose comment argues at length that it must not become a second decision; "the resolver's codomain
# should be everything we admitted" is a plausible misreading of that comment, and the resulting silence
# looks like the honest-silence branch working. The operator sees a refusal that refuses to say anything.
#
# ONE ANCHOR. `shown` keeps a reader (the partner clause), so nothing else has to move.
set -eu

f="services/guard/known_set.go"
[ -f "${f}" ] || { echo "g-ks-e-keep-the-dropped-in-kept: ${f} missing" >&2; exit 1; }

RE_PROJ='for _, label := range labels \{\n\t\tif shown\(label\) \{\n\t\t\tkept\[label\] = true\n\t\t\}\n\t\}'
if [ "$(RE="${RE_PROJ}" perl -0ne 'my $n = () = /$ENV{RE}/g; print "$n\n"' "${f}")" != "1" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: the projection of the known-set is not where this mutant expects" >&2
    echo "                                 it — ROTTED" >&2
    exit 1
fi
# `shown` must keep a reader after the projection stops using it, or the tree fails to build for a reason
# that is not the defect. That reader is the silence branch's collision-partner clause.
if [ "$(grep -cF '!shown(canonicalOf[i])' "${f}")" != "1" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: the shown-predicate has no second reader, so this mutation would" >&2
    echo "                                 leave the tree uncompilable — ROTTED" >&2
    exit 1
fi

RE="${RE_PROJ}" \
perl -0pi -e 's/$ENV{RE}/for _, label := range labels {\n\t\tkept[label] = true \/\/ MUTANT g-ks-e-keep-the-dropped-in-kept\n\t}/' "${f}"

grep -qF 'MUTANT g-ks-e-keep-the-dropped-in-kept' "${f}" || {
    echo "g-ks-e-keep-the-dropped-in-kept: marker absent" >&2; exit 1; }
# THE SUBSTITUTION LANDED WHERE IT WAS AIMED.
if [ "$(grep -cF 'if shown(label) {' "${f}")" != "0" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: the projection guard survived — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'kept[label] = true' "${f}")" != "1" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: the unguarded projection was not written exactly once" >&2
    exit 1
fi
# GUARD THE DIFF, AND HERE IT IS THE WHOLE CLAIM OF THE MUTANT: THE PARTITION ITSELF DOES NOT MOVE. If the
# switch changed, this would red G-KS-a or G-KS-f and would certify a property three gates over. `known`,
# the context and `dropped` are all written by the switch and the switch is untouched.
if ! grep -qF 'known[admitted[i].label] = true' "${f}"; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — the known-set assignment was disturbed" >&2
    exit 1
fi
if ! grep -qF 'context.WriteString(admitted[i].line)' "${f}"; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — the context assembly was disturbed" >&2
    exit 1
fi
if ! grep -qF 'case derived[i]:' "${f}"; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — the drop branch was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if grounding.DerivedFrom(admitted[i].label, other) {' "${f}"; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — the collision predicate was disturbed" >&2
    exit 1
fi
# The RECORD's composition must be untouched — both clauses, the escaping and the resolution — or the red
# would belong to one of the silencing mutants instead of to this one.
if [ "$(grep -cF '+ named +' "${f}")" != "2" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — a clause that names the survivor was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'strconv.Quote(survivor[i])' "${f}")" != "1" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — the escaping of the named id was disturbed" >&2
    exit 1
fi
if [ "$(grep -cF 'survivor[i], survivorFound[i] = grounding.ResolveCitation(c.ID, kept)' "${f}")" != "1" ]; then
    echo "g-ks-e-keep-the-dropped-in-kept: over-applied — the resolver is no longer asked, which would make" >&2
    echo "                                 this g-ks-d-name-the-partner rather than this mutant" >&2
    exit 1
fi
if ! buildout=$(go build ./services/guard/ ./cmd/scd/ 2>&1); then
    echo "g-ks-e-keep-the-dropped-in-kept: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
exit 0
