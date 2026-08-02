#!/usr/bin/env sh
# MUTANT (G-RH-f, THE PROPERTY — 24SPILL-P14 (1)) — THE REFUSING HANDLER IS STILL DEFINED, STILL
# DOCUMENTED, AND NOT INSTALLED.
#
# WHAT IT DOES. One argument in `ingestion/embed.py`: `build_opener(_RefuseRedirect())` becomes
# `build_opener()`. The `_RefuseRedirect` class survives untouched, along with its fourteen lines of
# docstring explaining that the refusal is at `redirect_request` so the away host is never OPENED; the
# `_PeerRedirect` exception survives; the `except _PeerRedirect` arm in `embed()` survives, with the
# refusal message the operator would have been shown. `urllib` follows the `302`.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. `urllib.request.build_opener(*handlers)` starts from the DEFAULT
# handler chain and lets each argument REPLACE the default of its class — so the whole mechanism is carried
# by one argument at one call, and the class it names is not otherwise wired to anything. A refactor that
# moves the opener, a merge that resolves this line to the shorter side, or anyone who reads
# `build_opener()` as "make me an opener" restores `24SPILL-P10`'s property at the third client in full.
# This is `grh-c-nil`'s defect one language over: **the mechanism is present, declared, commented — and it
# does not run.**
#
# WHAT IT PROVES ABOUT THE GATE. That `G-RH-f` arm 3 observes WHERE THE BYTES WENT, not whether a refusal
# exists. Every source-reading check passes under this mutation: grep for `_RefuseRedirect` — present;
# grep for `redirect_request` — present; grep for `HTTPRedirectHandler` — present; `G-RH-g`'s census still
# sees the seam and still says it is outbound-capable and rostered, which is correct and says nothing.
# Only a gate that stands up a host which actually answers `302` and RECORDS WHAT ARRIVES AT THE PLACE IT
# NAMES can see it — `docs/03`'s effect-not-proxy rule, with a one-argument diff standing in for the whole
# argument.
#
# AND IT REDS ON THE SUCCESS AXIS TOO, WHICH IS WHY THE ARM HAS THREE DETECTORS. Python's redirect handler
# converts the POST to a GET and DROPS the body, so the away host receives 0 body bytes and a byte count
# alone would report CLEAN. What is not clean is that the away host is CONTACTED, that it ANSWERS with an
# embedding, and that the run REPORTS SUCCESS with the peer's vector staged as the corpus's retrieval index
# (pass 83's law: the same defect on its success axis).
#
# EFFECT: G-RH-f RED on `a well-formed 302 naming a host the configuration never named` with
# `FAILED (24SPILL-P14, the destination)` — away host contacted, HTTP 2xx, staged corpus written. The
# disclosure arms stay clean (the withholding is untouched) and arm 4 stays clean (the pin is untouched),
# so the RED isolates the destination. G-RH-c is unaffected: it drives the two GO clients.
set -eu

s="ingestion/embed.py"
[ -f "${s}" ] || { echo "mutant grh-f-opener: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS ------------------------------------------------------------------------------------
old='_OPENER = urllib.request.build_opener(_RefuseRedirect())'
if ! grep -qF "${old}" "${s}"; then
    echo "mutant grh-f-opener: this client's opener is no longer built by the line this mutant edits — it" >&2
    echo "  has ROTTED. DO NOT re-point its grep: the mutation is 'the refusal is WRITTEN and NOT WIRED'," >&2
    echo "  and it must be re-derived against whatever now refuses a peer-chosen destination. If the" >&2
    echo "  refusal has moved into a custom opener class, a transport, or a pinned connection, this mutant" >&2
    echo "  is the wrong SHAPE and needs re-authoring, not re-pointing." >&2
    exit 1
fi
# The class must be defined, or "still declared, not installed" is not the claim being made.
grep -qF 'class _RefuseRedirect(urllib.request.HTTPRedirectHandler):' "${s}" || {
    echo "mutant grh-f-opener: _RefuseRedirect is not defined — ROTTED" >&2; exit 1; }
# There must be exactly one opener, or removing the handler from this one proves nothing about the request.
if [ "$(grep -cF 'build_opener(' "${s}")" != "1" ]; then
    echo "mutant grh-f-opener: ${s} does not build exactly one opener — a RED could not be attributed" >&2
    exit 1
fi
grep -qF '_OPENER.open(req, timeout=120)' "${s}" || {
    echo "mutant grh-f-opener: the request is not made through _OPENER — ROTTED, the mutation would be a" >&2
    echo "  no-op that reports success" >&2
    exit 1; }

new='_OPENER = urllib.request.build_opener()  # MUTANT grh-f-opener: make me an opener'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-f-opener: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-f-opener' "${s}" || { echo "mutant grh-f-opener: marker absent" >&2; exit 1; }
grep -qF 'urllib.request.build_opener()' "${s}" || {
    echo "mutant grh-f-opener: the defaulted opener was not installed" >&2; exit 1; }
# THE HANDLER MUST BE OUT OF THE CHAIN, or this is a NO-OP THAT REPORTS SUCCESS (docs/04 #3).
if grep -qF 'build_opener(_RefuseRedirect())' "${s}"; then
    echo "mutant grh-f-opener: the refusing handler is STILL installed — the mutation removed nothing" >&2
    exit 1
fi
# AND THE CLASS MUST STILL BE THERE, WITH ITS OVERRIDE. The whole claim is that a presence check — the
# check a reviewer reads for, and the check a future 'is the redirect refused?' grep would run — cannot
# see this.
grep -qF 'def redirect_request(self, req, fp, code, msg, headers, newurl):' "${s}" || {
    echo "mutant grh-f-opener: the override was removed — that is a weaker mutation, because a grep for" >&2
    echo "  the mechanism would catch it" >&2
    exit 1; }
grep -qF 'except _PeerRedirect as e:' "${s}" || {
    echo "mutant grh-f-opener: the refusal's own reporting arm was removed — weaker for the same reason" >&2
    exit 1; }
# THE WITHHOLDING AND THE PIN MUST BOTH SURVIVE, so the RED isolates the DESTINATION.
grep -qF 'withheld(detail)' "${s}" || {
    echo "mutant grh-f-opener: the withholding is gone — the RED would not isolate arm 3" >&2; exit 1; }
grep -qF 'os.environ.get("SC_OLLAMA_ENDPOINT")' "${s}" || {
    echo "mutant grh-f-opener: the appliance's pin is gone from this client — the RED would not isolate" >&2
    exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-f-opener: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-f-opener: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

# --- THE MUTATED TREE MUST BE RUNNABLE ----------------------------------------------------------------
if ! pyout=$(python3 -m py_compile "${s}" 2>&1); then
    echo "mutant grh-f-opener: the mutated file does not compile — a compile-fail RED certifies nothing" >&2
    printf '%s\n' "${pyout}" >&2
    exit 1
fi
rm -rf ingestion/__pycache__
if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-f-opener: the tree does not build" >&2
    echo "${buildout}" >&2
    exit 1
fi

echo "mutant grh-f-opener applied: _RefuseRedirect is defined, documented, caught for — and not installed"
