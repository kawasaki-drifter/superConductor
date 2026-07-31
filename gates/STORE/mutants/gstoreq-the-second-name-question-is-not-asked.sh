#!/usr/bin/env sh
# MUTANT for G-STOREq, CLAUSE 1 + CLAUSE 2 — THE PROVENANCE QUESTION IS NOT ASKED AT ALL.
# OPEN-FINDINGS 24SEC-8 (MED, prover pass 61, RUN not READ), gates/STORE/CONTRACT.md.
#
# THE DEFECT: `ReadWholeNoFollow` goes back to the body it had at a0230d75 — the no-follow open, then the
# shared bound. The one bit it keeps is the one it was named for: O_NOFOLLOW still refuses a SYMLINK at the
# derived manifest path, so 24SEC-5 stays closed and G-STOREo stays green throughout. What it loses is the
# question 24SEC-8 is: are the bytes at that ordinary regular file ALSO somewhere else.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is a REVERT to the line every version of this file carried until
# bed6488d, and it is what a merge resolution that took the older side produces — silently, with the whole
# of `refuseASecondName` and its 50-line doc comment still sitting in the file arguing for a call that is
# no longer made. There is no guard deleted from a security-looking block; the diff is a function body that
# got three lines shorter.
#
# WHAT IT COSTS, MEASURED BY THE PROVER AT f7529a1e ON THE DAY THE SYMLINK FIX LANDED and reproduced by this
# gate at HEAD: Available==TRUE, Resolve returning the OUT-OF-ROOT file's own sha256 as the artefact's
# IDENTITY with err==nil, Open() handing back its bytes verbatim through the seam router.NewVerifying is
# wired with, VerifyArtefact==NIL against the out-of-root file's own pin. Beside it two operator-visible
# oracles: the EXACT-SIZE oracle (3000017 bytes named in a refusal over a file the linker needs no read
# permission on) and the FIRST-BYTE oracle (json's "invalid character 'O'"). The manifest is the Merkle root
# docs/01 §2.3 hangs the whole identity chain from, so this is an out-of-root IDENTITY read.
#
# WHAT IT MUST NOT RED, checked below rather than reasoned about: G-STOREq's CROSS-CRITERION half (the
# operator's own loadout still has a second name and must still load — this mutant removes a refusal, so
# that half cannot be what reds), G-STOREo (the no-follow open is untouched), G-STOREp (both derivations
# still ask), G-STOREn, G-STOREi, and the whole of gates/bounded-read (the bound and the one home are
# untouched).
#
# ITS POST-CONDITIONS ARE SITE-SCOPED AND NOT WHOLE-FILE, which is builder hole H-r29-4 paid rather than
# restated: `refuseASecondName` is named THREE times in this file after the mutation — its own definition,
# its doc comment, and ReadWholeNoFollow's own header — so a whole-file grep for the symbol says nothing
# whatever about whether the CALL survived. The check below reads the function body alone.
set -eu

r="core/artefact/read.go"
[ -f "${r}" ] || { echo "mutant gstoreq-question-not-asked: ${r} missing" >&2; exit 1; }

# --- Anchor: the enclosing function, then the exact call, INSIDE it -------------------------------------
if [ "$(grep -cF 'func ReadWholeNoFollow(path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant gstoreq-question-not-asked: ReadWholeNoFollow is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant gstoreq-question-not-asked: the provenance question is not asked inside" >&2
    echo "  ReadWholeNoFollow, which is the state this mutant exists to perturb — ROTTED; re-author it" >&2
    exit 1
fi
# And the OTHER entry point must NOT be asking, or a RED could be about the class rather than about this
# site — that asymmetry is the whole of G-STOREq's cross-criterion half.
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-question-not-asked: ReadWhole ALSO asks the question, so removing it from the" >&2
    echo "  no-follow entry point no longer isolates one site — ROTTED; re-author it" >&2
    exit 1
fi

# `|` as the delimiter: the replacement carries a Go comment, so `#` would terminate the pattern at the
# first `//` (measured at g-br-a), and `{}` makes perl count the braces this multi-line block contains.
#
# THE BLOCK IS QUOTED AROUND ITS COMMENT AND NOT THROUGH IT, and that is a shell fact rather than a
# stylistic one: the four comment lines inside this block contain APOSTROPHES (*"readWholeOpened's defer"*,
# *"openDecided's own rule"*), and an apostrophe inside a single-quoted `perl -e` argument ends the
# argument. The first draft of this mutant did exactly that and died with *"Substitution pattern not
# terminated"* — which the runner correctly reported as FAILED TO APPLY rather than as a verdict. So the
# comment lines are matched as a SHAPE, `(?:\t\t//…)*`, which also means the mutant does not rot the day
# somebody rewords them.
perl -0pi -e 's|\Q	if serr := refuseASecondName(fi, path); serr != nil {\E\n(?:\t\t//[^\n]*\n)*\Q		_ = f.Close()
		return nil, serr
	}
