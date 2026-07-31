#!/usr/bin/env sh
# MUTANT for G-BR-j (THE OPEN THAT BLOCKS IS NOT ALWAYS A READ — BR-7, gates/bounded-read/CONTRACT.md §5,
# OPEN-FINDINGS 24COST-P7). **THE DEFECT EXACTLY AS IT SHIPPED, AT BOTH CALL SITES, FOR THE WHOLE OF THIS
# PRODUCT'S LIFE UNTIL THIS ROUND.**
#
# THE DEFECT: `OpenAppend` opens the log itself — `O_CREATE|O_APPEND|O_WRONLY`, no `O_NONBLOCK`, no question
# asked about what is at the pathname. This is not an invented perturbation: it is a verbatim copy of what
# `cmd/superd/main.go` and `cmd/scd/main.go` did before BR-7, reproduced inside the function that replaced
# them, which is the only place a gate in this tree can reach it (`package main` is the wall — H-r14-5).
#
# MEASURED by the reviewer before either the fix or the gate existed:
#
#   os.OpenFile(<fifo>, O_CREATE|O_APPEND|O_WRONLY, 0600), no reader   ->   DID NOT RETURN within 3s
#
# and by the builder, four arms, at the fix (REPORT-24COST-P7-builder.md §2a): the bare form hangs, the fixed
# form answers ENXIO with no reader, REFUSES a fifo that HAS a reader, and appends normally to an ordinary
# file.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is what everyone writes, and every reason to think harder points the
# other way. This is a WRITE, and the whole documented class was about READS — the constant carrying the rule
# was called `readOpenFlags` until this round, so the tree itself said the rule did not apply here. `open(2)`
# does not care which way the bytes were going to go: an `O_WRONLY` open of a fifo with no reader blocks
# exactly as an `O_RDONLY` open with no writer does.
#
# WHAT IT COSTS: `flight.jsonl` is opened on the BOOT path, before there is a daemon to report anything.
# Under launchd `KeepAlive` a hang there is no crash, no restart, no exit code and no log line — the
# appliance is never up, `/v1/status` is never reachable to say so, and `docs/00` §5 leaves the operator no
# terminal to find out why.
#
# AND THE SECOND ARM IS THE ONE THE FLAG ALONE WOULD NOT SAVE: a fifo WITH a reader opens perfectly well
# under `O_NONBLOCK`, and this mutant writes the appliance's audit line straight into it. A log written into
# a stranger's pipe is a disclosure of what the appliance is doing to whoever planted the entry, and a record
# the operator will never find.
#
# EFFECT, MEASURED at 24COST-P7's acceptance:
#
#   RED   G-BR-j/a_fifo_with_no_reader…      the append open DOES NOT RETURN within 8 s
#   RED   G-BR-j/a_fifo_with_a_reader…       the audit line arrives in a pipe the appliance does not own
#   green G-BR-j/an_ordinary_log…            the anti-vacuity arm — an ordinary log still works
#   green G-BR-a…G-BR-i                      the read side is untouched; this RED is the APPEND's
#
# RE-EXPRESSED at the 24SEC-2 acceptance (2026-07-31), INTENT UNCHANGED. 24SEC-2's containment half
# made blobPath return (string, error), which forced the derivation out of argument position and broke
# the BR-7 one-home witness line this script is pinned to. The builder predicted 2 casualties in
# gates/STORE and measured 6 (these four are the tree-wide half it scoped out of the prediction, and it
# said so). Re-pointed at the anchor as it now stands; the CLAIM is untouched --- verifyBlob still
# reaches the one home, and this script still perturbs exactly that reach.
# RE-EXPRESSED at the 24SEC-3 acceptance (2026-07-31), INTENT UNCHANGED, and this one is an
# OVER-APPLICATION check rather than the mutation: 24SEC-3 gave verifyBlob's streaming open the
# no-follow bit (artefact.OpenRegular -> artefact.OpenRegularNoFollow), so the witness line this script
# asserts it did NOT disturb no longer existed and the mutant read as ROTTED. Re-pointed at the symbol
# as it now stands. The claim is unchanged and is if anything stronger: verifyBlob still reaches BR-7's
# one home, by a second ENTRY POINT into the same openDecided, and this script still asserts it was not
# perturbed. Predicted by the builder in TODO-24SEC-3-builder.md before the code, and measured.
set -eu

