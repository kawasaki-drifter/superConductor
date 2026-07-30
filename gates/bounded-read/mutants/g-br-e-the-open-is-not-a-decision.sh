#!/usr/bin/env sh
# MUTANT for G-BR-e (AN ENTRY WITH NO PEER MUST STILL REACH THE DECISION THAT REFUSES IT — BR-5,
# gates/bounded-read/CONTRACT.md §4, OPEN-FINDINGS 24COST-P4). THE DEFECT EXACTLY AS IT SHIPPED.
#
# THE DEFECT: `ReadWhole` opens with `os.Open` — `O_RDONLY`, no `O_NONBLOCK`. `open(2)` on a FIFO BLOCKS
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
# THE PRECONDITION IS LEFT DECLARED AND DOCUMENTED, one file over. `readOpenFlags` keeps its whole
# thirty-line justification in `open_unix.go` and simply stops being asked for — Go does not object to an
# unused constant, so no compile-fail masks the RED, and the tree carries a named, measured, cited
# precondition that nothing uses. That is exactly how this shipped and it is docs/04 #5 at its purest.
#
# EFFECT: `LoadManifest` and `dekblob.Inspect` over a FIFO with no peer DO NOT RETURN within G-BR-e's 8 s
# bound -> G-BR-e RED on both of its arms. G-BR-f stays GREEN — with a writer attached the open completes and
# the refusal fires — which is the asymmetry the pair exists for and the reason -f alone was never enough.
set -eu

s="core/artefact/read.go"
o="core/artefact/open_unix.go"
[ -f "${s}" ] || { echo "mutant g-br-e-blocking-open: ${s} missing" >&2; exit 1; }
[ -f "${o}" ] || { echo "mutant g-br-e-blocking-open: ${o} missing" >&2; exit 1; }

# Anchored on the SITE — the one open in the one home. NOT on a count of `os.OpenFile(`, which BR-3's whole
# argument invites a future caller to reuse; a count of a product idiom is an assertion that the idiom will
# never be used twice, and that is the COUNT COLLISION class measured next door in gates/zeroize-staging.
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${s}")" != "1" ]; then
    echo "mutant g-br-e-blocking-open: ReadWhole is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF '	f, err := os.OpenFile(path, os.O_RDONLY|readOpenFlags, 0)' "${s}")" != "1" ]; then
    echo "mutant g-br-e-blocking-open: BR-5's open is not where this mutant expects it — ROTTED against" >&2
    echo "  the source it targets; re-author it" >&2
    exit 1
fi
if ! grep -qxF 'const readOpenFlags = syscall.O_NONBLOCK' "${o}"; then
    echo "mutant g-br-e-blocking-open: BR-5's precondition constant is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# The delimiter is {} and not #: the line being matched CONTAINS a `// #nosec` annotation, and `s#…#…#`
# terminates on it. Measured — perl reported "Backslash found where operator expected" and the runner
# reported FAILED TO APPLY, which is the runner working (a mutation that does not take is never a pass).
perl -0pi -e 's{\Q	f, err := os.OpenFile(path, os.O_RDONLY|readOpenFlags, 0)\E[^\n]*\n}{\tf, err := os.Open(path) // MUTANT g-br-e-blocking-open: \x23nosec G304 -- bounding a caller\x27s artefact path IS this function\x27s purpose\n}' "${s}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `ReadWhole`'s doc comment states BR-5 in full, names 24COST-P4, quotes the prover's measurement and points
# at `open_unix.go` — and `open_unix.go` keeps every word of its own thirty-line justification. BOTH SURVIVE.
# The mutated tree does not merely fail to say the precondition is gone; it argues, twice, at length, that it
# is there. Nothing below reads a comment.
grep -qF 'MUTANT g-br-e-blocking-open' "${s}" || {
    echo "mutant g-br-e-blocking-open: marker absent" >&2; exit 1; }
if grep -qF 'os.O_RDONLY|readOpenFlags' "${s}"; then
    echo "mutant g-br-e-blocking-open: the open still asks for the precondition — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'f, err := os.Open(path)' "${s}")" != "1" ]; then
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
if ! grep -qF 'and the size of anything else is not a ' "${s}"; then
    echo "mutant g-br-e-blocking-open: over-applied — the entry-type refusal's text was disturbed" >&2
    exit 1
fi
#  - THE PRECONDITION MUST SURVIVE AS A DECLARATION. Deleting the constant would be a different mutant ("the
#    product never had the answer") and would also break the unix build's only use of syscall here.
if ! grep -qxF 'const readOpenFlags = syscall.O_NONBLOCK' "${o}"; then
    echo "mutant g-br-e-blocking-open: over-applied — BR-5's precondition constant was deleted; this mutant" >&2
    echo "  stops ASKING for it and leaves it declared, documented and unused" >&2
    exit 1
fi
#  - BR-1 AND 24COST-P3's LIMITREADER MUST SURVIVE. They are G-BR-a/G-BR-b/G-BR-d's subjects; a perturbation
#    reaching them would share this RED out between findings.
if ! grep -qF 'if fi.Size() > max {' "${s}"; then
    echo "mutant g-br-e-blocking-open: over-applied — BR-1's size bound was disturbed" >&2
    exit 1
fi
if ! grep -qF 'io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${s}"; then
    echo "mutant g-br-e-blocking-open: over-applied — 24COST-P3's LimitReader was disturbed" >&2
    exit 1
fi
#  - AND THE CALLERS ARE UNTOUCHED: BR-3's one home is the point, and this finding is about what that home
#    does, never about who calls it.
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
echo "mutant g-br-e-blocking-open applied: the read's open waits for a peer again"
