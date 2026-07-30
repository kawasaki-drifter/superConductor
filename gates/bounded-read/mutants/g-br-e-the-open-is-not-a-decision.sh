#!/usr/bin/env sh
# MUTANT for G-BR-e (AN ENTRY WITH NO PEER MUST STILL REACH THE DECISION THAT REFUSES IT — BR-5,
# gates/bounded-read/CONTRACT.md §4, OPEN-FINDINGS 24COST-P4). THE DEFECT EXACTLY AS IT SHIPPED.
#
# THE DEFECT: the open in the class's one home stops asking for `O_NONBLOCK`. `open(2)` on a FIFO BLOCKS
# until a peer appears, so `f.Stat()` never runs and **the entry-type refusal fires for every entry type
# EXCEPT the one it was written for.** A refusal PRESENT is not a refusal REACHED.
#
# MEASURED by the prover with a 10 s watchdog: regular file `READ 51 bytes` · directory `REFUSED` · fifo WITH
# a writer `REFUSED` · **fifo with no writer `>10s DID NOT RETURN`**. And on the BOOT path,
# `OpenSealed HAS NOT RETURNED after 20s`, leaving `/Volumes/sc-p45boot-a6d574f1` mounted with nobody holding
# a handle. Under launchd `KeepAlive` that is no crash, no restart, no exit code and no log line: the
# appliance is simply never up, and `/v1/status` is never reachable to say so.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `os.Open` is what everybody writes, and the tree it shipped in had the
# refusal RIGHT THERE, four lines down, with the longest paragraph in the file explaining why it exists — a
# paragraph that CITES `ShredCorpusFile` hanging on a fifo as its reason. **It imported the destruction
# side's CONCLUSION and left its PRECONDITION behind**, and no reviewer looking at those two facts side by
# side would call the open a missing guard. It also survived every fixture in this tree, because
# `grep -rl Mkfifo gates/` found only the two DESTRUCTION units and both of their fixtures attach a writer —
# **and attaching the writer is what hides the defect** (the builder named that trap twice before this gate
# existed, REPORT-H-p10-3-runner-builder.md §5).
#
# THE PRECONDITION IS LEFT DECLARED AND DOCUMENTED, one file over. `entryTypeOpenFlags` keeps its whole
# forty-line justification in `open_unix.go` and simply stops being asked for — Go does not object to an
# unused constant, so no compile-fail masks the RED, and the tree carries a named, measured, cited
# precondition that nothing uses. That is exactly how this shipped and it is docs/04 #5 at its purest.
#
# ------------------------------------------------------------------------------------------------------
# RE-AUTHORED 2026-07-30 at 24COST-P7's acceptance. THE MUTANT ROTTED BECAUSE ITS SUBJECT MOVED, AND WHERE
# IT MOVED TO IS THE FIX.
#
# It targeted `f, err := os.OpenFile(path, os.O_RDONLY|readOpenFlags, 0)` in `core/artefact/read.go`. BR-7
# (24COST-P7) took that open out of `ReadWhole` and into `openDecided` in `core/artefact/open.go`, because
# the class was drawn around the MECHANISM (a whole-file read) instead of the QUESTION (what is at the other
# end of this pathname), and a streaming Merkle hash could not call the one home at all. `readOpenFlags` was
# renamed `entryTypeOpenFlags` in the same move — the old name carried a rule about opens under a word about
# reads, which was the defect in miniature.
#
# SO THE MUTATION IS NOW ONE `|entryTypeOpenFlags` REMOVED FROM ONE LINE, AND IT REACHES MORE THAN IT USED
# TO. `ReadWhole`, `verifyBlob`'s streaming hash and both boot-path append logs open through this line. That
# is not over-application, it is BR-3's claim being TRUE: the class inherits one answer, so removing the
# answer removes it everywhere. The narrow arm — the streaming site alone, with the one home left armed — is
# `g-br-h-the-streaming-read-opts-out-of-the-one-home.sh`.
#
# BLAST RADIUS, MEASURED at acceptance over the whole unit rather than predicted (all nine gates run under
# this mutation, 2026-07-30):
#
#   RED   G-BR-e   the whole-file read of a peerless fifo does not return          <- this mutant's gate
#   RED   G-BR-g   the sealed-store open does not return, and leaves the scratch MOUNTED
#   RED   G-BR-h   the streaming blob hash does not return either
#   green G-BR-a  G-BR-b  G-BR-c  G-BR-d  G-BR-f  G-BR-i
#
# **G-BR-g's RED was not predicted and it is the most informative line in the table.** It is the boot path:
# with the precondition gone the sealed-store open blocks inside a scratch volume that is already mounted, so
# the appliance neither comes up nor tears down. That is one mutation reaching three gates in three different
# obligations, which is what BR-3's "one home" MEANS when it is true — and it is stated here rather than
# discovered later, because a mutant whose blast radius is undocumented invites a future round to read a
# shared RED as three independent certifications.
#
# EFFECT: `LoadManifest` and `dekblob.Inspect` over a FIFO with no peer DO NOT RETURN within G-BR-e's 8 s
# bound -> G-BR-e RED on both of its arms. G-BR-f stays GREEN — with a writer attached the open completes and
# the refusal fires — which is the asymmetry the pair exists for and the reason -f alone was never enough.
set -eu

s="core/artefact/open.go"
o="core/artefact/open_unix.go"
r="core/artefact/read.go"
[ -f "${s}" ] || { echo "mutant g-br-e-blocking-open: ${s} missing" >&2; exit 1; }
[ -f "${o}" ] || { echo "mutant g-br-e-blocking-open: ${o} missing" >&2; exit 1; }
[ -f "${r}" ] || { echo "mutant g-br-e-blocking-open: ${r} missing" >&2; exit 1; }

