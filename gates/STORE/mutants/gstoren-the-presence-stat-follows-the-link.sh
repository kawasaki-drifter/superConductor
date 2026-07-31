#!/usr/bin/env sh
# MUTANT for G-STOREn, HALF 1 of 2 — THE PRESENCE ORACLE ASKS ABOUT THE NAME AGAIN.
# OPEN-FINDINGS 24SEC-3 (MED, prover pass 58), gates/STORE/CONTRACT.md.
#
# G-STOREn's property has TWO FACES and a fix could close one and leave the other, so it has two mutants.
# This one perturbs the PRESENCE half (Available -> statBlob, the per-routing-decision stat). Its sibling
# gstoren-the-streaming-open-follows-the-link.sh perturbs the CONTENT half (verifyBlob's open). Prover
# pass 59 measured both halves red independently, which is why one mutant would have been a lie about
# what this gate certifies: a mutant that reds a two-armed gate through either arm cannot tell the
# reviewer that BOTH arms have teeth.
#
# THE DEFECT, AND IT IS ONE LETTER. `os.Lstat` becomes `os.Stat`. That is the entire mutation, and it is
# the entire finding: `Clean`+`HasPrefix` one function up judges the NAME, and `stat(2)` resolves the
# OBJECT — so a symlink planted at a PERFECTLY WELL-FORMED blob path (blobs/sha256-<64 hex>, which
# satisfies every rule G-STOREl and G-STOREk freeze) is followed straight out of the store root, and
# Available becomes an existence-and-size oracle over any path the link reaches. Measured at 980c75c9
# through the shipped entry point: Available == TRUE over a canary outside the root.
#
# THE ENTRY-KIND REFUSAL IS DELIBERATELY LEFT STANDING, and that is what makes this mutant sharp rather
# than merely large. `!info.Mode().IsRegular()` survives the mutation intact — so the mutated store still
# refuses a directory and a fifo at a blob name, and it STILL fails G-STOREn, because `os.Stat` answers
# that question about the link's TARGET. The property is not "ask what kind of thing it is"; it is "ask
# about the DIRECTORY ENTRY AT THIS NAME rather than about whatever it points at". A mutant that deleted
# both would leave a reviewer unable to tell which of them the gate is observing. This one cannot be
# misread.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: `os.Stat` is the idiom, `os.Lstat` is the exception, and every other
# presence check a Go engineer has ever written uses the former. It reads in a diff as a typo correction.
# It is also EXACTLY the pre-24SEC-3 line — this mutant reproduces the shipped defect verbatim, which is
# docs/03 §3's standard for a mutant that is not theatre.
#
# WHAT IT MUST NOT RED, and each is checked below rather than reasoned about: G-STOREh (the Size()>0
# clause is untouched), G-STOREd (no hash enters Available), G-STOREk/G-STOREl (blobPath's containment
# and validateDigest's shape rule are untouched), and the CONTENT half of G-STOREn itself — verifyBlob
# still opens with O_NOFOLLOW, so the disclosure assertion in arm 1 and the nil-return assertion in arm 2
# both still pass. This mutant reds G-STOREn on the two `Available(...)==true` assertions and on nothing
# else. MEASURED at the 24SEC-3 acceptance, not asserted.
set -eu

