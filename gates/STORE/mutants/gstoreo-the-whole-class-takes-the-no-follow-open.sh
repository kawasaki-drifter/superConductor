#!/usr/bin/env sh
# MUTANT for G-STOREo, CONTROL 2 of 2 — THE CHEAPEST FIX FOR 24SEC-5, APPLIED TO THE WHOLE CLASS.
# gates/STORE/CONTRACT.md; gates/bounded-read/CONTRACT.md §6 BR-9; core/artefact/open_unix.go, which is
# where the asymmetry this mutant erases is argued.
#
# WHY THIS MUTANT EXISTS: *N clauses need N mutants* (REVIEW-24SEC-3-accept). The defect arm's mutant
# leaves both controls green and the silent-bound mutant reds only the honesty control. This one reds the
# CROSS-CRITERION control, and it is the only mutation of the three that a reader would mistake for the
# FIX rather than for a regression — which is precisely why the control is in this file and not beside
# the defect it protects against.
#
# THE DEFECT: `ReadWhole` opens with `OpenRegularNoFollow` instead of `OpenRegular`. One symbol, in the
# one home, and it makes every one of ReadWhole's eleven production callers refuse a symlink at its
# artefact's final component. `ReadWholeNoFollow` still exists, still opts in, still has its caller —
# the mutation does not remove the fix, it GENERALISES it.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, AND WHY IT IS THE LIKELIEST WRONG FIX FOR THIS ROW. It closes
# 24SEC-5 at once, with a smaller diff than the shipped fix, and it passes EVERY defect clause in
# G-STOREo — MEASURED by the reviewer in a clone before the fix existed (REVIEW-24SEC-5-gate.md §3, row
# 4) and again at this acceptance. It is also the shape a later tidy-up reaches for from the other
# direction: two exported functions one flag apart invite a merge into one, and the merge that keeps the
# SAFER flag looks like the responsible choice. Nothing about the diff says otherwise; the argument
# against it is entirely in what the appliance reads at boot.
#
# WHAT IT COSTS, MEASURED: `inference.LoadManifest` through the operator's own symlinked loadout —
# SC_LOADOUT pointed at a stable name, which is the ordinary shape of provisioning under version control
# or of scripts/provision-loadout.sh's output — REFUSES with "too many levels of symbolic links".
# cmd/scd/verbs_prod.go:44 `log.Fatalf`s on that error, under launchd KeepAlive. That is not a degraded
# appliance: it is a crash loop, with no /v1/status to report it, on a box docs/00 §5 says has nobody
# sitting at it. Six of ReadWhole's eleven production callers read artefacts the OPERATOR named — a
# loadout, a pubkey, a mission key, a config on the boot path — and a symlink at any of them is their
# configuration, not an attack.
#
# WHAT IT MUST NOT RED, and the pair is the whole assertion: G-STOREo's DEFECT ARM stays GREEN under it,
# because the manifest read is a link-refusing read either way. MEASURED at this acceptance:
#     TestGStoreO_ASymlinkedManifestIsNotReadThroughToOutsideTheRoot   PASS
#     TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot         PASS
#     TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink            FAIL
# THREE GREEN CLAUSES AND ONE RED IS THE POINT. A fix that satisfies the row and fails here has not
# fixed the row cheaply; it has moved the failure to boot, where nothing observes it but this line.
set -eu

r="core/artefact/read.go"
h="core/artefact/open.go"
s="services/inference/ollama_store.go"
[ -f "${r}" ] || { echo "mutant gstoreo-class-wide-nofollow: ${r} missing" >&2; exit 1; }
[ -f "${h}" ] || { echo "mutant gstoreo-class-wide-nofollow: ${h} missing" >&2; exit 1; }
[ -f "${s}" ] || { echo "mutant gstoreo-class-wide-nofollow: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then its open. NOT on a count of `OpenRegular(` — that
# idiom is legitimately shared with OpenSealedDB and the streaming callers, and counting it would rot
# this mutant on a change it has no business objecting to.
if [ "$(grep -cF 'func ReadWhole(path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant gstoreo-class-wide-nofollow: ReadWhole is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, fi, err := OpenRegular(path)' "${r}")" != "1" ]; then
    echo "mutant gstoreo-class-wide-nofollow: ReadWhole's open is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'func OpenRegularNoFollow(path string) (*os.File, os.FileInfo, error) {' "${h}")" != "1" ]; then
    echo "mutant gstoreo-class-wide-nofollow: the no-follow entry point this mutant widens TO is not where" >&2
    echo "  it expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# `|` as the delimiter: the replacement carries a Go comment, so `#` would terminate the pattern at the
