#!/usr/bin/env sh
# MUTANT (G-OPQ-a) — THE OTHER FAMILY: THE DIRECT ROUTE DISCLOSES WHILE REFLECTION STAYS CLEAN.
#
# WHY A SECOND MUTANT FOR ONE GATE. G-OPQ-a's matrix has two families that fail for different reasons, and
# a mutant that reds one says nothing about the other. `gopq-a-24spill-p5-as-it-shipped` reds the
# UNEXPORTED-field family (reflection reaches a stored string) and leaves every direct rendering clean.
# This one is its mirror: the value is still in a closure, reflection still finds a code pointer, and the
# ROUTE THAT ASKS THE TYPE POLITELY — the one that reaches Format at all — is the one that discloses.
# Without it, nothing demonstrates that the gate observes the family the type's own renderer serves.
#
# ⚠️ AND IT IS NOT A DUPLICATE OF `gates/operator-log/mutants/goplog-c-opaque-renders-the-value.sh`, which
# performs the same edit. That one asserts the EFFECT — a document's identity in a file on disk, through
# the real superd supervising the real scd — and it reaches this type by exactly one route, from one call
# site, on one HTTP path. This one asserts it over the TYPE, where it is reached by every caller that will
# ever exist. When b51 demoted goplog-c (Format stopped being the guarantee) the exam was left with the
# channel gate as the only observer of a broken renderer; that is the wrong place for it to live alone.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. The pressure is the ordinary one and it is written into the package's
# own comments as the thing the next reader will want: "the handle is useless when I am reading the log by
# hand, put the value back for diagnosability". The edit is four tokens in a package whose name says it is
# safe, and every reassuring surface survives it — the phrase "mission-derived value withheld
# (24SPILL-P1)" is still in the output, the byte count is still there, the handle is still there, and
# `Reveal()` still has exactly its two legitimate callers, so a grep for disclosures still returns them and
# nothing else. The document's identity is on the end of the line.
#
# G-OPQ-a must go RED, on the property. G-OPQ-b is untouched and stays green.
set -eu

perl -pi -e 's#^(\t_, _ = fmt\.Fprintf\(f, "\[mission-derived value withheld \(24SPILL-P1\): %d bytes, %d line\(s\), handle=%s)\]",$#${1}: %s]",#' core/opaque/opaque.go
perl -pi -e 's#^(\t\tlen\(v\), lines\(v\), r\.handle)\)$#${1}, v)#' core/opaque/opaque.go

# --- Verify against CODE. `perl -pi` does not fail on a non-matching substitution, so a PARTIAL
# --- application would leave a 4-verb format string with 3 arguments — which is a compile error, and a
# --- gate red for a reason that has nothing to do with disclosure. Both halves are checked.
if ! grep -qF 'handle=%s: %s]",' core/opaque/opaque.go; then
    echo "gopq-a-the-rendering-appends-the-value: mutation did not apply — the format string has no slot for the value" >&2
    exit 1
fi
if ! grep -qF 'len(v), lines(v), r.handle, v)' core/opaque/opaque.go; then
    echo "gopq-a-the-rendering-appends-the-value: mutation did not apply — the plaintext is not an argument to the render" >&2
    exit 1
fi
# The closure must be INTACT: the whole claim of this mutant is that the 24SPILL-P5 fix is still in place
# and the value escapes through the renderer anyway. If the closure had gone, this would be measuring the
# other mutant's defect and reporting this one's name.
if ! grep -qF 'reveal func() string' core/opaque/opaque.go; then
    echo "gopq-a-the-rendering-appends-the-value: precondition broken — the value is no longer held in a closure," >&2
    echo "                                       so a RED gate would not be evidence for THIS mutant's claim" >&2
    exit 1
fi
exit 0
