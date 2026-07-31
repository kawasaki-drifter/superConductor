#!/usr/bin/env sh
# MUTANT for G-BR-a, SITE 3 THROUGH THE SECOND ENTRY POINT — BR-9's *the same bound* IS AN EFFECT, NOT A
# PROMISE. gates/bounded-read/CONTRACT.md §2 (BR-1/BR-2), §6 (BR-9); builder hole H-r28-3.
#
# RE-AUTHORED AT THE 24SEC-8 ACCEPTANCE, AND THE ROT WAS PREDICTED BEFORE IT HAPPENED. The builder priced
# two placements for 24SEC-8's fix against this mutant corpus BEFORE writing the code
# (REPORT-24SEC-8-builder.md §3): shape D — the refusal inside `ReadWholeNoFollow`'s body — was costed at
# exactly one rotted mutant, THIS ONE, against ~9 for the alternative, and the alternative also destroyed
# `gstoreo-the-manifest-read-follows-the-link`'s attribution. It rotted as predicted and
# `--verify-applies` reported it: *marker absent*. Its pattern matched the three-line body as one block,
# and the body grew three lines in the middle.
#
# WHAT CHANGED IN THE RE-AUTHORING, AND IT IS H-r29-4 PAID RATHER THAN RESTATED. The old version anchored
# and post-checked on WHOLE-FILE counts — `grep -cF 'return readWholeOpened(f, fi, path, max)' == 2`, then
# `== 1` afterwards. That predicate is true of trees this mutant has no business in: it counts an idiom
# with a second instance by construction, which is exactly the shape that rotted
# `gstoren-the-entry-kind-question-is-narrowed`. Every anchor and every post-condition below is now read
# out of ONE FUNCTION BODY at a time (`sed -n '/^func X(/,/^}/p'`), so a claim about the no-follow entry
# point cannot be satisfied by ReadWhole and vice versa.
#
# WHY THERE ARE TWO MUTANTS ON THIS GATE. g-br-a-the-loadout-is-read-unbounded.sh un-plumbs site 1, which
# reaches the one home through `ReadWhole`. Since 24SEC-5 site 3 reaches it through a DIFFERENT ENTRY
# POINT — `ReadWholeNoFollow` — and the loadout mutant cannot say anything about that path. BR-9's claim is
# that the second entry point differs from the first by ONE BIT in the direction of travel and shares
# everything below it: one bound, one LimitReader, one +1 overshoot detector. **That claim was contracted
# and unobserved.** The builder measured that it is observable as an EFFECT rather than as a source-text
# count (REPORT-24SEC-5-builder.md, H-r28-3) — *"a source-text count is the regex over source text the
# reviewer has been wrong with before"* — and offered the measurement without building it, because a mutant
# is a `gates/` file. This is that measurement, recorded.
#
# THE DEFECT: `ReadWholeNoFollow` stops calling `readWholeOpened` and grows its own body. It keeps BOTH of
# the bits it exists for — the open is still `OpenRegularNoFollow`, so a symlink at the derived manifest
# path is still refused (24SEC-5), and the sole-name refusal still fires, so bytes with a second name are
# still refused (24SEC-8) — and it loses everything the SHARING bought: the bound, the LimitReader, the
# overshoot detector. That both security refusals survive is not incidental: it is what makes this mutant's
# RED a statement about the BOUND, and it is why G-STOREo's and G-STOREq's defect arms must stay green
# under it, asserted below.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the ALTERNATIVE FIX SHAPE half-written. Shape A —
# `OpenRegularNoFollow` plus the bound arithmetic re-written at the call site — was a live candidate for
# this row, priced by the builder in a clone (REPORT-r27-dry-builder.md) and rejected by the reviewer for
# exactly this reason (REVIEW-24SEC-5-gate.md §4, reason 1: *"shape A puts a second copy of the bound
# arithmetic in the tree"*, citing 24COST-P7's own note that *"the fix that created the second copy would
# have re-armed the finding it was closing"*). A second copy that is written and then drifts is the
# ordinary way that happens; a second copy that is never written at all is this mutant. Both are what BR-3
# exists to forbid, and the second is what an ordinary careless implementation of shape A looks like.
#
# WHAT IT COSTS: site 3 is the Ollama manifest read, reached by `Resolve`, `Available`, `Open` and
# `VerifyArtefact` — every public method of the store. `os.ReadFile` sizes its buffer from the artefact's
# APPARENT size, so a manifest of 1 PiB apparent and one allocated block takes `Resolve` out through
# `makeslice: cap out of range`. No adversary is required: a truncated write into the operator's own
# Ollama store does it.
#
# WHAT IT MUST NOT RED: G-BR-a's other two subtests stay GREEN — the loadout and the DEK blob reach the
# bound through `ReadWhole`, which is untouched — as do G-BR-b/c/d, the whole of gates/loadverify, and both
# defect arms named above. MEASURED at the 24SEC-5 acceptance and again at this one:
#     TestG_BR_a/the_loadout_manifest    PASS      TestG_BR_a/the_wrapped-DEK_blob   PASS
#     TestG_BR_a/the_Ollama_manifest     FAIL      TestG_BR_d (both subtests)        PASS
#
# AND IT DOES RED gates/STORE's TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot, which is not a
# side effect to apologise for — IT IS THE ONE-HOME PROPERTY BEING OBSERVED. One perturbation of the
# SHARING (not of the bound; the bound below is asserted untouched) reds a gate in gates/bounded-read AND
# a gate in gates/STORE, because both units' artefacts really do arrive at the same arithmetic. Under a
# two-copy shape, perturbing one would red one and the other would stand.
set -eu