# first `//`, and `{}` makes perl count braces.
perl -0pi -e 's|\Q	f, fi, err := OpenRegular(path)\E\n|\tf, fi, err := OpenRegularNoFollow(path) // MUTANT gstoreo-class-wide-nofollow: refuse a link for everyone\n|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# ReadWhole's doc comment keeps the whole of BR-9 — "AND THIS FUNCTION FOLLOWS SYMLINKS, WHICH IS A
# DECISION AND NOT AN OVERSIGHT … refusing it buys no confidentiality and stops the appliance coming up
# (MEASURED)" — directly above a function that no longer does. open_unix.go's asymmetry argument and
# OpenRegularNoFollow's "WHY IT IS NOT EVERYONE" survive untouched. The mutated tree argues against
# itself in three files and it is the comment that is right. Nothing below reads prose.
grep -qF 'MUTANT gstoreo-class-wide-nofollow' "${r}" || {
    echo "mutant gstoreo-class-wide-nofollow: marker absent" >&2; exit 1; }
if grep -qxF '	f, fi, err := OpenRegular(path)' "${r}"; then
    echo "mutant gstoreo-class-wide-nofollow: the following open SURVIVES — the mutation did not land" >&2
    exit 1
fi
# The post-check is the MUTATED LINE IN FULL, not a count of the idiom: ReadWholeNoFollow's own open is
# character-for-character the same call, so after this mutation `grep -c` of the call text is 2 and a
# check for 1 fails over a mutation that applied perfectly. (Measured — the first draft of this mutant
# did exactly that, and the runner reported FAILED TO APPLY over a landed mutation. An anchor that
# cannot tell the two entry points apart is the reviewer's own recurring defect, one register down.)
if [ "$(grep -cxF '	f, fi, err := OpenRegularNoFollow(path) // MUTANT gstoreo-class-wide-nofollow: refuse a link for everyone' "${r}")" != "1" ]; then
    echo "mutant gstoreo-class-wide-nofollow: the no-follow open was not installed exactly once in" >&2
    echo "  ReadWhole" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE FIX ITSELF IS UNTOUCHED, and that is what makes this mutant a statement about the CLASS rather
#     than about the site. ReadWholeNoFollow keeps its flag, keeps its caller, keeps its bound; the
#     manifest read still asks the question 24SEC-5 is about. What changed is who else has to.
if ! grep -qF 'func ReadWholeNoFollow(path string, max int64) ([]byte, error) {' "${r}"; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — ReadWholeNoFollow was removed. This mutant" >&2
    echo "  WIDENS the criterion; it does not delete it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, fi, err := OpenRegularNoFollow(path)' "${r}")" != "1" ]; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — ReadWholeNoFollow's own open was disturbed" >&2
    echo "  (exactly one UNMARKED no-follow open must remain: the one the fix put there)" >&2
    exit 1
fi
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}"; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — the manifest read (the defect arm's site)" >&2
    echo "  was disturbed; the defect arm must stay GREEN under this mutant or the pair says nothing" >&2
    exit 1
fi
# (b) THE ONE HOME'S OTHER DECISIONS ARE UNTOUCHED. If the bound, the LimitReader or the entry-type
#     precondition moved, the RED would attribute to gates/bounded-read's property rather than to this
#     one and the control would be certifying somebody else's clause.
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — the bound was disturbed" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — the LimitReader (24COST-P3) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'return openDecided(path, os.O_RDONLY, 0, "read")' "${h}"; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — OpenRegular itself was changed. This mutant" >&2
    echo "  leaves it standing and correct for its streaming callers; what it perturbs is who ReadWhole" >&2
    echo "  asks" >&2
    exit 1
fi
if ! grep -qF 'return openDecided(path, os.O_RDONLY|noFollowOpenFlag, 0, "read")' "${h}"; then
    echo "mutant gstoreo-class-wide-nofollow: over-applied — the no-follow flag in the one home was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant gstoreo-class-wide-nofollow: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoreo-class-wide-nofollow: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation replaces exactly ReadWhole's open:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreo-class-wide-nofollow: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreo-class-wide-nofollow applied: every whole-file read refuses a link, boot path included"