\E|\t// MUTANT gstoreq-question-not-asked: the no-follow entry point asks about the entry TYPE and nothing else\n|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# ReadWholeNoFollow's own doc comment keeps its whole last paragraph — "AND SINCE 24SEC-8 IT ALSO REFUSES
# AN ARTEFACT WHOSE BYTES HAVE A SECOND NAME" — directly above a body that does no such thing, and
# refuseASecondName's 50-line comment still explains at length why the answer comes from the descriptor of
# a call that is no longer made. The mutated tree argues against itself twice in one file. Nothing below
# reads prose.
grep -qF 'MUTANT gstoreq-question-not-asked' "${r}" || {
    echo "mutant gstoreq-question-not-asked: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-question-not-asked: ReadWholeNoFollow still asks — the mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'return readWholeOpened(f, fi, path, max)')" != "1" ]; then
    echo "mutant gstoreq-question-not-asked: the no-follow entry point no longer reaches the one home —" >&2
    echo "  over-applied; this mutant removes ONE question and changes nothing about the bound" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE NO-FOLLOW OPEN SURVIVES. 24SEC-5 stays closed under this mutant, which is what makes its RED a
#     statement about the SECOND NAME and not about the symlink — G-STOREo's defect arm must stay GREEN.
if ! grep -qxF '	f, fi, err := OpenRegularNoFollow(path)' "${r}"; then
    echo "mutant gstoreq-question-not-asked: over-applied — the no-follow open was disturbed" >&2
    exit 1
fi
# (b) refuseASecondName ITSELF is left whole. This is a CALLER-side revert: deleting the answer would be a
#     bigger diff that certifies the same thing less precisely, and it would make the mutation about a
#     mechanism (st_nlink) rather than about a site.
if ! grep -qxF 'func refuseASecondName(fi os.FileInfo, path string) error {' "${r}"; then
    echo "mutant gstoreq-question-not-asked: over-applied — refuseASecondName itself was removed; this" >&2
    echo "  mutant un-asks the question at one site and leaves the answer standing" >&2
    exit 1
fi
if ! grep -qxF '	if names > 1 {' "${r}"; then
    echo "mutant gstoreq-question-not-asked: over-applied — the sole-name test itself was disturbed" >&2
    exit 1
fi
# (c) THE ONE HOME IS UNTOUCHED — bound, LimitReader, overshoot detector. Perturbing those would red
#     gates/bounded-read and G-STOREo's size control, and would certify nothing about 24SEC-8.
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant gstoreq-question-not-asked: over-applied — the bound in the one home was disturbed" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant gstoreq-question-not-asked: over-applied — the LimitReader (24COST-P3) was disturbed" >&2
    exit 1
fi
# (d) ReadWhole still does NOT ask, so the cross-criterion half stays green for the reason it is green at
#     HEAD and not because this mutation reached it.
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-question-not-asked: over-applied — ReadWhole was given the question" >&2
    exit 1
fi
# (e) The store still reads its manifest through the entry point being perturbed, or this is about nothing.
if ! grep -qxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' services/inference/ollama_store.go; then
    echo "mutant gstoreq-question-not-asked: over-applied — the manifest read no longer goes through" >&2
    echo "  ReadWholeNoFollow" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant gstoreq-question-not-asked: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: seven lines out (the call, its comment and its close-and-return), one marker in, one file.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "7" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoreq-question-not-asked: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation removes exactly the provenance question:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreq-question-not-asked: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreq-question-not-asked applied: bytes that merely have a name in the store are read as the appliance's own"
