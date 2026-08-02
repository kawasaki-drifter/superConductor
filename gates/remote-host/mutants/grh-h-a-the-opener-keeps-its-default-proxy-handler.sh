#!/usr/bin/env sh
# MUTANT (G-RH-h, THE PROPERTY — 24SPILL-P15) — THE OPENER IS BUILT FROM THE DEFAULT HANDLER SET, AND THE
# DEFAULT SET CONTAINS A PROXY HANDLER.
#
# THIS IS THE MUTANT `H-r54-2` RESERVED, AND IT IS NOT AN INVENTION: IT IS THE SHIPPED TREE AT `0568c808`.
# `G-RH-h` was authored RED against a live finding, and `docs/03` forbids writing a mutant against a red
# gate — a gate that is already red reds for every mutation and certifies nothing. b57 turned it green with
# one argument. This mutant removes exactly that argument, so the tree it produces is byte-identical, at
# this line, to the tree the prover measured sending the mission corpus off the box.
#
# WHAT IT DOES. `ingestion/embed.py`'s opener is built from `urllib.request.build_opener(ProxyHandler({}),
# _RefuseRedirect())`. The empty proxy handler is dropped; the refusing redirect handler is LEFT IN PLACE.
# Nothing else in the tree changes — not the pin, not the withholding, not the spawn site's environment,
# not either Go client.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT — AND IT IS THE DEFECT, NOT A MODEL OF ONE. `build_opener(*handlers)`
# starts from the DEFAULT handler chain and lets each argument REPLACE the default of its class. The
# default chain contains `ProxyHandler`, and `ProxyHandler()` with no argument calls `getproxies()`. So the
# whole of `24SPILL-P15`'s fix is carried by ONE ARGUMENT AT ONE CALL whose removal is invisible to every
# reading of this file: the pin is still read from `SC_OLLAMA_ENDPOINT`, the URL is still composed by this
# module, the request is still made through `_OPENER`, and the destination moves. The product's own comment
# says it out loud — *"THIS LINE IS LOAD-BEARING AND IT LOOKS LIKE A NO-OP: deleting the `ProxyHandler({})`
# argument reinstates the default one silently."* A merge that resolves this line to the shorter side does
# it, and so does anyone who reads the empty mapping as a placeholder.
#
# WHAT IT PROVES ABOUT THE GATE. That `G-RH-h` observes WHO RECEIVED THE BYTES. Every other assertion in
# `gates/remote-host` identifies a host by the endpoint the appliance CONFIGURED, and under this mutation
# every one of them stays green while the mission corpus leaves the box in the POST body:
#
#   - `G-RH-a`'s census still sees the client and still says it is outbound-capable and rostered — TRUE,
#     and it says nothing, because ⭐ A COMPLETE CENSUS OF ORIGINS SAYS NOTHING ABOUT DESTINATIONS.
#   - `G-RH-g`'s seam census still sees the seam a shipped command spawns. Same sentence.
#   - `G-RH-f` stays GREEN: it strips the proxy names from the child's environment (`H-b56-1`), so the
#     channel this mutation opens is one it holds shut. **That is this mutant's most important line.** The
#     gate written for `24SPILL-P14` is not merely blind to `24SPILL-P15` — it is blind BY THE MECHANISM
#     THAT MAKES IT SOUND, and a reader who saw four green `G-RH-f` arms would have every reason to think
#     the destination was settled.
#   - Every source-reading check passes: `_OPENER` exists, is built by `build_opener`, is used for the
#     request; `_RefuseRedirect` is defined, installed and caught for.
#
# AND IT IS THE SUCCESS AXIS, NOT AN ERROR ARM (pass 83's law). The forward proxy ANSWERS with a usable
# embedding, so the run reports `200 {"ingested":true}`, a corpus is staged, and the peer's vector becomes
# the retrieval index. Nothing on the appliance's side observes a missing request: the pinned host receives
# NOTHING, because this is a MOVE and not a tee.
#
# EFFECT: G-RH-h RED on all three arms — `FAILED (24SPILL-P15)`, the pinned host at 0 hits and the host
# named only by an ambient variable holding the mission text. G-RH-f stays GREEN (that is the point, above).
# G-RH-c and G-RH-e are unaffected: they drive the two GO clients, which this mutation does not touch.
set -eu

