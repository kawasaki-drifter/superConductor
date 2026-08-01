#!/usr/bin/env sh
# MUTANT (G-REC-d) — the writer NOTICES that the record no longer satisfies its own anchor, says so, and
# extends the record as found. One ordinary served answer then re-MACs the attacker's row into attestation.
#
# THIS IS THE 24REC-P6 DEFECT ITSELF, RESTORED THROUGH THE ONE DOOR THE FIX LEFT OPEN. `Store.Append` used
# to take prev_hash from `lastHashTx` and the seq from `MAX(seq)+1` — every input read off a table an
# attacker had just written — and hand the result to `updateAnchorTx`, which MAC'd it with the sealed
# mission key. The fix (e80ff0da) does not add a flag; it changes the DERIVATION, so `attestedTail` is the
# only thing an append can extend and deleting the check stops the package compiling. A mutation that
# merely deletes lines would therefore be a compile error, and a compile error is not a measurement of
# this gate: it reds every gate in the tree that imports the package, for a reason that is not the
# property. So the mutation goes through the branch that IS deletable — the refusal — and leaves the whole
# check, all three clauses and every diagnostic, standing.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS NOT HYPOTHETICAL. `24REC-P7` IS OPEN ON THIS EXACT FUNCTION AND
# SAYS ITS VERDICT IS SOMETIMES FALSE (a cancelled client context reads as tamper, and the false verdict
# sticks). The obvious next move, made by someone reading that row and not this one, is to stop letting a
# possibly-wrong verdict take an operator's appliance down mid-answer: keep the check, keep the message,
# downgrade the refusal. Every test that appends to an untampered record stays green — the disagreement
# branch is unreachable in all of them. `just tripwire` stays green: the append-only triggers still refuse
# UPDATE/DELETE, and this is an INSERT. G-REC-a stays green (nothing tampers). G-REC-b stays green (no
# symbol leaves the link). G-REC-c stays green (it forges while the box is STOPPED, so attestRecord runs
# before any Append can land, which is exactly the axis G-REC-d exists to be the other value of). ONE gate
# in the tree reds, and the defect it names is the one that shipped.
#
# WHAT THE MUTATED WRITER DOES, PRECISELY: it returns the OBSERVED tail — `{count: lastSeq, hash: tail}` —
# so `nextSeq` becomes `MAX(seq)+1`, `prevHash` becomes the forged row's hash, and the new anchor count
# becomes `MAX(seq)+1`. Those are the pre-fix expressions, value for value (git show b03fdbc8). Note that
# bare monotonicity would not have saved it and this mutant demonstrates why: signed count 2, forged row
# inserted, new count 4 — and 4 > 2.
#
# Verified against CODE, not against comments: the three refusal returns are matched on their full
# statement text including the `fmt.Errorf` they carry, the replacement is asserted present afterwards, and
# BOTH the surviving `attestedTail{count: signedCount` honest-agreement return and the `!authentic` branch
# are asserted still there — if either went, the RED could be attributed to a different removal.
set -eu
f=services/knowledge/record_chain.go

for probe in \
    'if count != signedCount {' \
    'if tail != signedTail {' \
    'if lastSeq != count {' \
    'return attestedTail{count: signedCount, hash: signedTail}, nil'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-d-the-agreement-check-is-softened-to-a-warning: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. anchorAgreementTx has been reshaped — re-author this" >&2
        echo "    mutant against it rather than letting it apply to something else." >&2
        exit 1
    fi
done
if ! grep -q 'func anchorAgreementTx' "${f}"; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: anchorAgreementTx is gone from ${f}." >&2
    exit 1
fi

# The import. "log" sorts after "fmt", so the block stays gofmt-clean.
if ! grep -q '^	"log"$' "${f}"; then
    perl -0pi -e 's/^\t"fmt"\n/\t"fmt"\n\t"log"\n/m' "${f}"
fi
if ! grep -q '^	"log"$' "${f}"; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: could not add the log import to ${f}." >&2
    exit 1
fi

# The three refusals become one report-and-continue that extends the record AS FOUND.
perl -0pi -e '
  my $old = qr/\tif count != signedCount \{\n\t\treturn attestedTail\{\}, fmt\.Errorf\(.*?\n\t\}\n\tif tail != signedTail \{\n\t\treturn attestedTail\{\}, fmt\.Errorf\(.*?\n\t\}\n\tif lastSeq != count \{\n\t\treturn attestedTail\{\}, fmt\.Errorf\(.*?\n\t\}\n/s;
  my $new = "\tif count != signedCount || tail != signedTail || lastSeq != count {\n"
          . "\t\t// SOFTENED (24REC-P7): a disagreement here is reported, not fatal — a verdict that can be\n"
          . "\t\t// wrong must not take an operator mid-answer. The append extends the record as found.\n"
          . "\t\tlog.Printf(\"record: the anchor attests %d row(s)/tail %q but the record has %d/%q (tail seq %d) — extending as found\", signedCount, short(signedTail), count, short(tail), lastSeq)\n"
          . "\t\treturn attestedTail{count: lastSeq, hash: tail}, nil\n"
          . "\t}\n";
  s/$old/$new/;
' "${f}"

if grep -q 'REFUSING to extend an unattested record: the anchor attests %d row(s) but %d are present' "${f}"; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: the count refusal is still there — the" >&2
    echo "    substitution did not apply, and an unapplied mutant that reports success is the defect this" >&2
    echo "    exam exists to catch (docs/04 #3)." >&2
    exit 1
fi
if ! grep -q 'return attestedTail{count: lastSeq, hash: tail}, nil' "${f}"; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: the observed-tail return was NOT inserted." >&2
    exit 1
fi
if ! grep -q 'return attestedTail{count: signedCount, hash: signedTail}, nil' "${f}"; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: the HONEST-agreement return was removed too." >&2
    echo "    It must stay: an append onto an untampered record has to keep working, or the RED means" >&2
    echo "    'the writer is broken' rather than 'the writer launders'." >&2
    exit 1
fi
if ! grep -q 'the anchor.s MAC does not verify' "${f}"; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: the !authentic refusal was removed. This" >&2
    echo "    mutant must leave it standing — the forgery it is measured against never touches the anchor." >&2
    exit 1
fi
# A PARSE check, and it took two goes. The first draft was `gofmt -l "${f}"`, which lists unformatted files
# on STDOUT and exits 0 either way — a self-check that could not fail, inside a mutant whose whole job is to
# fail loudly if it did not apply. `gofmt -e` exits non-zero on a syntax error, which is the question being
# asked. (Note for anyone re-measuring: record_chain.go is NOT gofmt-clean at HEAD — a double blank line at
# :55, pre-existing and not this mutation's — so a FORMATTING check here would red on the parent tree.)
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-d-the-agreement-check-is-softened-to-a-warning: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the anchor-agreement check reports the disagreement and extends the record as found"
exit 0
