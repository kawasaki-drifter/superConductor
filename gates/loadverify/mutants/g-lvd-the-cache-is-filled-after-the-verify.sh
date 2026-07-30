#!/usr/bin/env sh
# MUTANT for G-LVd (CONCURRENT COLD REQUESTS FOR THE SAME (tag, manifest-digest) RUN STEP (2) EXACTLY ONCE —
# LV-4, gates/loadverify/CONTRACT.md, docs/01 §2.3 H1). **THIS IS THE CHEAPEST WRONG FIX FOR G-LVc, WRITTEN
# AS THE PRODUCT WOULD ACTUALLY HAVE SHIPPED IT.**
#
# THE DEFECT: `verifyOnce` becomes an ordinary check-then-fill cache — look the key up under the lock, drop
# the lock, run the verify, take the lock again and store the result. Every one of those steps is correct in
# isolation. The map is never touched without the mutex, so there is no data race for `-race` to find, no
# concurrent map write, no `fatal error`. It is the shape a competent engineer writes when told *"do not hold
# the lock across the slow call"*, and it is what closing G-LVc by the obvious route produces.
#
# WHAT IT COSTS: the ONCE. N concurrent first requests for the same cold tag all miss the cache, because
# nothing is in the cache until the first verify FINISHES — so all N run the ~9 s/artefact Merkle hash. On
# the real 21 GB NVFP4 coder that is minutes of duplicated work on the appliance's first cold burst, and it
# is the per-request blob-hash posture **the operator rejected on the merits** (`docs/01` §2.3 H1) arriving
# through the back door, under a function whose name is `verifyOnce` and whose doc comment says *"at most
# once per (name, pinnedDigest) for this Router's lifetime"*.
#
# WHY IT IS A REAL SHIPPABLE DEFECT AND NOT A STRAW MAN: the duplicated work is INVISIBLE in every way that
# is normally checked. Every request succeeds. Every answer is correct. There is no error, no race, no
# warning, and no test that counts calls will notice unless it was written to. The only symptom is that the
# first cold burst takes N times as long as it should — which on an appliance that is *supposed* to be slow
# on a cold artefact reads as the artefact being large. **The state is `verified` either way; what changed is
# when the appliance decides it is in flight, and that is the entire property.**
#
# WHY IT IS A SEPARATE MUTANT FROM DELETING `r.mu`: deleting the mutex reds this gate too, but it reds it via
# a Go `fatal error: concurrent map writes` — a crash, in the fixture, that no `recover` catches. A crash is
# a red for a reason nobody has to think about. This mutant makes the gate red on its OWN assertion, the
# call census, over a product that is otherwise entirely well-behaved: that is the difference between a gate
# that observes an effect and a gate that observes a segfault.
#
# WHAT IS DELIBERATELY LEFT INTACT: the `verification` value, its completion channel, the racer's wait on it,
# and every word of the doc comment — including *"The entry is inserted before its verify starts, so a racer
# for the same key finds it and waits on the channel rather than starting a second hash"*, which the mutated
# code contradicts three lines below. docs/04 #5.
#
# EFFECT: 8 concurrent first requests for the same cold (tag, manifest-digest) run step (2) 8 times ->
# G-LVd RED on its call census. G-LVc stays GREEN — no lock is held across the verify, so an unrelated tag is
# served throughout. The pair is the two halves of one property and this mutant proves the second half is
# load-bearing rather than decorative.
set -eu

f="services/router/router.go"
[ -f "${f}" ] || { echo "mutant g-lvd-fill-after-verify: ${f} missing" >&2; exit 1; }

# Anchored on the SITE: the enclosing function, then both ends of the region being re-shaped.
if [ "$(grep -cF 'func (r *Router) verifyOnce(name, pinnedDigest string) error {' "${f}")" != "1" ]; then
    echo "mutant g-lvd-fill-after-verify: verifyOnce is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	r.verified[key] = v' "${f}")" != "1" ]; then
    echo "mutant g-lvd-fill-after-verify: the cache insertion is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	close(v.done)' "${f}")" != "1" ]; then
    echo "mutant g-lvd-fill-after-verify: the completion close is not where this mutant expects it — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

# (1) the entry stops being created before the verify; (2) it is stored once the answer is known.
perl -0pi -e 's{\Q	v := &verification{done: make(chan struct{})}\E\n\Q	r.verified[key] = v\E\n\Q	r.mu.Unlock()\E\n}{\tr.mu.Unlock() // MUTANT g-lvd-fill-after-verify: the cache is filled when the answer is known\n\n\tv := &verification{done: make(chan struct{})}\n}' "${f}"
perl -0pi -e 's{\Q	close(v.done)\E\n}{\tclose(v.done)\n\n\tr.mu.Lock()\n\tr.verified[key] = v\n\tr.mu.Unlock()\n}' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
# `verifyOnce`'s doc comment survives entire, including "The entry is inserted before its verify starts, so
# a racer for the same key finds it and waits on the channel rather than starting a second hash" and the
# whole paragraph on why deleting the mutex is the wrong fix. So does the `mu covers THIS MAP AND NOTHING
# ELSE` note on the struct field. The tree argues for a property it no longer has. Nothing below reads a
# comment.
grep -qF 'MUTANT g-lvd-fill-after-verify' "${f}" || {
    echo "mutant g-lvd-fill-after-verify: marker absent" >&2; exit 1; }
