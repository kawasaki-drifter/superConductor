#!/usr/bin/env sh
# MUTANT for G-STOREq, THE CROSS-CRITERION HALF — THE SOLE-NAME QUESTION IS ASKED IN THE SHARED HOME, SO
# THE OPERATOR OWN LOADOUT IS REFUSED AND THE APPLIANCE DOES NOT BOOT.
# OPEN-FINDINGS 24SEC-8 (MED, prover pass 61), gates/STORE/CONTRACT.md,
# core/artefact/open_unix.go (the asymmetry), cmd/scd/verbs_prod.go:44 (the log.Fatalf).
#
# THIS IS THE MUTANT THE GATE PREDICTED FOR ITSELF. REVIEW-24SEC-8-gate.md §7.5 recorded, before any fix
# existed, that TestGStoreQ_AnOperatorNamedArtefactMayStillHaveASecondName is GREEN AT HEAD and therefore
# proves nothing until its mutant exists — *"its job is to make one class of tomorrow fix impossible"* —
# and named the mutation: fold the link-count test into the shared home. The builder then measured it
# (REPORT-24SEC-8-builder.md §4, M6) and reported it dying at the right line for the right reason. A
# BOTH-HALVES control with no mutant is a comment; this is what makes it a gate.
#
# THE DEFECT: `OpenRegular` — the one home every read in the class goes through — asks `refuseASecondName`
# as well. The narrow entry point keeps asking too, so the manifest derivation is still closed and every
# defect clause of G-STOREq stays GREEN. Nothing is deleted; a check is ADDED.
#
# WHY IT IS A REAL SHIPPABLE DEFECT, and it is the cheapest fix for this row rather than a straw man. The
# whole of core/artefact exists on the sentence *a fix landed at one call site is a hypothesis about a
# CLASS, and the class is enumerable by grep* (24COST-P2, the package header). Applied here that sentence
# argues for exactly this mutation, and it is wrong — the criterion for 24SEC-8 is WHO NAMED THE ARTEFACT,
# not which link primitive is at it, so the class it generalises to is the derived-name openers and not
# every read. Defence in depth is the review comment that produces this patch, and BR-3 one home is what
# makes it look principled. It is the same shape 24SEC-5 rejected for O_NOFOLLOW, one row later.
#
# WHAT IT COSTS, and this is why the half is in this file rather than in gates/bounded-read: six of
# ReadWhole eleven production callers read artefacts the OPERATOR named. A dated provisioning artefact and
# a stable `loadout.json` kept as two directory entries for one file is ordinary administration — it is
# what scripts/provision-loadout.sh output invites, and it is what an operator reaches for INSTEAD of a
# symlink to avoid a dangling link. Under this mutation `inference.LoadManifest` refuses it,
# cmd/scd/verbs_prod.go:44 log.Fatalf on that error, and launchd KeepAlive restarts the daemon into the
# same refusal: a CRASH LOOP, not a degraded appliance (docs/00 §5, gates/superd KeepAlive).
#
# WHAT IT MUST NOT RED, and the asymmetry is the whole point: G-STOREq DEFECT ARM stays GREEN — the
# hard-linked manifest is still refused, by the narrow entry point that still asks — so the RED here is
# attributable to the CLASS having been widened and to nothing else.
#
# ITS POST-CONDITION IS SITE-SCOPED (H-r29-4): `refuseASecondName` appears in this package before and after
# the mutation, so a whole-file grep is true either way and would report success over an unmutated tree.
# The check below reads OpenRegular body alone, and asserts the narrow entry point separately.
set -eu

o="core/artefact/open.go"
r="core/artefact/read.go"
[ -f "${o}" ] || { echo "mutant gstoreq-asked-of-every-caller: ${o} missing" >&2; exit 1; }
[ -f "${r}" ] || { echo "mutant gstoreq-asked-of-every-caller: ${r} missing" >&2; exit 1; }

# --- Anchor: the shared home, and the fact that it does NOT ask today ----------------------------------
if [ "$(grep -cxF 'func OpenRegular(path string) (*os.File, os.FileInfo, error) {' "${o}")" != "1" ]; then
    echo "mutant gstoreq-asked-of-every-caller: OpenRegular is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func OpenRegular(/,/^}/p' "${o}" | grep -cxF '	return openDecided(path, os.O_RDONLY, 0, "read")')" != "1" ]; then
    echo "mutant gstoreq-asked-of-every-caller: OpenRegular body is not the single delegation this" >&2
    echo "  mutant expects — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(sed -n '/^func OpenRegular(/,/^}/p' "${o}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-asked-of-every-caller: the shared home ALREADY asks the sole-name question, so" >&2
    echo "  this mutant has nothing to widen and its RED would certify nothing; re-author it" >&2
    exit 1
