#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/record-fault-mintable-subject (G-MST), owed at ACCEPTANCE (CONTRACT.md §4).
#
# THE FIX SHAPE NAMES THE MUTANT: *re-introduce the size-only check*. 24REC-P18's whole discharge is the
# schema-aware guard `storeFileMustAlreadyCarryTheRecordSchema`, wired into RepairRecordAnchor by ONE branch
# (the `if xerr := …; xerr != nil { return out, xerr }` at the call site) right after the existence guard.
# Remove that branch and the act falls back to storeFileMustAlreadyExist alone — the size-only check that
# 24REC-P17 shipped — so a NON-ZERO, valid, openable, tableless SQLite file slips every branch again and
# Open→migrate mints the whole store into it. The act then answers "attests … RESTART it" exit 0 over a store
# it created one line earlier. That is exactly the state G-MST measures, so the gate MUST go RED.
#
# Anchored on the CALL-SITE BRANCH (a real `if`), not on a comment — a bad revert / merge that drops this one
# call is a defect a builder could genuinely ship, and it is the precise inverse of the fix.
set -eu

F="services/knowledge/record_repair.go"

# Remove the schema-aware guard's call branch from RepairRecordAnchor (the if + its body + the trailing blank).
perl -0777 -pi -e 's/\n\tif xerr := storeFileMustAlreadyCarryTheRecordSchema\(storePath\); xerr != nil \{\n\t\treturn out, xerr\n\t\}\n//' "$F"

# Verify it applied, against CODE (comments are not evidence). The call form (with `; xerr != nil`) is unique
# to the call site; the prose comment above it and the function definition below do not match it.
if grep -q 'storeFileMustAlreadyCarryTheRecordSchema(storePath); xerr != nil' "$F"; then
	echo "MUTANT DID NOT APPLY: the schema-aware guard call is still wired into RepairRecordAnchor" >&2
	exit 1
fi
echo "MUTANT APPLIED: removed the storeFileMustAlreadyCarryTheRecordSchema call — size-only check re-introduced"
