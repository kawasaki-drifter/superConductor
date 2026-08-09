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
#
# 🚨 RE-AUTHORED 2026-08-09 (REVIEW r70 §2) BECAUSE THIS MUTANT WAS VACUOUS AND HAD BEEN FOR 241 COMMITS.
# It mutated the BeginTx wrapper ALONE. `2cf103d3` (24REC-P9, the pinned write connection) put a wrapper
# EARLIER in Append — `knowledge: append connection %q` — and every one of this gate's three non-verdict
# failure cases (cancelled context, past deadline, closed store) now fails THERE and returns before BeginTx
# is ever called. Measured: under the old mutation all three logged `not a verdict, correctly untagged:
# knowledge: append connection …` and the gate reported PASS.
#
# ⭐ A MUTANT ROTS WHEN THE PATH TO IT MOVES, NOT ONLY WHEN ITS TEXT DOES — and `--verify-applies` CANNOT
# SEE THAT: the anchored text was still present and still applied, for 241 commits, while the mutation had
# stopped being reachable by anything the gate drives. Only `--apply-all` sees it.
#
# The repair widens the mutation to BOTH wrappers on the pre-transaction path, which is what "tag the append
# path" would actually look like, and adds a PERIMETER CENSUS below: if a THIRD `knowledge: append …`
# wrapper appears, this mutant refuses to apply rather than going quietly vacuous a third time.
set -eu
f=services/knowledge/store.go
c=services/knowledge/record_chain.go

probe='		return fmt.Errorf("knowledge: append tx %q: %w", e.ID, err)'
connprobe='		return fmt.Errorf("knowledge: append connection %q: %w", e.ID, err)'
n="$(grep -cF -- "${probe}" "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-l22j-every-append-failure-is-tagged: expected exactly one BeginTx wrapper in ${f}; found ${n}." >&2
    echo "    Append has been reshaped — re-author this mutant against it rather than letting it apply to" >&2
    echo "    something else." >&2
    exit 1
fi
nc="$(grep -cF -- "${connprobe}" "${f}" || true)"
if [ "${nc}" -ne 1 ]; then
    echo "g-l22j-every-append-failure-is-tagged: expected exactly one write-connection wrapper in ${f};" >&2
    echo "    found ${nc}. That wrapper is the one this gate's non-verdict cases actually reach, and this" >&2
    echo "    mutant is vacuous without it." >&2
    exit 1
fi
# THE PERIMETER CENSUS. This mutant is only as good as its claim to cover the failure paths the gate's
# non-verdict cases traverse. Append carries FOUR `knowledge: append …` wrappers today: `connection` and
# `tx` BEFORE the transaction body, which is where a cancelled context, a past deadline and a closed store
# land and which this mutation tags; and `anchor` and `commit` INSIDE it, which none of those three can
# reach. A change in that count means the shape moved and the reachability argument above has to be re-made
# — which is precisely what nobody did when `connection` was added and this mutant went quietly vacuous.
nw="$(grep -c 'fmt\.Errorf("knowledge: append ' "${f}" || true)"
if [ "${nw}" -ne 4 ]; then
    echo "g-l22j-every-append-failure-is-tagged: Append's error wrappers number ${nw}, not 4." >&2
    echo "    A wrapper has been ADDED or REMOVED, so this mutation no longer covers every path the gate's" >&2
    echo "    non-verdict cases take — which is exactly how it went vacuous for 241 commits (REVIEW r70 §2)." >&2
    echo "    Re-author against the current shape; do not widen this census to make it pass." >&2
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
  s/\t\treturn fmt\.Errorf\("knowledge: append connection %q: %w", e\.ID, err\)\n/\t\treturn fmt.Errorf("knowledge: append connection %q: %w: %w", e.ID, ErrRecordUnattested, err)\n/;
' "${f}"

if grep -qF -- "${connprobe}" "${f}"; then
    echo "g-l22j-every-append-failure-is-tagged: the write-connection wrapper is unchanged — the half of" >&2
    echo "    this mutation the gate's non-verdict cases actually reach did not apply." >&2
    exit 1
fi
if ! grep -q 'knowledge: append connection %q: %w: %w' "${f}"; then
    echo "g-l22j-every-append-failure-is-tagged: the widened connection wrapper was NOT inserted." >&2
    exit 1
fi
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
