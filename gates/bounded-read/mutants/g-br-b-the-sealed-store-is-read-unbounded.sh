#!/usr/bin/env sh
# MUTANT for G-BR-b (A REFUSAL IS A RETURN, NOT AN UNWIND — BR-1 and BR-2 at site 1, THE SEAL TRIPWIRE'S OWN
# READ, gates/bounded-read/CONTRACT.md §2/§3). THE DEFECT EXACTLY AS IT SHIPPED.
#
# THE DEFECT: `ct, err := os.ReadFile(sealedPath) // #nosec G304 -- loadout-configured path`, on the BOOT
# PATH under superd/launchd KeepAlive. MEASURED by the prover (pass 44) over a sealed store of 1 PiB
# apparent size and one allocated block:
#
#	OpenSealedDB(sealed, work, key)   PANIC: runtime error: makeslice: cap out of range
#
# `gates/L2.3` tampers with this artefact's CONTENT in seven arms and every one of them refuses correctly.
# NO FIXTURE HAD EVER VARIED ITS APPARENT SIZE, because *"is it a valid ciphertext"* is scale-invariant
# exactly as `24STAGE-P5` recorded *"is it gone"* to be — which is why seven correct arms sat next to this
# for the whole saga.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not a removed safety check, it is the ABSENCE of one, under a
# `#nosec` annotation that reads as though the question had been asked and answered. `docs/00` §5 is
# explicit that the operator's diagnosis is not a stack trace on a failure path, and the confidentiality
# property holds either way — what fails is that nothing is REPORTED. That is BR-2, and CONTRACT.md §2
# names it the half that decides the grade.
#
# THE ASYMMETRY IS DELIBERATE AND IT IS THE CONTRACT'S OWN (§3): this mutant reds G-BR-b and leaves G-BR-c
# GREEN, because BR-4's deferred teardown covers the unwinding exit whether or not the bound is there. The
# mutant that reds G-BR-c necessarily CONTAINS this one — `g-br-c-the-unwinding-exit-leaks-the-scratch.sh`
# — because with BR-1 in place there is no reachable panic left to drive BR-4 with. The builder measured
# both directions before trusting either green (REPORT-24COST-P2-24STAGE-P8-builder.md §8), and that pair
# of rows is why the two obligations are two gates.
#
# EFFECT: `OpenSealed` PANICS over the 1 PiB fixture, the gate's wrapper catches it and reports it ->
# G-BR-b RED. G-BR-c stays GREEN over this same mutation.
set -eu

f="services/knowledge/seal_db.go"
[ -f "${f}" ] || { echo "mutant g-br-b-sealed-unbounded: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then its own read and its own bound.
if [ "$(grep -cF 'func OpenSealedDB(sealedPath, workPath string, key *MissionKey) (*SealedDB, error) {' "${f}")" != "1" ]; then
    echo "mutant g-br-b-sealed-unbounded: OpenSealedDB is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	ct, err := artefact.ReadWhole(sealedPath, bound)' "${f}")" != "1" ]; then
    echo "mutant g-br-b-sealed-unbounded: the bounded read is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	bound, ok := availableBytes(filepath.Dir(workPath))' "${f}")" != "1" ]; then
    echo "mutant g-br-b-sealed-unbounded: the bound's own query is not where this mutant expects it — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cxF '	"superconductor/core/artefact"' "${f}")" != "1" ]; then
    echo "mutant g-br-b-sealed-unbounded: the artefact import is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# The statfs is STILL TAKEN and its failure is still a refusal — only the read stops being bounded by it.
# `_` on the value keeps the compiler quiet exactly as a shipped revert would; a mutant that left `bound`
# declared and unused would be a compile-fail, and a compile-fail RED certifies nothing. The import goes
# because `artefact` has exactly one use in this file and an unused import is the same compile-fail.
perl -0pi -e 's|\Q	bound, ok := availableBytes(filepath.Dir(workPath))\E|\t_, ok := availableBytes(filepath.Dir(workPath)) // MUTANT g-br-b-sealed-unbounded|' "${f}"
perl -0pi -e 's|\Q	ct, err := artefact.ReadWhole(sealedPath, bound)\E|\tct, err := os.ReadFile(sealedPath) // MUTANT g-br-b-sealed-unbounded: loadout-configured path|' "${f}"
perl -0pi -e 's|\Q	"superconductor/core/artefact"\E\n||' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# OpenSealedDB's doc comment survives this mutation intact and still says THE CIPHERTEXT READ IS BOUNDED,
# with the prover's measurement quoted underneath it. Reading that would be docs/04 #5 — the antipattern
# with no mechanical check, which once defeated this reviewer's own verification.
if [ "$(grep -cF 'MUTANT g-br-b-sealed-unbounded' "${f}")" != "2" ]; then
    echo "mutant g-br-b-sealed-unbounded: both edits must land; marker count is not 2" >&2
    exit 1
fi
if grep -qF 'artefact.ReadWhole(' "${f}"; then
    echo "mutant g-br-b-sealed-unbounded: the sealed store is still read through the one home — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'ct, err := os.ReadFile(sealedPath)' "${f}")" != "1" ]; then
    echo "mutant g-br-b-sealed-unbounded: the unbounded read was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - BR-4'S TEARDOWN MUST SURVIVE, and this is the whole construction: this mutant deletes ONE half, so
#    that G-BR-c can be measured GREEN over it and the two obligations stay separable. If the defer went
#    too this would be g-br-c's mutant and neither gate would certify anything on its own.
if ! grep -qF 'panic(r) // the panic is NOT swallowed' services/knowledge/sealed_open.go; then
    echo "mutant g-br-b-sealed-unbounded: over-applied — BR-4's teardown defer was disturbed; this mutant" >&2
    echo "  must delete exactly one half of the fix" >&2
    exit 1
fi
if ! git diff --quiet HEAD -- services/knowledge/sealed_open.go; then
    echo "mutant g-br-b-sealed-unbounded: over-applied — sealed_open.go was modified" >&2
    exit 1
fi
#  - THE ONE HOME MUST BE UNTOUCHED. The finding is that a SITE stopped asking; gutting core/artefact would
#    red every gate in this unit at once and would say nothing about the class.
if ! git diff --quiet HEAD -- core/artefact/; then
    echo "mutant g-br-b-sealed-unbounded: over-applied — the one home was modified" >&2
    exit 1
fi
#  - the statfs must still be taken, so a failure to establish the bound is still a refusal and this RED
#    cannot be confused with "the free space is never consulted".
if ! grep -qF 'availableBytes(filepath.Dir(workPath))' "${f}"; then
    echo "mutant g-br-b-sealed-unbounded: over-applied — the volume query was disturbed" >&2
    exit 1
fi
#  - and the ENOENT discriminator that selects reopen-versus-fresh must survive: it is 24PROV-P4's subject
#    one artefact along, and a mutant that disturbed it would red the seal family for a different reason.
if ! grep -qF 'case errors.Is(err, fs.ErrNotExist):' "${f}"; then
    echo "mutant g-br-b-sealed-unbounded: over-applied — the reopen-versus-fresh discriminator was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: the artefact import and the two rewritten lines out, two in, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "3" ] || [ "${added}" != "2" ]; then
    echo "mutant g-br-b-sealed-unbounded: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation restores the unbounded read at the seal tripwire's own site:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-br-b-sealed-unbounded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-b-sealed-unbounded applied: the seal tripwire's own read is unbounded again"
