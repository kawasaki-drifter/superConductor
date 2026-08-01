#!/usr/bin/env sh
# MUTANT (G-OPQ-a) — 24SPILL-P5 AS IT SHIPPED: THE VALUE GOES BACK INTO A REFLECTABLE FIELD.
#
# THIS IS THE MUTANT THE UNIT EXISTS FOR. `core/opaque` shipped in b50 holding the mission-derived string
# in `value string` and relying on `fmt.Formatter` to intercept every verb. Prover pass 81 measured that as
# a wall exactly one method wide: `fmt.printValue` consults Formatter only when `value.CanInterface()`,
# which is FALSE for a field reached through an UNEXPORTED name, so `struct{ r Ref }` under `%+v` fell
# through to reflection and `reflect.Value.String()` read the unexported string perfectly well. 128 of 246
# informative cells disclosed, and `Reveal` — the one call whose name is the audit — was called by none of
# them. b51 answered it by putting the value in a CLOSURE, which reflection cannot reach at all.
#
# This mutation is that revert, to the line: the closure becomes a field again, `Wrap` stores the string,
# and `plain()` reads it. Everything else is untouched — `Format` still prints the withheld form, `String`
# still delegates to it, `Handle` still returns the keyed handle, `Reveal` still has exactly its audited
# callers, and the package doc still says the value cannot be printed. A reviewer grepping for the
# mechanism finds it. The type is still called `Ref` and the constructor is still called `Wrap`.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT AND NOT THEATRE. It is not hypothetical: it is what this package
# actually shipped as a HIGH row's entire mechanism, written by a builder who had just read the contract.
# The pressure that reproduces it is the ordinary one — a closure holding a string reads as a curiosity, a
# field reads as obvious, and "why is this a func?" is the first question any reader asks. The failure is
# SILENT: every direct rendering still shows the withheld form, so the log looks right, and only a canary
# in a container someone else wrote tells you which document it was.
#
# ⚠️ AND THIS IS THE ISOLATION THAT ARGUES FOR THE UNIT (b51 §4.2, which asked for this mutant by name).
# Under this mutation `gates/operator-log` `G-OPLOG-c` stays GREEN — both production call sites render a
# Ref DIRECTLY, so `Format` is consulted on that route and the withheld form still prints. The effect gate
# at the channel cannot see this class at all; only the gate over the TYPE can. Measured, not asserted:
# REVIEW-r49 records the run.
#
# G-OPQ-a must go RED — and on the PROPERTY, not on an anti-vacuity clause: the control still bites in
# exactly the cells it bit in before (the matrix's denominator is a property of the gate's own carrier
# type, which this does not touch), and G-OPQ-b stays green because the handle is unchanged.
set -eu

# 1. The value returns to a field. A func field is what makes reflection see a code pointer; a string
#    field is what makes it see the string.
perl -0777 -i -pe 's/type Ref struct \{\n\treveal func\(\) string\n\thandle string\n\}/type Ref struct {\n\tvalue  string \/\/ MUTANT gopq-a: 24SPILL-P5 as it shipped — reflectable again\n\thandle string\n}/' core/opaque/opaque.go

# 2. Wrap stores it.
perl -0777 -i -pe 's/\t\treveal: func\(\) string \{ return v \},/\t\tvalue:  v, \/\/ MUTANT gopq-a/' core/opaque/opaque.go

# 3. The package's own route to the value reads the field. The nil check went with the closure.
perl -0777 -i -pe 's/func \(r Ref\) plain\(\) string \{\n\tif r\.reveal == nil \{\n\t\treturn ""\n\t\}\n\treturn r\.reveal\(\)\n\}/func (r Ref) plain() string { return r.value } \/\/ MUTANT gopq-a/' core/opaque/opaque.go

# --- Verify against CODE, never against the comments above it. --------------------------------------
if ! grep -qF 'value  string // MUTANT gopq-a' core/opaque/opaque.go; then
    echo "gopq-a-24spill-p5-as-it-shipped: mutation did not apply — Ref still has no reflectable value field" >&2
    exit 1
fi
if ! grep -qF 'value:  v, // MUTANT gopq-a' core/opaque/opaque.go; then
    echo "gopq-a-24spill-p5-as-it-shipped: mutation did not apply — Wrap does not store the value in the field" >&2
    exit 1
fi
if ! grep -qF 'func (r Ref) plain() string { return r.value }' core/opaque/opaque.go; then
    echo "gopq-a-24spill-p5-as-it-shipped: mutation did not apply — plain() does not read the field" >&2
    exit 1
fi
# The closure must be GONE. A tree where both exist would still be clean under reflection, and the mutant
# would be certifying a gate that never saw the defect.
if grep -qF 'reveal func() string' core/opaque/opaque.go; then
    echo "gopq-a-24spill-p5-as-it-shipped: PARTIAL — the closure field is still declared, so the value may" >&2
    echo "                                 still be unreachable by reflection and this mutant proves nothing" >&2
    exit 1
fi
# And the withholding RENDERING must survive, because the whole claim of this mutant is that every
# reassuring surface is intact and the value leaks anyway.
if ! grep -qF 'mission-derived value withheld (24SPILL-P1)' core/opaque/opaque.go; then
    echo "gopq-a-24spill-p5-as-it-shipped: precondition broken — the withheld rendering is gone, so a RED" >&2
    echo "                                 gate would not be evidence for this mutant's claim" >&2
    exit 1
fi
exit 0