# THE PROOF THE ORDER ACTUALLY INVERTED, structurally: within verifyOnce the insertion must now come AFTER
# the verify call. Line order is the whole mutation, so line order is what is asserted — a textual check
# that both lines exist would pass on the unmutated file.
ins="$(awk '/func \(r \*Router\) verifyOnce/{inf=1} inf && /r.verified\[key\] = v/{print NR; exit}' "${f}")"
ver="$(awk '/func \(r \*Router\) verifyOnce/{inf=1} inf && /v.err = r.verify\(name, pinnedDigest\)/{print NR; exit}' "${f}")"
if [ -z "${ins}" ] || [ -z "${ver}" ]; then
    echo "mutant g-lvd-fill-after-verify: could not locate the insertion and the verify in verifyOnce" >&2
    exit 1
fi
if [ "${ins}" -lt "${ver}" ]; then
    echo "mutant g-lvd-fill-after-verify: the cache is still filled at line ${ins}, BEFORE the verify at" >&2
    echo "  line ${ver} — the mutation did not land, and the once-ness is intact" >&2
    exit 1
fi

# Over-application, in every direction that matters.
#  - THE LOCK MUST STILL COVER THE MAP, both times. If the mutex went, this would be a data race and the
#    gate would red on a Go `fatal error` instead of on its census — a RED nobody can attribute, and a
#    different (louder) defect than the one this mutant claims to install.
if [ "$(grep -cxF '	r.mu.Lock()' "${f}")" != "2" ]; then
    echo "mutant g-lvd-fill-after-verify: over-applied — the map is no longer taken under the mutex twice;" >&2
    echo "  this mutant installs a well-behaved cache with the WRONG ORDER, not a data race" >&2
    exit 1
fi
# The pattern is ANCHORED TO A CODE LINE, and that is not fussiness — MEASURED here, on the first run. The
# unanchored form `grep -c 'r.mu.Unlock()'` counted FOUR, because `verifyOnce`'s doc comment REPRODUCES THE
# PRE-FIX CODE VERBATIM to explain what was wrong with it: "This used to be `r.mu.Lock(); defer
# r.mu.Unlock()` around the whole function". A textual count of the defect's own shape counts the ARGUMENT
# AGAINST IT as an instance of it. That is this project's law — verify against CODE, never against a comment
# — biting the check that enforces it.
if [ "$(grep -cE '^[[:space:]]+r\.mu\.Unlock\(\)' "${f}")" != "3" ]; then
    echo "mutant g-lvd-fill-after-verify: over-applied — the unlocks do not pair with the locks" >&2
    exit 1
fi
#  - THE LOCK MUST NOT SPAN THE VERIFY, or this would be g-lvc's mutant under another name and G-LVc would
#    red alongside G-LVd. The two halves of LV-3/LV-4 must stay separately perturbable.
# Anchored for the same measured reason as the census above: the doc comment quotes `defer r.mu.Unlock()` as
# the thing it is arguing against, so the unanchored form fires on the UNMUTATED file.
if grep -qE '^[[:space:]]+defer r\.mu\.Unlock\(\)' "${f}"; then
    echo "mutant g-lvd-fill-after-verify: over-applied — a deferred unlock would widen the lock across the" >&2
    echo "  verify, which is g-lvc's mutation and a different finding" >&2
    exit 1
fi
#  - THE VERIFY SEAM AND ITS WIRING MUST SURVIVE (G-LVa's subject, another obligation in this unit).
if ! grep -qxF '	v.err = r.verify(name, pinnedDigest)' "${f}"; then
    echo "mutant g-lvd-fill-after-verify: over-applied — the verify call itself was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if err := r.verifyOnce(e.Name, e.Digest); err != nil {' "${f}"; then
    echo "mutant g-lvd-fill-after-verify: over-applied — Serve's call into step (2) (G-LVa) was disturbed" >&2
    exit 1
fi
#  - and nothing outside the Router is touched.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${f}" || true)" ]; then
    echo "mutant g-lvd-fill-after-verify: the mutation touched files other than ${f}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi

# GUARD THE DIFF: two small blocks in one function, one file.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" -gt 4 ] || [ "${added}" -gt 9 ]; then
    echo "mutant g-lvd-fill-after-verify: the diff against HEAD is -${removed}/+${added} lines; the intended" >&2
    echo "  mutation moves the insertion to after the verify and nothing else:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-lvd-fill-after-verify: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g-lvd-fill-after-verify applied: every cold racer runs its own copy of the hash"
