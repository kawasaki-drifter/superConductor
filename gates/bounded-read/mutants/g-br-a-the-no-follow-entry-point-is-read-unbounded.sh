#!/usr/bin/env sh
# MUTANT for G-BR-a, SITE 3 THROUGH THE SECOND ENTRY POINT — BR-9's *the same bound* IS AN EFFECT, NOT A
# PROMISE. gates/bounded-read/CONTRACT.md §2 (BR-1/BR-2), §6 (BR-9); builder hole H-r28-3.
#
# WHY THERE ARE NOW TWO MUTANTS ON THIS GATE. g-br-a-the-loadout-is-read-unbounded.sh un-plumbs site 1,
# which reaches the one home through `ReadWhole`. Since 24SEC-5 site 3 reaches it through a DIFFERENT
# ENTRY POINT — `ReadWholeNoFollow` — and the loadout mutant cannot say anything about that path. BR-9's
# claim is that the second entry point differs from the first by ONE BIT in the direction of travel and
# shares everything below it: one bound, one LimitReader, one +1 overshoot detector. **That claim was
# contracted and unobserved.** The builder measured that it is observable as an EFFECT rather than as a
# source-text count (REPORT-24SEC-5-builder.md, H-r28-3) — *"a source-text count is the regex over source
# text the reviewer has been wrong with before"* — and offered the measurement without building it,
# because a mutant is a `gates/` file. This is that measurement, recorded.
#
# THE DEFECT: `ReadWholeNoFollow` stops calling `readWholeOpened` and grows its own body. It keeps the one
# bit it exists for — the open is still `OpenRegularNoFollow`, so a symlink at the derived manifest path
# is still refused and 24SEC-5 is still closed — and it loses everything the sharing bought: the bound,
# the LimitReader, the overshoot detector. Five lines.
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
# WHAT IT MUST NOT RED, and this is the asymmetry that makes it a statement about the SECOND ENTRY POINT:
# G-BR-a's other two subtests stay GREEN — the loadout and the DEK blob reach the bound through
# `ReadWhole`, which is untouched — as do G-BR-b/c/d and the whole of gates/loadverify. MEASURED at this
# acceptance:
#     TestG_BR_a/the_loadout_manifest    PASS      TestG_BR_a/the_wrapped-DEK_blob   PASS
#     TestG_BR_a/the_Ollama_manifest     FAIL      TestG_BR_d (both subtests)        PASS
#
# AND IT DOES RED gates/STORE's TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot, which is not a
# side effect to apologise for — IT IS THE ONE-HOME PROPERTY BEING OBSERVED. One perturbation of the
# SHARING (not of the bound; the bound below is asserted untouched) reds a gate in gates/bounded-read AND
# a gate in gates/STORE, because both units' artefacts really do arrive at the same arithmetic. Under a
# two-copy shape, perturbing one would red one and the other would stand. G-STOREo's DEFECT ARM stays
# GREEN throughout, which is what says the link decision was not what this mutant touched.
set -eu

r="core/artefact/read.go"
s="services/inference/ollama_store.go"
[ -f "${r}" ] || { echo "mutant g-br-a-nofollow-unbounded: ${r} missing" >&2; exit 1; }
[ -f "${s}" ] || { echo "mutant g-br-a-nofollow-unbounded: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then its whole body. The body is the anchor rather than
# one line of it because `return readWholeOpened(f, fi, path, max)` appears TWICE — once per entry point,
# which is the very property under test — so no single-line anchor can tell them apart.
if [ "$(grep -cF 'func ReadWholeNoFollow(path string, max int64) ([]byte, error) {' "${r}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: ReadWholeNoFollow is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	f, fi, err := OpenRegularNoFollow(path)' "${r}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the no-follow open is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cF 'return readWholeOpened(f, fi, path, max)' "${r}")" != "2" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the two entry points do not BOTH reach the one home, which is" >&2
    echo "  the state this mutant exists to perturb — it has ROTTED; re-author it" >&2
    exit 1
fi
# And site 3 must still be pointed at the entry point being perturbed, or this mutant is about nothing.
if [ "$(grep -cxF '	raw, err = artefact.ReadWholeNoFollow(path, artefact.ControlFileMax)' "${s}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: site 3 no longer reads through ReadWholeNoFollow — ROTTED" >&2
    exit 1
fi

# `|` as the delimiter: the replacement carries a Go comment, so `#` would terminate the pattern at the
# first `//`, and `{}` makes perl count the braces this multi-line body contains.
perl -0pi -e 's|\Q	f, fi, err := OpenRegularNoFollow(path)
	if err != nil {
		return nil, err
	}
	return readWholeOpened(f, fi, path, max)\E\n|\tf, _, err := OpenRegularNoFollow(path)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\t_ = f.Close() // MUTANT g-br-a-nofollow-unbounded: the second entry point grew its own body\n\treturn os.ReadFile(path)\n|' "${r}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# ReadWholeNoFollow's doc comment keeps the whole of BR-9's sharing claim — "Everything below the flag is
# unchanged and SHARED: the same bound, the same LimitReader, the same +1 overshoot detector" — directly
# above a body that shares none of it, and readWholeOpened's own comment still says "both entry points
# above reach it". The mutated tree argues against itself twice in one file. Nothing below reads prose.
grep -qF 'MUTANT g-br-a-nofollow-unbounded' "${r}" || {
    echo "mutant g-br-a-nofollow-unbounded: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'return readWholeOpened(f, fi, path, max)' "${r}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the second entry point still reaches the one home — the" >&2
    echo "  mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cxF '	return os.ReadFile(path)' "${r}")" != "1" ]; then
    echo "mutant g-br-a-nofollow-unbounded: the unbounded read was not installed exactly once" >&2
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
if ! grep -qxF '	f, fi, err := OpenRegular(path)' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — ReadWhole's own open was disturbed; sites 1, 2," >&2
    echo "  4, 5 and 6 must keep working or the subtest asymmetry that makes this mutant a statement" >&2
    echo "  about ONE entry point is gone" >&2
    exit 1
fi
# (b) THE LINK DECISION SURVIVES. 24SEC-5 stays closed under this mutant, which is what makes its RED a
#     statement about the BOUND and not about the symlink — G-STOREo's defect arm must stay GREEN.
if ! grep -qF 'f, _, err := OpenRegularNoFollow(path)' "${r}"; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — the no-follow open was removed from the second" >&2
    echo "  entry point. This mutant takes the BOUND away and leaves 24SEC-5's fix standing" >&2
    exit 1
fi
if ! grep -qF 'func OpenRegularNoFollow(path string) (*os.File, os.FileInfo, error) {' core/artefact/open.go; then
    echo "mutant g-br-a-nofollow-unbounded: over-applied — OpenRegularNoFollow itself was disturbed" >&2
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

# GUARD THE DIFF: the open's second return value dropped, the shared call replaced by a close and an
# unbounded read. One file.
d="$(git diff -U0 HEAD -- "${r}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ] || [ "${added}" != "3" ]; then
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