s="ingestion/embed.py"
[ -f "${s}" ] || { echo "mutant grh-h-proxy: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS ------------------------------------------------------------------------------------
#
# ANCHORED, NOT SUBSTRING (b57's `H-b57-2`, measured on this very file). `grep -qF` matches anywhere in the
# file, and this file's house style quotes the code it replaced in prose — so an unanchored anchor can bind
# to a COMMENT, and `perl -0777 s///` replaces the FIRST occurrence, which would be that comment: a
# mutation that edits prose, leaves the code intact, passes its own marker check and reports success
# (`docs/04` #3). Every match here is whole-line or read off a column-0 assignment.
old='_OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}), _RefuseRedirect())'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-h-proxy: this client's opener is no longer built by the line this mutant edits — it" >&2
    echo "  has ROTTED. DO NOT re-point its grep: the mutation is 'the client consults a proxy" >&2
    echo "  configuration it did not choose', and it must be re-derived against whatever now decides this" >&2
    echo "  client's SOCKET. If the destination is now pinned by a resolved address, a custom opener class" >&2
    echo "  or a transport, this mutant is the wrong SHAPE and needs re-authoring, not re-pointing — and" >&2
    echo "  what it must re-derive is 'the appliance's own resolution stops choosing the socket', never" >&2
    echo "  'this particular argument is absent'." >&2
    exit 1
fi
if [ "$(grep -c '^_OPENER = ' "${s}" || true)" != "1" ]; then
    echo "mutant grh-h-proxy: ${s} does not build exactly one opener at column 0 — a RED could not be" >&2
    echo "  attributed to this one" >&2
    exit 1
fi
grep -qF '_OPENER.open(req, timeout=120)' "${s}" || {
    echo "mutant grh-h-proxy: the request is not made through _OPENER — ROTTED, the mutation would be a" >&2
    echo "  no-op that reports success" >&2
    exit 1; }
# The refusing handler must be there to be KEPT. If it were already gone, G-RH-f would be red under this
# mutant and the RED would isolate nothing.
grep -qxF 'class _RefuseRedirect(urllib.request.HTTPRedirectHandler):' "${s}" || {
    echo "mutant grh-h-proxy: _RefuseRedirect is not defined — ROTTED" >&2; exit 1; }

new='_OPENER = urllib.request.build_opener(_RefuseRedirect())  # MUTANT grh-h-proxy: the default handler set'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-h-proxy: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qxF "${new}" "${s}" || { echo "mutant grh-h-proxy: the mutated opener line is not present" >&2; exit 1; }
_opener_line="$(grep '^_OPENER = ' "${s}")"
# THE EMPTY PROXY HANDLER MUST BE OUT OF THE CHAIN, or this is a NO-OP THAT REPORTS SUCCESS (docs/04 #3).
_noproxy='ProxyHandler'
case "${_opener_line}" in
    *"${_noproxy}"*)
        echo "mutant grh-h-proxy: a ProxyHandler is STILL installed in the opener — the mutation removed" >&2
        echo "  nothing. The opener line reads:" >&2
        printf '%s\n' "${_opener_line}" >&2
        exit 1 ;;
esac
# AND THE REDIRECT REFUSAL MUST SURVIVE, or G-RH-f reds too and the RED stops distinguishing the
# destination a PEER chose from the destination an AMBIENT VARIABLE chose. Those are two findings, two
# gates and two fixes, and this unit's whole value is that it tells them apart.
_refusal='_RefuseRedirect()'
case "${_opener_line}" in
    *"${_refusal}"*) : ;;
    *)  echo "mutant grh-h-proxy: the redirect refusal is gone from the opener — the RED would not isolate" >&2
        echo "  24SPILL-P15 from 24SPILL-P14. The opener line reads:" >&2
        printf '%s\n' "${_opener_line}" >&2
        exit 1 ;;
esac
# THE WITHHOLDING AND THE PIN MUST BOTH SURVIVE, so the RED is about the SOCKET and not about the URL or
# the error text. The pin in particular: the entire finding is that the pin is OBEYED, as a string, while
# the bytes go elsewhere — a mutation that deleted it would be a different and much easier defect.
grep -qF 'withheld(detail)' "${s}" || {
    echo "mutant grh-h-proxy: the withholding is gone — the RED would not isolate the destination" >&2
    exit 1; }
grep -qF 'os.environ.get("SC_OLLAMA_ENDPOINT")' "${s}" || {
    echo "mutant grh-h-proxy: the appliance's pin is gone from this client. The finding is that the pin is" >&2
    echo "  OBEYED AS A STRING while the socket moves; without the pin the gate would be measuring a client" >&2
    echo "  that was never told where to go" >&2
    exit 1; }

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-h-proxy: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-h-proxy: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

# --- THE MUTATED TREE MUST BE RUNNABLE ----------------------------------------------------------------
if ! pyout=$(python3 -m py_compile "${s}" 2>&1); then
    echo "mutant grh-h-proxy: the mutated file does not compile — a compile-fail RED certifies nothing" >&2
    printf '%s\n' "${pyout}" >&2
    exit 1
fi
rm -rf ingestion/__pycache__
if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-h-proxy: the tree does not build" >&2
    echo "${buildout}" >&2
    exit 1
fi

echo "mutant grh-h-proxy applied: the opener is built from the default handler set, which contains a proxy"