r="core/artefact/read.go"
s="services/inference/ollama_store.go"
[ -f "${r}" ] || { echo "mutant g-br-a-nofollow-unbounded: ${r} missing" >&2; exit 1; }
[ -f "${s}" ] || { echo "mutant g-br-a-nofollow-unbounded: ${s} missing" >&2; exit 1; }

# --- Anchor: the enclosing function, then its contents, SITE-SCOPED ------------------------------------
if [ "$(grep -cF 'func ReadWholeNoFollow(path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: ReadWholeNoFollow is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -cxF '	f, fi, err := OpenRegularNoFollow(path)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the no-follow open is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# BOTH entry points must reach the one home — one each, read out of their own bodies rather than counted
# over the file. That is the state this mutant exists to perturb, and it is the claim BR-9 makes.
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'return readWholeOpened(f, fi, path, max)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the no-follow entry point does not reach the one home, which" >&2
    echo "  is the state this mutant exists to perturb — it has ROTTED; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'return readWholeOpened(f, fi, path, max)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the FIRST entry point does not reach the one home, so the" >&2
    echo "  asymmetry that makes this mutant a statement about ONE of them is gone — ROTTED; re-author it" >&2
    exit 1
fi
# The sole-name refusal (24SEC-8, bed6488d) sits between the open and the read and this mutant PRESERVES
# it. Anchored so that if it ever moves, this mutant rots LOUDLY rather than quietly deleting it.
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the sole-name refusal is not in ReadWholeNoFollow where this" >&2
    echo "  mutant expects to preserve it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# And site 3 must still be pointed at the entry point being perturbed, or this mutant is about nothing.
if [ "$(grep -cxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: site 3 no longer reads through ReadWholeNoFollow — ROTTED" >&2
    exit 1
fi

# `|` as the delimiter: the replacement carries a Go comment, so `#` would terminate the pattern at the
# first `//`, and `{}` makes perl count the braces this multi-line body contains.
#
# THE REFUSAL BLOCK IS MATCHED AS A SHAPE AND PUT BACK VERBATIM THROUGH `$1`. Two reasons, both measured at
# this acceptance: its comment lines contain APOSTROPHES (*"readWholeOpened's defer"*), and an apostrophe
# inside a single-quoted `perl -e` argument ends the argument — the first draft of a sibling mutant died
# with *Substitution pattern not terminated*, which the runner correctly called FAILED TO APPLY. Matching
# them as a shape also means a rewording of those comments does not rot this mutant a second time.
perl -0pi -e 's|\Q	if serr := refuseASecondName(fi, path); serr != nil {\E\n((?:\t\t//[^\n]*\n)*)\Q		_ = f.Close()
		return nil, serr
	}
	return readWholeOpened(f, fi, path, max)
\E|\tif serr := refuseASecondName(fi, path); serr != nil {\n$1\t\t_ = f.Close()\n\t\treturn nil, serr\n\t}\n\t_ = f.Close() // MUTANT g-br-a-nofollow-unbounded: the second entry point grew its own body\n\treturn os.ReadFile(path)\n|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# ReadWholeNoFollow's doc comment keeps the whole of BR-9's sharing claim — "Everything below the flag is
# unchanged and SHARED: the same bound, the same LimitReader, the same +1 overshoot detector" — directly
# above a body that shares none of it, and readWholeOpened's own comment still says "both entry points
# above reach it". The mutated tree argues against itself twice in one file. Nothing below reads prose.
grep -qF 'MUTANT g-br-a-nofollow-unbounded' "${r}" || {
    echo "mutant g-br-a-nofollow-unbounded: marker absent" >&2; exit 1; }
# The CALL FORM and not the bare identifier, and this is the reviewer's own error caught by running it: the
# refusal block this mutant PRESERVES carries a comment reading *"not by readWholeOpened's defer"*, so a
# post-condition counting the symbol reported *the mutation did not land* over a tree where it had landed
# perfectly. A post-condition that reads a comment is docs/04 #5 arriving inside the check written to
# enforce it. Measured at this acceptance; the paren is what makes it code.
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'readWholeOpened(')" != "0" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the second entry point still reaches the one home — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -cxF '	return os.ReadFile(path)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the unbounded read was not installed exactly once in the" >&2
    echo "  no-follow entry point" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE ONE HOME IS UNTOUCHED — the bound, the LimitReader and the overshoot detector are all still
