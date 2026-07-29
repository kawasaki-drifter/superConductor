#!/usr/bin/env sh
# MUTANT — G-RET-a: the retracted claim walks back in, WRAPPED across two comment lines.
#
# OPEN-FINDINGS 24RET-P1, measured by the reviewer on a clean HEAD clone before the fix: the sweep split
# each file on "\n" and tested strings.Contains(line, claim), so the claim was matched as a substring of a
# LINE, not of the FILE. Restoring the sentence byte-for-byte but broken over two comment lines passed
# GREEN. The only difference between the caught restoration and the uncaught one was a newline inside a Go
# comment — and this codebase's ~110-column comments wrap everywhere, so wrapping is the NORMAL
# presentation of a 40-character sentence, not an exotic one.
#
# Real, not theatre: the sibling mutant re-inserts the same claim on one line, and the two differ only by
# where the author's editor happened to break the line. A defect nobody could ship on purpose is theatre;
# this one ships by reflowing a paragraph.
#
# The pair matters. Keep BOTH: the one-line mutant proves the scan still matches at all, this one proves
# it survived normalisation. Deleting either leaves the other half of the property unobserved.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/core/bundlepath/bundlepath.go"

# No leading tab in the anchor: perl's \Q...\E takes \t literally, so an anchor carrying one never matches
# and the mutant would "fail to apply" rather than mutate (recorded in this project's memory as a repeat
# trap). Match from the first non-whitespace character instead.
anchor='// The real, non-sandboxed rendezvous dir that superd and the scd it spawns share. That pair is the whole'
wrapped='// Byte-identical to
	// Anchors.swift'"'"'s runDir. That pair is the whole'

if ! grep -qF "${anchor}" "${f}"; then
  echo "mutant g-ret-a-wrapped: anchor not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${wrapped}#" "${f}"

# Verify it APPLIED — against the file's bytes, and specifically against the property that makes this
# mutant different from its sibling: the claim must be present WRAPPED and must NOT be present on one
# line. If it landed on one line the sibling mutant is what got re-run and this one proved nothing
# (docs/04 #3 — a mutant that mutates nothing and reports success).
if ! grep -qF "// Byte-identical to" "${f}"; then
  echo "mutant g-ret-a-wrapped: first half of the claim is NOT in ${f} after the edit" >&2
  exit 1
fi
if ! grep -qF "// Anchors.swift's runDir." "${f}"; then
  echo "mutant g-ret-a-wrapped: second half of the claim is NOT in ${f} after the edit" >&2
  exit 1
fi
if grep -qF "Byte-identical to Anchors.swift's runDir" "${f}"; then
  echo "mutant g-ret-a-wrapped: the claim landed on ONE line — this is the sibling mutant, not this one" >&2
  exit 1
fi
echo "mutant applied: core/bundlepath/bundlepath.go re-asserts the retracted claim across two comment lines"