fi
# The answer it will call must exist, in this package, with this signature.
if [ "$(grep -cxF 'func refuseASecondName(fi os.FileInfo, path string) error {' "${r}")" != "1" ]; then
    echo "mutant gstoreq-asked-of-every-caller: refuseASecondName is not where this mutant expects it —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
# And the boot path must still reach OpenRegular through ReadWhole, or this mutation cannot reach the
# loadout at all and the RED would be about something else.
if [ "$(sed -n '/^func ReadWhole(/,/^}/p' "${r}" | grep -c 'OpenRegular(path)')" != "1" ]; then
    echo "mutant gstoreq-asked-of-every-caller: ReadWhole no longer opens through the shared home —" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's|\Q	return openDecided(path, os.O_RDONLY, 0, "read")\E\n|\t// MUTANT gstoreq-asked-of-every-caller: a fix at one call site is a hypothesis about a CLASS\n\tf, fi, err := openDecided(path, os.O_RDONLY, 0, "read")\n\tif err != nil {\n\t\treturn nil, nil, err\n\t}\n\tif serr := refuseASecondName(fi, path); serr != nil {\n\t\t_ = f.Close()\n\t\treturn nil, nil, serr\n\t}\n\treturn f, fi, nil\n|' "${o}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# OpenRegularNoFollow doc comment keeps the whole of the asymmetry — *An artefact the OPERATOR named — a
# loadout, a pubkey, a config on the boot path — is the opposite case* — two functions below a shared home
# that now refuses exactly those. ReadWhole own comment still says it is for artefacts the operator named.
# The mutated tree argues against itself in three places. Nothing below reads prose.
grep -qF 'MUTANT gstoreq-asked-of-every-caller' "${o}" || {
    echo "mutant gstoreq-asked-of-every-caller: marker absent" >&2; exit 1; }
if [ "$(sed -n '/^func OpenRegular(/,/^}/p' "${o}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant gstoreq-asked-of-every-caller: the shared home does not ask the sole-name question —" >&2
    echo "  the mutation did not land" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) THE NARROW ENTRY POINT STILL ASKS. This is what keeps every defect clause of G-STOREq green and makes
#     the RED a statement about the CLASS. If this were a MOVE rather than a widening, the defect arm would
#     red too and the mutant would certify both halves at once, i.e. neither.
if [ "$(sed -n '/^func ReadWholeNoFollow(/,/^}/p' "${r}" | grep -c 'refuseASecondName(fi, path)')" != "1" ]; then
    echo "mutant gstoreq-asked-of-every-caller: over-applied — the narrow entry point stopped asking;" >&2
    echo "  this mutant WIDENS the class and removes nothing" >&2
    exit 1
fi
# (b) THE OTHER TWO OPENERS ARE UNTOUCHED. OpenRegularNoFollow must not acquire a second copy of the
#     question (it would then be asked twice on the manifest route), and OpenAppend is a write path that
#     24SEC-8 says nothing about — widening to it would red gates that are not this gate.
if [ "$(sed -n '/^func OpenRegularNoFollow(/,/^}/p' "${o}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-asked-of-every-caller: over-applied — OpenRegularNoFollow was given the question" >&2
    echo "  as well; the blob derivation is out of this row scope (candidate row 24SEC-12)" >&2
    exit 1
fi
if [ "$(sed -n '/^func OpenAppend(/,/^}/p' "${o}" | grep -c 'refuseASecondName')" != "0" ]; then
    echo "mutant gstoreq-asked-of-every-caller: over-applied — the APPEND path was given the question" >&2
    exit 1
fi
# (c) openDecided ITSELF is untouched — the entry-type refusal and the fstat on the descriptor are
#     24COST-P4 and BR-7, and perturbing them reds gates/bounded-read for reasons that are not this one.
if ! grep -qxF '	fi, serr := f.Stat()' "${o}"; then
    echo "mutant gstoreq-asked-of-every-caller: over-applied — openDecided fstat was disturbed" >&2
    exit 1
fi
if ! grep -qxF '	if !fi.Mode().IsRegular() {' "${o}"; then
    echo "mutant gstoreq-asked-of-every-caller: over-applied — the entry-type refusal was disturbed" >&2
    exit 1
fi
# (d) THE ANSWER IS UNWEAKENED: same threshold, same descriptor, same fail-safe branch.
if ! grep -qxF '	if names > 1 {' "${r}"; then
    echo "mutant gstoreq-asked-of-every-caller: over-applied — the sole-name test was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${o}" || true)" ]; then
    echo "mutant gstoreq-asked-of-every-caller: the mutation touched files other than ${o}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line of delegation out, ten in. One file — read.go is NOT touched, which is what
# makes this a statement about the shared home rather than about the fix.
d="$(git diff -U0 HEAD -- "${o}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "10" ]; then
    echo "mutant gstoreq-asked-of-every-caller: the diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation gives the shared home the sole-name question:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoreq-asked-of-every-caller: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoreq-asked-of-every-caller applied: every read in the class refuses an artefact with a second name"
