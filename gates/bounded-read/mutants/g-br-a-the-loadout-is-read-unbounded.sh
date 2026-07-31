#!/usr/bin/env sh
# MUTANT for G-BR-a (A WHOLE-FILE READ OF AN ARTEFACT THIS PROCESS DID NOT CREATE IS BOUNDED BEFORE IT IS
# ATTEMPTED, AND ITS REFUSAL IS A RETURN — BR-1 and BR-2, gates/bounded-read/CONTRACT.md §2).
# THE DEFECT EXACTLY AS IT SHIPPED, at ONE site of the class.
#
# THE DEFECT: `os.ReadFile` sizes its buffer from the artefact's APPARENT size, so a loadout manifest of
# 1 PiB apparent and one allocated block takes `LoadManifest` out through `makeslice: cap out of range`.
# MEASURED by the prover (pass 44) at this exact function, under a comment asserting a missing or garbage
# loadout *"fails LOUDLY at boot"* — which is a statement about a REFUSAL, and what happens is an unwind.
#
# AND THIS ONE IS ON THE BOOT PATH, under superd/launchd KeepAlive: the artefact that kills the process is
# the one it must read to stop. That is the self-sustaining crash loop pass 40 measured on the destruction
# side, same character, and it needs no adversary — a truncated write or a stray `.sparseimage` does it.
#
# WHY ONE SITE AND NOT THE ONE HOME. This unit's finding IS THE CLASS: `24COST-P1` was gated, built and
# accepted at `sealed_open.go`, and the identical lever then fired unchanged at eight sibling reads the fix
# did not visit. A mutant that gutted `core/artefact.ReadWhole` would certify that the home works; it would
# say nothing about whether a SITE still asks it, which is the property that failed. So this mutation
# un-plumbs one caller and leaves the mechanism perfect — the exact shape of the defect the row measured,
# and the one a future refactor will reproduce by accident.
#
# THE BUILDER PROBED THIS FIRST and reported the result before trusting the green
# (REPORT-24COST-P2-24STAGE-P8-builder.md §8): *"BR-1 reverted at ONE site (the loadout) -> RED on
# `the_loadout_manifest`, the other two subtests still PASS."* This mutant is that probe, recorded.
#
# EFFECT: `LoadManifest` PANICS over the 1 PiB fixture and the panic is caught by the gate's own wrapper,
# which reports it -> G-BR-a RED on `the_loadout_manifest`. The DEK-blob and Ollama-manifest subtests stay
# GREEN, which is what makes this mutant a statement about a SITE rather than about the mechanism.
#
# RE-EXPRESSED 2026-07-31 at 24SEC-5's acceptance (reviewer round 29), and the diagnosis matters more than
# the repair. THIS MUTANT'S SUBJECT DID NOT MOVE AN INCH: site 1 is `LoadManifest`'s read and it is
# untouched by that row. What moved is one OVER-APPLICATION check — site 3, the Ollama manifest, now
# reaches the same bound through `ReadWholeNoFollow` (BR-9), so a grep for `artefact.ReadWhole(` in
# `ollama_store.go` failed over a mutation that still applies perfectly. **That is the coverage check
# working, not misfiring**, and it is the third time it has been: 24COST-P7 re-anchored g-br-d for the
# identical reason one round after 24STAGE-P5 re-anchored six others.
#
# The casualty was PREDICTED BEFORE THE FIX EXISTED — builder hole H-r27-2, filed in the dry pass, ruled on
# in REVIEW-24SEC-5-gate.md §5, booked as reviewer debt in §8.1, and measured as exactly one. The check is
# re-expressed against the entry point site 3 now uses; it is NOT weakened and NOT deleted (H-p4-5), and
# what it asserts is unchanged: site 3 must still ask for a bound. What site 3 asks for that bound THROUGH
# is BR-9's business, and g-br-a-the-no-follow-entry-point-is-read-unbounded.sh is the mutant that has an
# opinion about it.
set -eu

