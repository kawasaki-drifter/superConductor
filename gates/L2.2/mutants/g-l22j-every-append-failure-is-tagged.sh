#!/usr/bin/env sh
# MUTANT (G-L2.2j, THE TOO-WIDE DIRECTION) — every failure on the append path is tagged as a tamper verdict.
#
# One `%w` on the transaction wrapper and `context.Canceled`, `context.DeadlineExceeded`, a closed database
# and a disk error all satisfy `errors.Is(err, ErrRecordUnattested)`. The refusals still carry it too, so
# every positive case in the gate stays green; what breaks is the discrimination, which is the whole point
# of the symbol.
#
# WHY A REAL PERSON SHIPS THIS, AND THE ROW IS OPEN. `cmd/scd`'s recordEnvelope publishes a record fault on
# this sentinel and on nothing else, and a record fault refuses /v1/transparency, /v1/worthalook and all
# three verbs for the REST OF THE BOOT — cleared only by a reboot or a re-provision, on a box with no
# terminal. The reasonable-sounding move is "the operator should know when the appliance cannot write its
# own record": tag the append path, let the publish do the rest. What the operator actually gets is an
# appliance taken down by a closed laptop. That is 24REC-P7, OPEN and MEASURED on the other caller of this
# same detector, installed at a second site — and the builder's own report (H-b47-1) says this is the exact
# wrongness nothing in gates/ could see before this gate existed.
#
# THE ORACLE ARM IS UNTOUCHED. VerifyRecord still accepts the untampered record in every negative case, so
# the gate's classification is unambiguous: it reads "the record attests AND the error claims it does not".
#
# Verified against CODE: the mutated line is Append's BeginTx wrapper, matched on its full statement text,
# and the sentinel's definition and all six refusals are asserted still present afterwards — if the
# mutation had removed one instead, the RED would attribute to the opposite defect.
set -eu
f=services/knowledge/store.go
c=services/knowledge/record_chain.go

probe='		return fmt.Errorf("knowledge: append tx %q: %w", e.ID, err)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-l22j-every-append-failure-is-tagged: expected exactly one BeginTx wrapper in ${f}; found ${n}." >&2
    echo "    Append has been reshaped — re-author this mutant against it rather than letting it apply to" >&2
    echo "    something else." >&2
    exit 1
fi
nref="$(grep -c 'ErrRecordUnattested' "${c}" || true)"
if [ "${nref}" -lt 6 ]; then
    echo "g-l22j-every-append-failure-is-tagged: expected the sentinel's definition and its refusal sites" >&2
    echo "    in ${c}; found only ${nref} mentions. Re-author against the current refusals." >&2
    exit 1
fi

perl -0pi -e '
  s/\t\treturn fmt\.Errorf\("knowledge: append tx %q: %w", e\.ID, err\)\n/\t\t\/\/ A caller cannot act on a failure it cannot classify: tag the append path so cmd\/scd sees it.\n\t\treturn fmt.Errorf("knowledge: append tx %q: %w: %w", e.ID, ErrRecordUnattested, err)\n/;
' "${f}"

if grep -qF -- "${probe}" "${f}"; then
    echo "g-l22j-every-append-failure-is-tagged: the wrapper is unchanged — the mutation did not apply," >&2
    echo "    and an unapplied mutant that reports success is the defect this exam exists to catch" >&2
    echo "    (docs/04 #3)." >&2
    exit 1
fi
if ! grep -q 'knowledge: append tx %q: %w: %w' "${f}"; then
    echo "g-l22j-every-append-failure-is-tagged: the widened wrapper was NOT inserted." >&2
    exit 1
fi
if ! grep -q 'var ErrRecordUnattested = errors.New' "${c}"; then
    echo "g-l22j-every-append-failure-is-tagged: the sentinel's DEFINITION is gone. This mutant widens" >&2
    echo "    what carries it and must never remove it — the positive cases have to stay green, or the RED" >&2
    echo "    attributes to the too-NARROW direction instead (that is the other mutant)." >&2
    exit 1
fi
if ! grep -q 'the anchor.s MAC does not verify' "${c}"; then
    echo "g-l22j-every-append-failure-is-tagged: a refusal branch was removed as well." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-l22j-every-append-failure-is-tagged: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: every append-path failure now claims the record does not attest"
exit 0