# Anchored on the SITE — the one open in the one home. NOT on a count of `os.OpenFile(`, which BR-3's whole
# argument invites a future caller to reuse; a count of a product idiom is an assertion that the idiom will
# never be used twice, and that is the COUNT COLLISION class measured next door in gates/zeroize-staging.
if [ "$(grep -cF 'func openDecided(path string, flags int, perm os.FileMode, verb string) (*os.File, os.FileInfo, error) {' "${s}")" != "1" ]; then
    echo "mutant g-br-e-blocking-open: openDecided is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	f, err := os.OpenFile(path, flags|entryTypeOpenFlags, perm)' "${s}")" != "1" ]; then
    echo "mutant g-br-e-blocking-open: BR-5's open is not where this mutant expects it — ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
if ! grep -qxF 'const entryTypeOpenFlags = syscall.O_NONBLOCK' "${o}"; then
    echo "mutant g-br-e-blocking-open: BR-5's precondition constant is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The delimiter is {} and not #: the line being matched CONTAINS a `// #nosec` annotation, and `s#…#…#`
# terminates on it. Measured — perl reported "Backslash found where operator expected" and the runner
# reported FAILED TO APPLY, which is the runner working (a mutation that does not take is never a pass).
#
# The `#nosec` annotation is CARRIED THROUGH deliberately. Prover pass 49's law is that a DELETED suppression
# is a deleted hypothesis nobody re-tests; a mutant that silently dropped one would be perturbing the static
# analyser's view as well as the product's behaviour, and the RED would no longer be attributable.
perl -0pi -e 's{\Q	f, err := os.OpenFile(path, flags|entryTypeOpenFlags, perm)\E[^\n]*\n}{\tf, err := os.OpenFile(path, flags, perm) // MUTANT g-br-e-blocking-open: \x23nosec G304 -- deciding a caller\x27s artefact path IS this function\x27s purpose\n}' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `openDecided`'s doc comment states THE ORDER IS THE MECHANISM in full, names 24COST-P4, and `open_unix.go`
# keeps every word of its own forty-line justification including the prover's measurement. BOTH SURVIVE. The
# mutated tree does not merely fail to say the precondition is gone; it argues, twice, at length, that it is
# there. Nothing below reads a comment.
grep -qF 'MUTANT g-br-e-blocking-open' "${s}" || {
    echo "mutant g-br-e-blocking-open: marker absent" >&2; exit 1; }
if grep -qF 'flags|entryTypeOpenFlags' "${s}"; then
    echo "mutant g-br-e-blocking-open: the open still asks for the precondition — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'f, err := os.OpenFile(path, flags, perm)' "${s}")" != "1" ]; then
    echo "mutant g-br-e-blocking-open: the blocking open was not installed exactly once" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE ENTRY-TYPE REFUSAL MUST SURVIVE, present and unreachable. That is the whole finding: if it went too,
#    G-BR-e would red for "this product has no defence here" — a different and larger claim — and G-BR-f
#    would red alongside it, which is the reading the pair exists to foreclose.
if ! grep -qxF '	if !fi.Mode().IsRegular() {' "${s}"; then
    echo "mutant g-br-e-blocking-open: over-applied — the entry-type refusal (G-BR-f) was disturbed; this" >&2
    echo "  mutant makes it UNREACHABLE and leaves it entirely intact" >&2
    exit 1
fi
if ! grep -qF 'A named pipe reports 0 bytes and ' "${s}"; then
    echo "mutant g-br-e-blocking-open: over-applied — the entry-type refusal's text was disturbed" >&2
    exit 1
fi
#  - THE PRECONDITION MUST SURVIVE AS A DECLARATION. Deleting the constant would be a different mutant ("the
#    product never had the answer") and would also break the unix build's only use of syscall here.
if ! grep -qxF 'const entryTypeOpenFlags = syscall.O_NONBLOCK' "${o}"; then
    echo "mutant g-br-e-blocking-open: over-applied — BR-5's precondition constant was deleted; this mutant" >&2
    echo "  stops ASKING for it and leaves it declared, documented and unused" >&2
    exit 1
fi
#  - THE DESCRIPTOR STAT MUST SURVIVE. It is what the blocking open never reaches; deleting it would be the
#    claim that nothing is asked at all, which is g-br-f's territory on the other side of the same function.
if ! grep -qF 'fi, serr := f.Stat()' "${s}"; then
    echo "mutant g-br-e-blocking-open: over-applied — the descriptor stat was disturbed" >&2
    exit 1
fi
#  - BR-1 AND 24COST-P3's LIMITREADER MUST SURVIVE, in the caller they stayed in. They are
#    G-BR-a/G-BR-b/G-BR-d's subjects; a perturbation reaching them would share this RED out between findings.
if ! grep -qF 'if fi.Size() > max {' "${r}"; then
    echo "mutant g-br-e-blocking-open: over-applied — BR-1's size bound was disturbed" >&2
    exit 1
fi
if ! grep -qF 'io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant g-br-e-blocking-open: over-applied — 24COST-P3's LimitReader was disturbed" >&2
    exit 1
fi
#  - AND THE CALLERS ARE UNTOUCHED: BR-3's one home is the point, and this finding is about what that home
#    does, never about who calls it. `ReadWhole` is now one of those callers and read.go is checked too.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant g-br-e-blocking-open: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant g-br-e-blocking-open: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the open:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-e-blocking-open: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-e-blocking-open applied: every open in the class waits for a peer again"
