#!/usr/bin/env sh
# MUTANT (G-OPLOG-c) — THE CALL SITES ARE UNTOUCHED AND THE TYPE DISCLOSES ANYWAY.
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
perl -pi -e 's#^(\t\tlen\(r\.value\), r\.lines\(\), r\.handle)\)$#${1}, r.value)#' core/opaque/opaque.go

# Verify against CODE, not against the comment above it: the value must now be an argument to the render.
if ! grep -qF 'len(r.value), r.lines(), r.handle, r.value)' core/opaque/opaque.go; then
    echo "goplog-c-opaque-renders-the-value: mutation did not apply — r.value is not an argument to Format's render" >&2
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
