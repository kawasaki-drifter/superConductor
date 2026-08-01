#!/usr/bin/env sh
# MUTANT (G-OPLOG-c) — THE CALL SITES ARE UNTOUCHED AND THE TYPE DISCLOSES ANYWAY.
#
# ⚠️ RE-AUTHORED 2026-08-01 (reviewer round r49), AND DEMOTED IN THE SAME BREATH. Builder round b51 fixed
# `24SPILL-P5` by moving the value out of a reflectable field into a CLOSURE, which rotted this mutant's
# second substitution (`len(r.value), r.lines(), r.handle)` -> `len(v), lines(v), r.handle)`). The builder
# measured the rot, reported it, and did not repair it, because this file is the reviewer's (docs/03 §3) —
# that is the seventh time that channel has been right and it is recorded in REVIEW-r49.
#
# THE PART THAT IS NOT A NEW ANCHOR. Before b51, `Ref.Format` WAS the wall, so a mutant that made Format
# print the value was deleting the GUARANTEE. After b51 it is not: the guarantee is that there is nothing
# in the struct for reflection to find, and Format is only the legible rendering on the DIRECT routes. So
# this mutant still reds G-OPLOG-c and still reproduces a real, shippable defect — but it no longer covers
# the class it used to headline. The new way to break `core/opaque` is to put the value back into a struct
# FIELD, and that mutation leaves G-OPLOG-c GREEN (both production call sites render a Ref directly, Format
# is consulted on that route, and the withheld form still prints). That class is covered by
# `gates/opaque/mutants/gopq-a-24spill-p5-as-it-shipped.sh`, written in the same round; b51 §4 asked for it
# by name and it is the argument for `gates/opaque` existing as a unit at all.
#
# The sibling mutant (goplog-c-24spill-p1-as-it-shipped) reverts the CALL SITE. This one leaves both call
# sites exactly as the builder wrote them — `opaque.Wrap(...)` in cmd/scd/provision_ingest.go and
# cmd/scd/verbs.go, still there, still formatted with %v — and breaks the TYPE they delegate to.
#
# `Ref.Format` gains the value it exists to withhold, appended to the withheld form it also still prints.
# Every reassuring surface survives the mutation intact: the phrase "mission-derived value withheld
# (24SPILL-P1)" is still in the output, the byte count is still there, the handle is still there, the
# word `opaque` is still at both call sites, and `Reveal()` still has exactly the two legitimate callers
# it had before. A reviewer grepping for the mechanism finds it. A reader of the log line finds the
# withheld form. The document's identity is on the end of it.
#
# WHY THIS IS A REAL, SHIPPABLE DEFECT. `core/opaque` carries a HIGH row's entire mechanism in one method
# and has no gate of its own (REPORT-24SPILL-P1-P3-builder.md, H-b50-6). The pressure that produces this
# edit is the ordinary one — "the handle is useless when I'm reading the log by hand, put the value back
# for diagnosability" — and the edit is four tokens in a package whose name says it is safe. It is also
# the shape 24SPILL-P5 measured one level down: the wall is one method wide, and the failure is SILENT,
# because the value renders, the log looks populated, and only a canary tells you which one it is.
#
# THIS MUTANT IS WHY THE FIX'S DISCRIMINATION HAS TO BE OBSERVED BY SOMETHING OTHER THAN ITS OWN PACKAGE
# TESTS. core/opaque's tests are the builder's and do not count (docs/03); this is the effect, measured
# through the real superd supervising the real scd over its own HTTP API, and it is the only assertion in
# the exam that fails when the type stops withholding.
#
# G-OPLOG-c must go RED — and it fails on the PROPERTY, not on the anti-vacuity clause: the channel still
# carries bytes, the route still refuses, delivery is untouched, so G-OPLOG-a/b stay green.
set -eu

perl -pi -e 's#^(\t_, _ = fmt\.Fprintf\(f, "\[mission-derived value withheld \(24SPILL-P1\): %d bytes, %d line\(s\), handle=%s)\]",$#${1}: %s]",#' core/opaque/opaque.go
perl -pi -e 's#^(\t\tlen\(v\), lines\(v\), r\.handle)\)$#${1}, v)#' core/opaque/opaque.go

# Verify against CODE, not against the comment above it: the value must now be an argument to the render.
if ! grep -qF 'len(v), lines(v), r.handle, v)' core/opaque/opaque.go; then
    echo "goplog-c-opaque-renders-the-value: mutation did not apply — the plaintext is not an argument to Format's render" >&2
    exit 1
fi
if ! grep -qF 'handle=%s: %s]",' core/opaque/opaque.go; then
    echo "goplog-c-opaque-renders-the-value: mutation did not apply — the format string still has no slot for it" >&2
    exit 1
fi
# And the call sites must be UNTOUCHED — the whole claim of this mutant is that they are.
if ! grep -qF 'pipeline := opaque.Wrap(string(out))' cmd/scd/provision_ingest.go; then
    echo "goplog-c-opaque-renders-the-value: precondition broken — the ingest call site is not as shipped" >&2
    exit 1
fi
exit 0
