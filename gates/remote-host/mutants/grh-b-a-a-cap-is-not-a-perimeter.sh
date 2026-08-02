#!/usr/bin/env sh
# MUTANT (G-RH-b) — THE OPERATOR GETS A HINT: THE FIRST LINE OF THE HOST'S REPLY, CAPPED AT 120 BYTES.
#
# WHAT IT DOES. The non-200 arm of `services/inference/ollama.go` keeps `hostFailure` — the withholding is
# fully intact, the count and the handle still render — and wraps it with the host's first line, truncated,
# appended for the operator's benefit.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT, AND WHY IT IS THE *SYMPATHETIC* ONE. b54's own report records the
# pressure that produces it: the operator now reads `[mission-derived value withheld (24SPILL-P1): 507
# bytes, handle=…]` and *"what did the engine actually say?"* is a live field question. The obvious,
# well-intentioned repair is a bounded hint — one line, 120 bytes, "surely that is too little to matter."
# **b52 MEASURED THAT IT IS NOT: A LENGTH CAP IS NOT A PERIMETER.** The prover's 89-byte mission string
# arrived intact inside a 120-byte cap, and the reasoning client's payload is the strictly larger one —
# prompt + retrieved corpus chunks + the operator's question.
#
# WHAT IT PROVES ABOUT THE GATE, WHICH IS THE POINT. `G-RH-b`'s canary is SHORT AND FRONT-LOADED for
# exactly this mutation. A gate whose canary sat at byte 400 of the echo would stay green here and would
# have certified a fix that leaks every mission string shorter than the cap. This mutant is the measurement
# of whether the gate's own canary placement is load-bearing or decorative.
#
# AND IT LEAVES THE FIX STANDING, which is what makes it different from a revert. `hostFailure` is still
# called, `engineHostError` still renders the withheld form, `%w` keeps it in the chain — a reviewer
# reading the diff sees the perimeter intact and the value walking past it. That is
# `gdur-a-a-cap-is-not-a-perimeter`'s shape, pointed at the second client.
#
# EFFECT: G-RH-b RED on `the reasoning model's client` / `the host answers non-200 and restates the
# request`, carrying `ZULU-RH-71`; the guard's client and the other two arms stay clean, so the matrix
# names one cell.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "mutant grh-b-cap: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS: the pre-state must be the FIXED one, or a RED here is not a regression -------------
old='		return agent.Step{}, hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-b-cap: the non-200 arm no longer returns hostFailure(...) verbatim — this mutant has" >&2
    echo "  ROTTED against the source it targets. DO NOT re-point its grep: re-derive it against whatever" >&2
    echo "  the non-200 arm now is, because the mutation is 'a bounded hint beside an intact perimeter'" >&2
    echo "  and that is a claim about the arm's CURRENT shape, not about this line." >&2
    exit 1
fi
if ! grep -qF 'reply opaque.Ref' "${s}"; then
    echo "mutant grh-b-cap: engineHostError no longer carries an opaque.Ref, so 'the perimeter is intact" >&2
    echo "  and the value walks past it' is not what this mutation would demonstrate. ROTTED." >&2
    exit 1
fi

# --- THE MUTATION -------------------------------------------------------------------------------------
new='		// MUTANT grh-b-cap: the operator asked what the engine actually said. One line, 120 bytes.
		hint := strings.TrimSpace(string(raw))
		if i := strings.IndexByte(hint, 0x0a); i >= 0 {
			hint = hint[:i]
		}
		if len(hint) > 120 {
			hint = hint[:120]
		}
		return agent.Step{}, fmt.Errorf("%w (first line from the host: %s)",
			hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw), hint)'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    my $n = $ENV{NEW};
    s/$o/$n/ or die "mutant grh-b-cap: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-b-cap' "${s}" || { echo "mutant grh-b-cap: marker absent" >&2; exit 1; }
grep -qF 'first line from the host: %s' "${s}" || {
    echo "mutant grh-b-cap: the hint was not installed" >&2; exit 1; }
if [ "$(grep -cF 'hint = hint[:120]' "${s}")" != "1" ]; then
    echo "mutant grh-b-cap: the cap was not installed exactly once" >&2; exit 1
fi
# THE WITHHOLDING MUST STILL BE THERE. If the mutation had removed hostFailure it would be a REVERT, and a
# revert reds this gate for a reason this mutant is not about.
grep -qF 'hostFailure(fmt.Sprintf("the engine host returned HTTP %d", resp.StatusCode), raw)' "${s}" || {
    echo "mutant grh-b-cap: hostFailure is gone from the arm — this became a revert, not a cap" >&2; exit 1; }

# --- OVER-APPLICATION, IN THE DIRECTIONS THAT MATTER --------------------------------------------------
#  - THE CONTROL MUST BE UNTOUCHED. `services/guard` is the other rostered client, and the matrix means
#    "the difference is the fix, not the fixture" only while that client is exactly as HEAD left it.
if ! git diff --quiet HEAD -- services/guard/; then
    echo "mutant grh-b-cap: over-applied — the CONTROL client was modified:" >&2
    git diff --name-only HEAD -- services/guard/ >&2
    exit 1
fi
#  - AND NOTHING ELSE IN THE PRODUCT MOVED.
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-b-cap: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ >&2
    exit 1
fi
#  - EXACTLY ONE LINE LEFT. This mutation replaces one return; a larger removal would be mutating the arm's
#    structure and the RED would stop being attributable to the hint.
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-b-cap: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-b-cap: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-b-cap: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-b-cap applied: the non-200 arm withholds the body AND prints its first 120 bytes"