f="services/inference/loadout.go"
[ -f "${f}" ] || { echo "mutant g-br-a-loadout-unbounded: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then its own read.
if [ "$(grep -cF 'func LoadManifest(path string) (router.Manifest, error) {' "${f}")" != "1" ]; then
    echo "mutant g-br-a-loadout-unbounded: LoadManifest is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)' "${f}")" != "1" ]; then
    echo "mutant g-br-a-loadout-unbounded: the bounded read is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	"superconductor/core/artefact"' "${f}")" != "1" ]; then
    echo "mutant g-br-a-loadout-unbounded: the artefact import is not where this mutant expects it — ROTTED" >&2
    exit 1
fi

# The import swap is part of the mutation and not incidental: `artefact` has exactly one use in this file,
# so a mutant that only rewrote the call would leave an unused import and FAIL TO COMPILE — and a
# compile-fail RED certifies nothing. This is the file as it stood before the fix, imports included.
perl -0pi -e 's#\Q	"fmt"\E\n#\t"fmt"\n\t"os"\n#' "${f}"
perl -0pi -e 's#\Q	"superconductor/core/artefact"\E\n##' "${f}"
# (The substitution delimiter is `|` and not `#`: the replacement text carries a Go comment, and with `#`
#  as the delimiter perl terminates the pattern at the first `//` — measured here, `Bareword found where
#  operator expected`. It failed loudly rather than mutating something adjacent, which is the right
#  direction, but the guard against it is choosing a delimiter the replacement cannot contain.)
perl -0pi -e 's|\Q	raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)\E|\traw, err := os.ReadFile(path) // MUTANT g-br-a-loadout-unbounded: operator-provisioned loadout path (SC_LOADOUT)|' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# THIS FILE'S COMMENT SURVIVES THE MUTATION AND STILL ARGUES FOR THE BOUND — "The bound is
# artefact.ControlFileMax, and the figure is this product's own" — over a read that has none. That is
# precisely docs/04 #5, so nothing below reads prose.
grep -qF 'MUTANT g-br-a-loadout-unbounded' "${f}" || { echo "mutant g-br-a-loadout-unbounded: marker absent" >&2; exit 1; }
if grep -qF 'artefact.ReadWhole(' "${f}"; then
    echo "mutant g-br-a-loadout-unbounded: the loadout is still read through the one home — the mutation" >&2
    echo "  did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'raw, err := os.ReadFile(path)' "${f}")" != "1" ]; then
    echo "mutant g-br-a-loadout-unbounded: the unbounded read was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE ONE HOME MUST BE UNTOUCHED. This mutant's claim is that a site stopped asking, not that the answer
#    is wrong. Gutting core/artefact would red every subtest of G-BR-a and both of G-BR-b/c, and would
#    certify nothing about the CLASS, which is this unit's whole subject.
if ! git diff --quiet HEAD -- core/artefact/; then
    echo "mutant g-br-a-loadout-unbounded: over-applied — the one home was modified; this mutant un-plumbs" >&2
    echo "  exactly one caller" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' core/artefact/read.go; then
    echo "mutant g-br-a-loadout-unbounded: over-applied — obligation 16's LimitReader was disturbed" >&2
    exit 1
fi
#  - THE OTHER TWO SITES IN THIS GATE'S TABLE MUST STILL ASK. If they did not, the subtest asymmetry that
#    makes this mutant a statement about one site would be gone.
if ! grep -qF 'blob, rerr := artefact.ReadWhole(blobPath, artefact.ControlFileMax)' core/dekblob/dekblob.go; then
    echo "mutant g-br-a-loadout-unbounded: over-applied — the DEK blob's bound (site 4) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' services/inference/ollama_store.go; then
    echo "mutant g-br-a-loadout-unbounded: over-applied — the Ollama manifest's bound (site 3) was disturbed" >&2
    exit 1
fi
#  - and the sealed store is G-BR-b/c's subject, not this one's.
if ! git diff --quiet HEAD -- services/knowledge/; then
    echo "mutant g-br-a-loadout-unbounded: over-applied — services/knowledge was modified" >&2
    exit 1
fi

# GUARD THE DIFF: the artefact import out and "os" in, plus the read line, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "2" ]; then
    echo "mutant g-br-a-loadout-unbounded: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation restores the unbounded read and the import it needs:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/inference/ 2>&1); then
    echo "mutant g-br-a-loadout-unbounded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-a-loadout-unbounded applied: the boot-path loadout is read at whatever size it claims"
