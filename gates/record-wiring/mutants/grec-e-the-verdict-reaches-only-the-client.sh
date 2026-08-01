#!/usr/bin/env sh
# MUTANT (G-REC-e) — THE 24REC-P8 DEFECT ITSELF, RESTORED. The writer still detects the tamper, still
# composes the whole sentence, still refuses to extend the record, and still hands that sentence to the
# client that happened to be asking. It simply never becomes the appliance's state: `recordFault` stays nil,
# so `recordBacked` keeps admitting /v1/transparency and /v1/worthalook, and the operator's log carries
# nothing.
#
# THIS IS A LITERAL REVERT OF THE FIX'S CALL SITE (git show 112712a1 — `return st.Append(ctx, e)` is the
# parent's whole body from `st == nil` onward), so it is not a hypothetical defect: it is the one that
# shipped, that the prover measured live at e80ff0da, and that OPEN-FINDINGS graded HIGH.
#
# WHY A REAL PERSON SHIPS IT, beyond "it is what was there". The verb already streams the sentence to the
# caller and the boot verifier already publishes at the seam it owns; from inside `recordEnvelope` the
# publish reads like a duplicate of work two other places do. That is exactly the reasoning that left it out
# the first time.
#
# WHAT MUST STAY STANDING, and each is checked below, because a RED attributed to the wrong removal is worth
# nothing:
#   - `publishRecordFault` itself, still called by `attestRecord`. If the whole publish helper went, G-REC-c
#     would red too (the boot verdict would stop being published) and one mutation would red two gates.
#   - the refusal in `anchorAgreementTx`. Deleting THAT is G-REC-d's mutant; the tamper must still be
#     DETECTED here, or the RED means "the writer stopped noticing" rather than "the writer kept it to
#     itself", and G-REC-e's own INCONCLUSIVE branch (a clean serve over a forged record) would fire.
#   - `ErrRecordUnattested`, still carried by the six refusals. The sentinel is the discrimination arm 1
#     guards; this mutant is about the publish, not about the discrimination (see
#     grec-e-any-write-path-error-publishes).
#
# EXPECTED RED: arms 2 AND 3 — the surfaces serve the forgery 200 on the running box, and the log delta
# names no verdict. Arm 1 stays green (nothing publishes, so nothing false publishes either), which is the
# right shape: arm 1 is a control in the green direction and this mutation is not the failure it watches.
set -eu
f=cmd/scd/main.go

for probe in \
    'err := st.Append(ctx, e)' \
    'if err != nil && errors.Is(err, knowledge.ErrRecordUnattested) {' \
    'func (s *server) publishRecordFault(detected string, err error) {'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "grec-e-the-verdict-reaches-only-the-client: expected exactly one occurrence of" >&2
        echo "    '${probe}' in ${f}; found ${n}. recordEnvelope has been reshaped — re-author this" >&2
        echo "    mutant against it rather than letting it apply to something else." >&2
        exit 1
    fi
done

# The whole publish, and the comment that explains it, become the parent's one-line body.
perl -0pi -e '
  my $old = qr/\terr := st\.Append\(ctx, e\)\n\tif err != nil && errors\.Is\(err, knowledge\.ErrRecordUnattested\) \{\n.*?\n\t\}\n\t\/\/ The error is returned UNCHANGED\..*?\n\t\/\/ it is simply no longer the only party that gets it\.\n\treturn err\n/s;
  s/$old/\treturn st.Append(ctx, e)\n/;
' "${f}"

if grep -q 's.publishRecordFault("the appliance' "${f}"; then
    echo "grec-e-the-verdict-reaches-only-the-client: the WRITER's publish is still there — the" >&2
    echo "    substitution did not apply, and an unapplied mutant that reports success is the defect this" >&2
    echo "    exam exists to catch (docs/04 #3)." >&2
    exit 1
fi
if ! grep -q '	return st.Append(ctx, e)' "${f}"; then
    echo "grec-e-the-verdict-reaches-only-the-client: the bare Append return was NOT inserted." >&2
    exit 1
fi
if ! grep -q 'func (s \*server) publishRecordFault(detected string, err error) {' "${f}"; then
    echo "grec-e-the-verdict-reaches-only-the-client: publishRecordFault was removed. This mutant must" >&2
    echo "    leave it standing: attestRecord calls it, so removing it reds G-REC-c as well and one" >&2
    echo "    mutation reddening two gates attributes to neither." >&2
    exit 1
fi
if ! grep -q 's.publishRecordFault("the BOOT-TIME verifier' "${f}"; then
    echo "grec-e-the-verdict-reaches-only-the-client: the BOOT-TIME publish was removed too. It must stay:" >&2
    echo "    G-REC-c and G-REC-d read it, and G-REC-e's own control reads a clean baseline log." >&2
    exit 1
fi
if ! grep -q 'ErrRecordUnattested' services/knowledge/record_chain.go; then
    echo "grec-e-the-verdict-reaches-only-the-client: the sentinel is gone from record_chain.go. This" >&2
    echo "    mutant does not touch the DETECTION — the tamper must still be detected and refused, or the" >&2
    echo "    gate reports INCONCLUSIVE (a clean serve over a forged record) instead of reddening." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "grec-e-the-verdict-reaches-only-the-client: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the writer's tamper verdict goes to the asking client and nowhere else"
exit 0
