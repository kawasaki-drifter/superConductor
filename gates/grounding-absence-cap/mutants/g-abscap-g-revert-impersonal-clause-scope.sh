#!/usr/bin/env sh
# MUTANT (G-ABSCAP-g, 24GROUND-P64) -- revert assertsAbsence's IMPERSONAL-shape branch to require axis 2
# (self-reference) in the SAME clause as the matched absence verb, undoing exactly the widening this
# amendment's fix introduced (claimHasSelfReference, computed once over every clause, back down to
# clauseHasSelfReference(clause), the single-clause check). Under this mutant, "Looking at the documents
# provided, no successor to the appliance is mentioned." splits into a self-reference clause ("Looking at
# the documents provided") and a SEPARATE impersonal absence-verb clause ("no successor to the appliance
# is mentioned") carrying no self-reference of its own, so the switch's own clause-scoped check is false
# for the clause it is actually looking at and the claim is wrongly let through uncapped -- reopening (a)'s
# own live-measured shape exactly as 24GROUND-P64 found it. (a)-(f) stay green under this mutant: none of
# their fixtures splits an impersonal shape's self-reference into a different clause from its own absence
# verb, which is exactly why (g)/(h) exist -- they are the one arrangement (a)-(f) cannot see. Shares its
# product-code target with gates/grounding-absence-scope's own G-ABSSCO-g mutant and with this unit's own
# sibling G-ABSCAP-h mutant -- one function, one fix, certified from three independent fixture angles, same
# precedent as amendment #1's G-ABSCAP-f/G-ABSSCO-f pair sharing a target across sibling units.
#
# RE-ANCHORED (amendment #6, 24GROUND-P66, same discipline amendment #4's G-ABSCAP-j re-point used): the
# ORIGINAL mutant targeted `if claimHasSelfReference {`, the impersonal branch's own call-site guard
# before this amendment. Amendment #6's fix replaced that guard with
# `impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference)` so the referent-aware branch (n)-(q)
# could be inserted -- the literal line is gone (measured: `grep -c 'if claimHasSelfReference {'` is now
# 0), so the mutant stopped applying. The INTENT is unchanged -- revert the claim-wide self-reference
# lookup back down to a clause-scoped one -- so the re-anchor targets the new call site's SECOND ARGUMENT
# instead of the old inline guard: passing `clauseHasSelfReference(clause)` (this clause alone) rather than
# the pre-computed `claimHasSelfReference` (every clause, OR-ed) reproduces the identical defect for (g)/
# (h)/(i), whose own fixtures have an EMPTY governed object (nothing follows the absence verb within the
# clause, so `impersonalClauseAssertsSelfSilence` falls through to its second argument unconditionally) --
# confirmed this does NOT touch (n)-(q), whose governed object is non-empty and whose return path never
# reads this argument at all.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-abscap-g-revert-impersonal-clause-scope: expected exactly one impersonal-branch call site in" >&2
    echo "                                            ${f}; found ${n}. assertsAbsence has been reshaped" >&2
    echo "                                            -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/if impersonalClauseAssertsSelfSilence\(clause, claimHasSelfReference\) \{/if impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause)) {/' "${f}"

if grep -qF 'if impersonalClauseAssertsSelfSilence(clause, claimHasSelfReference) {' "${f}"; then
    echo "g-abscap-g-revert-impersonal-clause-scope: the claim-wide argument survived -- mutation did not" >&2
    echo "                                            apply" >&2
    exit 1
fi
if ! grep -qF 'if impersonalClauseAssertsSelfSilence(clause, clauseHasSelfReference(clause)) {' "${f}"; then
    echo "g-abscap-g-revert-impersonal-clause-scope: no clause-scoped call site found -- mutation did not" >&2
    echo "                                            apply as expected." >&2
    exit 1
fi
exit 0