s="services/inference/ollama_store.go"
[ -f "${s}" ] || { echo "mutant gstoren-following-stat: ${s} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function first, then the exact line. `os.Lstat` appears once in the
# whole file today, but anchoring on a bare count would let this mutant land in some future second Lstat
# and certify nothing (REVIEW-24SEC-2-accept §6.3: gstorei's perl had no /g and took the FIRST match, and
# blobPath sits 140 lines above manifestPath).
if [ "$(grep -cF 'func (s *OllamaStore) statBlob(digest string) (os.FileInfo, error) {' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-stat: statBlob is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	info, err := os.Lstat(path)' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-stat: the link-blind stat is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	if !info.Mode().IsRegular() {' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-stat: statBlob's entry-kind refusal is not where this mutant expects" >&2
    echo "  it — this mutant LEAVES it standing on purpose and must know it is there; re-author it" >&2
    exit 1
fi

perl -0pi -e 's{\Q	info, err := os.Lstat(path)\E\n}{\tinfo, err := os.Stat(path) // MUTANT gstoren-following-stat: the ordinary stat, which resolves what the name points AT\n}' "${s}"

# --- Verify against CODE, never against a comment (docs/04 #5) -----------------------------------------
# statBlob's doc comment is the longest in the file and states this property in full — "os.Lstat is the
# same syscall asked without that credulity", "the directory entry at this name must itself be the blob".
# EVERY WORD OF IT SURVIVES this mutation. The mutated tree argues against itself, at length, in the
# function it is wrong in. Nothing below reads a comment.
grep -qF 'MUTANT gstoren-following-stat' "${s}" || {
    echo "mutant gstoren-following-stat: marker absent" >&2; exit 1; }
if grep -qF 'os.Lstat(' "${s}"; then
    echo "mutant gstoren-following-stat: the link-blind stat SURVIVES — the mutation did not land" >&2
    exit 1
fi
if [ "$(grep -cF 'os.Stat(path)' "${s}")" != "1" ]; then
    echo "mutant gstoren-following-stat: the following stat was not installed exactly once" >&2
    exit 1
fi

# --- Over-application, in every direction that matters -------------------------------------------------
# (a) The entry-kind refusal STAYS. If it went too, this mutant would be perturbing two properties and its
#     RED would attribute to neither.
if ! grep -qxF '	if !info.Mode().IsRegular() {' "${s}"; then
    echo "mutant gstoren-following-stat: over-applied — statBlob's entry-kind refusal was disturbed; this" >&2
    echo "  mutant removes ONLY the question about the directory entry, never the question about the kind" >&2
    exit 1
fi
# (b) The CONTENT half of G-STOREn stays armed, so this mutant's RED is the presence half's alone.
if ! grep -qxF '	f, _, err := artefact.OpenRegularNoFollow(path)' "${s}"; then
    echo "mutant gstoren-following-stat: over-applied — verifyBlob's no-follow open (the OTHER half of" >&2
    echo "  24SEC-3, and this gate's sibling mutant) was disturbed" >&2
    exit 1
fi
# (c) G-STOREh's size clause and Available's use of statBlob.
if ! grep -qF 'if err != nil || info.Size() == 0 {' "${s}"; then
    echo "mutant gstoren-following-stat: over-applied — G-STOREh's Size()>0 clause was disturbed" >&2
    exit 1
fi
if ! sed -n '/^func (s \*OllamaStore) Available(/,/^}/p' "${s}" | grep -qF 's.statBlob(b.Digest)'; then
    echo "mutant gstoren-following-stat: over-applied — Available no longer routes through statBlob" >&2
    exit 1
fi
# (d) 24SEC-2's guards, which are G-STOREk's and G-STOREl's.
if ! grep -qF 'escapes the store'"'"'s blob directory' "${s}"; then
    echo "mutant gstoren-following-stat: over-applied — blobPath's containment refusal (G-STOREk) was" >&2
    echo "  disturbed" >&2
    exit 1
fi
if ! grep -qF 'func validateDigest(digest string) error {' "${s}"; then
    echo "mutant gstoren-following-stat: over-applied — the shape rule (G-STOREl/G-STOREm) was disturbed" >&2
    exit 1
fi
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant gstoren-following-stat: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: one line out, one in, one file.
d="$(git diff -U0 HEAD -- "${s}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ] || [ "${added}" != "1" ]; then
    echo "mutant gstoren-following-stat: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation replaces exactly the presence stat:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant gstoren-following-stat: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant gstoren-following-stat applied: the presence oracle resolves the name instead of the object"