#     there, and still reached by ReadWhole. This mutant's claim is that a SECOND ENTRY POINT stopped
#     sharing them, not that the answer is gone. Gutting readWholeOpened would red all three of G-BR-a's
#     subtests and G-BR-d as well, and would certify nothing about BR-9.
if ! grep -qxF '	if fi.Size() > max {' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the bound in the one home was disturbed" >&2
    exit 1
fi
if ! grep -qF 'body, rerr := io.ReadAll(io.LimitReader(f, fi.Size()+1))' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the LimitReader (24COST-P3) was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if int64(len(body)) > fi.Size() {' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the overshoot detector (G-BR-d) was disturbed" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'return readWholeOpened(f, fi, path, max)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — ReadWhole stopped reaching the one home; sites" >&2
    echo "  1, 2, 4, 5 and 6 must keep working or the subtest asymmetry that makes this mutant a" >&2
    echo "  statement about ONE entry point is gone" >&2
    exit 1
fi
if ! grep -qxF '	f, fi, err := OpenRegular(path)' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — ReadWhole's own open was disturbed" >&2
    exit 1
fi
# (b) BOTH SECURITY REFUSALS SURVIVE, which is what makes this RED a statement about the BOUND. 24SEC-5:
#     the no-follow open. 24SEC-8: the sole-name refusal, still above the read, still on the descriptor.
#     G-STOREo's and G-STOREq's defect arms must stay GREEN under this mutant.
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'OpenRegularNoFollow(path)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the no-follow open was removed from the second" >&2
    echo "  entry point. This mutant takes the BOUND away and leaves 24SEC-5's fix standing" >&2
    exit 1
fi
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the sole-name refusal (24SEC-8, G-STOREq) was" >&2
    echo "  removed from the second entry point. This mutant takes the BOUND away and leaves that fix" >&2
    echo "  standing" >&2
    exit 1
fi
q="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'refuseASecondName(fi, path)' | cut -d: -f1)"
u="$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -n 'return os.ReadFile(path)' | cut -d: -f1)"
if [ -z "${q}" ] || [ -z "${u}" ] || [ "${q}" -ge "${u}" ]; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the sole-name refusal is no longer asked" >&2
    echo "  BEFORE the read; that ORDER is G-STOREq's own clause and this mutant must not perturb it" >&2
    exit 1
fi
if ! grep -qF 'func OpenRegularNoFollow(path string) (*os.File, os.FileInfo, error) {' core/artefact/open.go; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — OpenRegularNoFollow itself was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if names > 1 {' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the sole-name test itself was disturbed" >&2
    exit 1
fi
# (c) The other two sites in this gate's table must still ask, exactly as the sibling mutant requires.
if ! grep -qF 'raw, err := artefact.ReadWhole(path, artefact.ControlFileMax)' services/inference/loadout.go; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the loadout's bound (site 1) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'blob, rerr := artefact.ReadWhole(blobPath, artefact.ControlFileMax)' core/dekblob/dekblob.go; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the DEK blob's bound (site 4) was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${r}" || true)" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the mutation touched files other than ${r}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: the shared call out, a close and an unbounded read in. One file. The refusal block above
# it is re-emitted byte-identical, so it does not appear in the diff at all — which is the check that it
# really was preserved rather than merely re-detected.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "2" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation gives the second entry point its own unbounded body:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-br-a-nofollow-unbounded: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-br-a-nofollow-unbounded applied: the derived-name entry point reads at whatever size it claims"
