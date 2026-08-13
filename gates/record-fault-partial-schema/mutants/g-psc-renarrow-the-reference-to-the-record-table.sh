#!/usr/bin/env sh
# CERTIFYING MUTANT for gates/record-fault-partial-schema (G-PSC), owed at ACCEPTANCE (CONTRACT.md §4).
#
# THE FIX SHAPE NAMES THE MUTANT: *re-narrow the check back to "a table named `record` exists"*. 24REC-P19's
# whole discharge is that the schema guard asks the CLASS — did Open/migrate have to create ANY object? — via
# `completeStoreObjectNames`, which RUNS the product's own migrate to get the exact complete object set, then
# refuses if the subject is missing even one (`missingFrom(want, have)`). The P18 gap this closes is that a
# file carrying the `record` table and NONE of the rest passes a check that asks only about `record`.
#
# This mutant re-narrows the reference set to the single table `record` — the P18 proxy, one table on. With
# `want = {record}`, a record-present-rest-absent subject has `missing == []`, the guard returns nil, and
# Open→migrate mints the whole rest of the store, after which the act answers "attests … RESTART it" exit 0
# over a store it created. That is exactly 24REC-P19, so G-PSC MUST go RED.
#
# It is SURGICAL, and that is the point (CONTRACT.md §4, §7): it narrows only the CLASS the guard asks against,
# so 24REC-P18's fully-tableless subject is STILL refused (`have = {}`, `missing = [record]`) and G-MST stays
# green. The mutant isolates precisely the P19 gap and nothing adjacent.
#
# Anchored on `completeStoreObjectNames`'s reference-set return (the helper the fix introduced), NOT on the
# call-site branch (that is G-MST's anchor) and NOT on a comment. It is NOT anchored on a hand-list of table
# names in the product — the finding's own law is that an enumerated list is the same proxy one table on; the
# mutation REPLACES the class computation with such a list, which is exactly the defect being reproduced.
set -eu

F="services/knowledge/record_repair.go"

# Replace the reference-set computation (run migrate, read its objects back) with the single table `record`.
# The `return schemaObjectNames(db)` line followed by the function's closing brace is unique to
# completeStoreObjectNames (the guard's own use of schemaObjectNames is an assignment, `have, qerr := …`).
perl -0777 -pi -e 's/\treturn schemaObjectNames\(db\)\n\}/\treturn map[string]struct\{\}\{"record": \{\}\}, nil\n\}/' "$F"

# Verify it applied, against CODE (comments are not evidence). After the mutation the reference set is the
# one-element literal and the migrate read-back tail is gone.
if ! grep -q 'return map\[string\]struct{}{"record": {}}, nil' "$F"; then
	echo "MUTANT DID NOT APPLY: completeStoreObjectNames still returns the full migrate object set" >&2
	exit 1
fi
if grep -q 'return schemaObjectNames(db)' "$F"; then
	echo "MUTANT DID NOT APPLY: completeStoreObjectNames still reads its objects back from migrate" >&2
	exit 1
fi
echo "MUTANT APPLIED: re-narrowed completeStoreObjectNames to the single table \`record\` — P18 proxy restored"
