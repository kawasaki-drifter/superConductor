#!/usr/bin/env sh
# MUTANT (G-RTR-b) — THE 503 IS CORRECT AND THE OPERATOR'S LOG IS NOT. THE QUANTIFIER, NOT THE SITE.
#
# ⭐⭐ THIS IS THE ONE MUTANT THAT SAYS WHAT THIS UNIT IS FOR. `CONTRACT.md` §5.1's first refused green is
# *rewording `recordBacked` alone*, and the reason is arithmetic: the `24REC` arc has now corrected a
# sentence at the site in front of it FOUR times (`24REC-P8`, `24REC-P10`, `H-b88-1`, `24REC-P12`), each
# time leaving the next composing site carrying the same claim. `publishRecordFault` writes to `.run/scd.log`
# — and on a box with no terminal (`docs/00` §5) that log IS an operator channel, not a debugging aid. This
# mutant fixes the surface an operator's client reads and leaves the log naming a remedy that retracts
# nothing.
#
# WHY A REAL PERSON SHIPS IT. Because the finding arrives as a 503 body. The prover drove `/v1/transparency`,
# the row quotes the 503, and the shortest honest-looking fix is the one whose text you were just shown. The
# log line is thirty lines away in the same file and says almost the same words. Nothing about the defect's
# presentation points at it.
#
# WHY IT IS NOT REDUNDANT WITH THE 503 MUTANT. A single-channel arm passes that one and this one is what
# fails it. Together the pair certifies the CHANNEL axis as a class of two rather than a class of one —
# `r88`'s law that a DISJOINT mutant pair certifies a "both branches" claim that neither half can.
#
# ⚠️ IT ALSO EXERCISES THE MEMOISATION. `G-RTR-b` keys measured sequences on `rtrNames(performable)`, so
# under this mutation the two channels have DIFFERENT keys ([restore, restart] and [restore]) and are
# genuinely measured twice. That is the cell `REPORT-24REC-P13` HOLE 5 says today's green does not
# demonstrate, and this mutant is where it gets demonstrated.
#
# ANCHOR: code-only string literal text. `mission re-provisioned` occurs ZERO times in the file today, in
# code or in prose, so the post-check for it cannot be satisfied by a comment.
#
# EXPECTED RED: G-RTR-b — "the operator's log (.run/scd.log …) / DOING EVERYTHING IT NAMES — restore the
# record — LEAVES THE STATE EXACTLY WHERE IT WAS", with the 503 channel passing.
set -eu
f=cmd/scd/main.go

n="$(grep -cF -- 'are REFUSED. WHAT ENDS THIS: restore the record, "+' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: expected exactly one log-line remedy clause in" >&2
    echo "    ${f}; found ${n}. publishRecordFault's sentence moved — re-author this mutant against it." >&2
    exit 1
fi
n="$(grep -cF -- 'no record left to restore: %v", detected, err)' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the log line's tail is not where this mutant" >&2
    echo "    expects it (found ${n}). Re-author." >&2
    exit 1
fi
n="$(grep -cF -- 'mission re-provisioned' "${f}" || true)"
if [ "${n}" -ne 0 ]; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: '${f}' already contains 'mission re-provisioned'" >&2
    echo "    (${n}×), so this mutant cannot tell its own insertion from the product's. Re-author it." >&2
    exit 1
fi

# ⚠️ ONE LINE, AND NOT /x — the pattern carries literal spaces that /x would discard.
perl -0pi -e 's{are REFUSED\. WHAT ENDS THIS: restore the record, "\+\n.*?no record left to restore: %v", detected, err\)}{are REFUSED until the record is restored or the "+\n\t\t"mission re-provisioned: %v", detected, err)}s;' "${f}"

# VERIFY AGAINST CODE. The old clause must be back IN THE LOG CALL — the probe carries the `log.Printf`
# argument list, which no comment can — and EXACTLY ONE corrected clause must survive, because a mutant that
# reverted both would be measuring the site and not the quantifier.
if ! grep -qF -- '"mission re-provisioned: %v", detected, err)' "${f}"; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the old remedy was NOT put back into the log call." >&2
    exit 1
fi
n="$(grep -cF -- 'WHAT ENDS THIS' "${f}" || true)"
if [ "${n}" -ne 1 ]; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: expected exactly ONE corrected remedy clause to" >&2
    echo "    survive (recordBacked's 503); found ${n}. The mutation did not land as written." >&2
    exit 1
fi
if ! grep -qF -- 'the audit trail at once). WHAT ENDS THIS: restore "+' "${f}"; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: the 503's corrected remedy was damaged. This" >&2
    echo "    mutant must leave it EXACTLY as it was, or the red below is about both channels." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rtr-b-the-log-line-reverts-to-the-old-remedy: ${f} does not parse after the mutation." >&2
    exit 1
fi
