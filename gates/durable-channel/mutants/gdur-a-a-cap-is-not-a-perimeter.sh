#!/usr/bin/env sh
# MUTANT (G-DUR-a) — 24SPILL-P6 ARM 1 AS IT SHIPPED: THE GUARD'S REPLY IS PUT BACK INTO THE OPERATOR'S
# MESSAGE, UNDER A LENGTH CAP.
#
# WHAT IT RESTORES. The out-of-vocabulary branch of `Classify` composes the host's reply into the message
# again, truncated to 120 bytes — which is `firstLineForOperator`, the helper this file carried until
# 2026-08-01 and which b52 deleted rather than left unused.
#
# ⚠️ THE MUTATION DELIBERATELY LEAVES THE WITHHOLDING IN PLACE. `hostFailure` still wraps the reply in an
# `opaque.Ref`, so the error still renders "[mission-derived value withheld (24SPILL-P1): N bytes, … ]" —
# and the truncated reply stands next to it in the same line. That is the whole point: this is the shape a
# reader who greps for the mechanism finds, sees, and approves. It is `gksp-a-24spill-p4-as-it-shipped`'s
# argument in a second package — a typed error is not a wall, and a contributor with the value in scope and
# a `%q` to hand can walk past it tomorrow.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. The pressure is a genuine diagnostic cost and the repair looks
# responsible: an operator whose guard model has been repointed by `SC_GUARD_MODEL` gets "the guard replied
# outside its declared vocabulary" and cannot tell whether the model is chatty, refusing, or returning an
# error page — so somebody adds the reply back, and caps it, because capping is what a careful engineer
# does. **A LENGTH CAP IS NOT A PERIMETER** (b52's own law): the prover's 89-byte mission string arrived on
# the durable channel intact and INSIDE the 120-byte cap, and this gate's canary — a document identity of 54
# bytes carried in an assembled answer — arrives inside it too.
#
# WHERE IT COMES TO REST, WHICH IS WHY IT IS THIS UNIT'S SUBJECT. `Guardrail` holds `slog.Default()`, which
# writes through the `log` package to fd 2; `cmd/superd` has pointed the supervised child's fd 1 and fd 2 at
# `runDir/target.log` — plaintext, mode 0644, on the volume that carries the sealed store and OUTSIDE it,
# surviving a completed and honest zeroize.
#
# G-DUR-a must go RED on the arm "guard replies outside its declared vocabulary, restating the content",
# naming a verbatim disclosure. The control still discloses, all three degrade arms still reach the degrade
# path and still write, and the non-200 arm stays clean — so the red is one arm of the matrix and not a
# collapse of the harness.
set -eu

perl -0777 -i -pe 's/\t\treturn GuardVerdict\{\}, hostFailure\(fmt\.Sprintf\("guard %s replied outside its declared vocabulary: the "\+\n/\t\tfirstLine := out.Message.Content \/\/ MUTANT gdur-a-cap: the reply, capped, is back in the message\n\t\tif len(firstLine) > 120 {\n\t\t\tfirstLine = firstLine[:120]\n\t\t}\n\t\treturn GuardVerdict{}, hostFailure(fmt.Sprintf("guard %s replied outside its declared vocabulary (%q): the "+\n/' services/guard/content_ollama.go

perl -0777 -i -pe 's/"classification this layer may act on\. It was NOT read as safe", g\.model\),/"classification this layer may act on. It was NOT read as safe", g.model, firstLine),/' services/guard/content_ollama.go

# --- Verify against CODE, never against the comment above it. ---------------------------------------
# ⚠️ ASKED OF EXECUTABLE LINES. This file's own doc comments quote the deleted helper, name the 120-byte
# cap, and explain the defect at length, so a grep for "120" or for the cap's description is satisfied by
# the fix's explanation of what it replaced (`docs/04` #5).
if ! perl -0777 -ne 'exit(/^\t+firstLine = firstLine\[:120\]/m ? 0 : 1)' services/guard/content_ollama.go; then
    echo "gdur-a-a-cap-is-not-a-perimeter: mutation did not apply — no executable truncation of the reply" >&2
    exit 1
fi
if ! perl -0777 -ne 'exit(/^\t+return GuardVerdict\{\}, hostFailure\(fmt\.Sprintf\("guard %s replied outside its declared vocabulary \(%q\)/m ? 0 : 1)' services/guard/content_ollama.go; then
    echo "gdur-a-a-cap-is-not-a-perimeter: PARTIAL — the truncation landed but the reply is not composed into" >&2
    echo "                                 the message, so nothing reaches the channel and the gate would be" >&2
    echo "                                 green for a reason that has nothing to do with this mutant" >&2
    exit 1
fi
if ! grep -qF 'g.model, firstLine),' services/guard/content_ollama.go; then
    echo "gdur-a-a-cap-is-not-a-perimeter: PARTIAL — the %q verb has no argument, which reds the gate on a" >&2
    echo "                                 compile error rather than on a disclosure" >&2
    exit 1
fi
# THE WITHHOLDING MUST SURVIVE, or this mutant proves the easy proposition (remove the fix, the leak comes
# back) instead of the one it claims (the fix is intact and the value walks past it).
if ! grep -qF 'func hostFailure(op string, reply []byte) error' services/guard/content_ollama.go; then
    echo "gdur-a-a-cap-is-not-a-perimeter: precondition broken — the withholding constructor is gone" >&2
    exit 1
fi
if ! grep -qF 'reply opaque.Ref' services/guard/content_ollama.go; then
    echo "gdur-a-a-cap-is-not-a-perimeter: precondition broken — the host-reply failure type no longer wraps" >&2
    echo "                                 the reply in core/opaque" >&2
    exit 1
fi
exit 0
