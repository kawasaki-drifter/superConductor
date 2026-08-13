#!/usr/bin/env sh
# MUTANT (G-VCV-a) — the assembler stops asking the veto: a citation that RESOLVES survives, whatever the
# chunk it names actually says. This is `24GROUND-P12` itself, restored.
#
# THE STORY, AND IT IS THE ORIGINAL ONE. Before the fix, both assemblers asked exactly one question of a
# citation — *does this id resolve into `known`?* — and a claim the MODEL cited itself reached the wire with
# the model asserting both the citation and the class, unchallenged. `attribute()`'s veto sat on the other
# path (it runs only over claims the answer turn left UNCITED), so nothing downstream re-asked. Deleting the
# two lines below returns the product to precisely that state, and nothing about the result LOOKS wrong:
# every citation still resolves, no footnote dangles, the envelope still validates, and the four gates that
# grade `ChunkBacksClaim` in isolation (G-SUP, G-SPF, G-SPC, G-SWS) all stay green — which is how the defect
# lived for five passes.
#
# THE RESOLUTION CHECK IS DELIBERATELY LEFT STANDING. `grounding.ResolveCitation` is asserted present after
# the mutation, so a RED here attributes to THE VETO and not to "citations stopped being checked at all" —
# the construction gates/record-wiring's two G-REC-a mutants and gates/L2.2's two provenance mutants use. A
# mutant that removed both would be indistinguishable from a much cruder regression.
#
# THE IMPORT GOES WITH IT, AND THAT IS NOT COSMETIC. `envelope` is used at exactly ONE site in this file (the
# line being deleted), so leaving it would make the PACKAGE FAIL TO COMPILE and the gate would go red for a
# compile error rather than for the property — a red that certifies nothing, which is the vacuous-mutant
# failure mode this runner exists to catch. Any real revert (or a save with goimports on) drops it too.
#
# Verified against CODE, never comments: the anchors are the `if` CONDITION and the import PATH, both matched
# with their punctuation, and the post-conditions assert the deletion landed AND that the sibling check
# survived.
set -eu
f=services/agent/backing.go

nveto="$(grep -c 'if c.Class == envelope.Measured && !b.backs(id, c.Text) {' "${f}")"
nresolve="$(grep -c 'grounding.ResolveCitation(cite, known)' "${f}")"
nimport="$(grep -c '"superconductor/api/envelope"' "${f}")"
if [ "${nveto}" -ne 1 ] || [ "${nresolve}" -ne 1 ] || [ "${nimport}" -ne 1 ]; then
    echo "gvcv-a-restore-the-citation-carrying-skip: expected exactly one veto condition, one citation" >&2
    echo "                                          resolution and one envelope import in ${f}; found" >&2
    echo "                                          ${nveto}, ${nresolve} and ${nimport}. keptCitations has" >&2
    echo "                                          been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\tif c\.Class == envelope\.Measured && !b\.backs\(id, c\.Text\) \{\n\t\t\tcontinue\n\t\t\}\n//' "${f}"
perl -0pi -e 's/\t"superconductor\/api\/envelope"\n//' "${f}"

if grep -q 'b.backs(id, c.Text)' "${f}"; then
    echo "gvcv-a-restore-the-citation-carrying-skip: the veto call survived — mutation did not apply" >&2
    exit 1
fi
if grep -q '"superconductor/api/envelope"' "${f}"; then
    echo "gvcv-a-restore-the-citation-carrying-skip: the now-unused envelope import survived; the package" >&2
    echo "                                          would fail to compile and the gate would red for the" >&2
    echo "                                          wrong reason." >&2
    exit 1
fi
if ! grep -q 'grounding.ResolveCitation(cite, known)' "${f}"; then
    echo "gvcv-a-restore-the-citation-carrying-skip: the citation RESOLUTION check was removed too. This" >&2
    echo "                                          mutant must leave it standing, or a RED cannot" >&2
    echo "                                          attribute to the veto." >&2
    exit 1
fi
exit 0