s="core/artefact/open.go"
[ -f "${s}" ] || { echo "mutant g-br-j-unplumbed-append: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then the exact call being unplumbed.
if [ "$(grep -cF 'func OpenAppend(path string, perm os.FileMode) (*os.File, error) {' "${s}")" != "1" ]; then
    echo "mutant g-br-j-unplumbed-append: OpenAppend is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, _, err := openDecided(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm, "written to")' "${s}")" != "1" ]; then
    echo "mutant g-br-j-unplumbed-append: the append's use of the one home is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's{\Q	f, _, err := openDecided(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm, "written to")\E\n\Q	return f, err\E\n}{\treturn os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm) // MUTANT g-br-j-unplumbed-append: \x23nosec G304 -- the log path is the appliance\x27s own\n}' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `OpenAppend`'s doc comment survives ENTIRE, and it is the longest argument in the file for the thing this
# mutation deletes: "the reason a WRITE path needs the READ path's precondition is that open(2) does not
# care which way the bytes were going to go", and "O_NONBLOCK makes a fifo with no reader fail the OPEN
# (ENXIO), but a fifo WITH a reader opens perfectly well, and writing the appliance's audit trail into
# somebody else's pipe is not an audit trail". The tree argues, at length, in the function it is wrong in.
# docs/04 #5. Nothing below reads a comment.
grep -qF 'MUTANT g-br-j-unplumbed-append' "${s}" || {
    echo "mutant g-br-j-unplumbed-append: marker absent" >&2; exit 1; }
if grep -qF 'openDecided(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm, "written to")' "${s}"; then
    echo "mutant g-br-j-unplumbed-append: the append still goes through the one home — the mutation did" >&2
    echo "  not land" >&2
    exit 1
fi
if [ "$(grep -cF 'return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, perm)' "${s}")" != "1" ]; then
    echo "mutant g-br-j-unplumbed-append: the bare append open was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE ONE HOME MUST SURVIVE, WHOLE AND ARMED, and this is the entire claim: the answer exists, it is
#    correct, it is documented, and this caller does not ask for it. If `openDecided` were perturbed instead,
#    every read gate in the unit would red alongside and the RED would belong to BR-5, not to BR-7's append.
if ! grep -qF 'f, err := os.OpenFile(path, flags|entryTypeOpenFlags, perm)' "${s}"; then
    echo "mutant g-br-j-unplumbed-append: over-applied — BR-5's open precondition in the one home was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if !fi.Mode().IsRegular() {' "${s}"; then
    echo "mutant g-br-j-unplumbed-append: over-applied — the entry-type refusal in the one home was disturbed" >&2
    exit 1
fi
#  - AND THE READ SIDE'S TWO CALLERS ARE UNTOUCHED, so G-BR-a…G-BR-i stay green and this RED is the APPEND's
#    alone. BR-7 covers three shapes and they must be separately perturbable or the class claim is untested.
if ! grep -qF 'return openDecided(path, os.O_RDONLY, 0, "read")' "${s}"; then
    echo "mutant g-br-j-unplumbed-append: over-applied — OpenRegular's use of the one home was disturbed" >&2
    exit 1
fi
if ! grep -qF 'f, _, err := artefact.OpenRegularNoFollow(path)' services/inference/ollama_store.go; then
    echo "mutant g-br-j-unplumbed-append: over-applied — verifyBlob's use of the one home was disturbed" >&2
    exit 1
fi
if ! grep -qF 'f, fi, err := OpenRegular(path)' core/artefact/read.go; then
    echo "mutant g-br-j-unplumbed-append: over-applied — ReadWhole's use of the one home was disturbed" >&2
    exit 1
fi
#  - AND O_APPEND ITSELF MUST SURVIVE. Dropping it would TRUNCATE the audit trail, which is G-BR-j's third
#    arm and a different defect — the anti-vacuity arm must stay green under this mutation or the RED stops
#    being attributable to the entry type.
if [ "$(grep -cF 'os.O_CREATE|os.O_APPEND|os.O_WRONLY' "${s}")" != "1" ]; then
    echo "mutant g-br-j-unplumbed-append: over-applied — the append flags were disturbed; a truncating log" >&2
    echo "  is a different finding and it is arm 3's" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-br-j-unplumbed-append: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: two lines out, one in, one file. MEASURED, not estimated.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "1" ]; then
    echo "mutant g-br-j-unplumbed-append: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the append's call into the one home:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-j-unplumbed-append: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-j-unplumbed-append applied: the boot log opens itself and waits for a reader"
