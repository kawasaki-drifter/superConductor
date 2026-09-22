#!/usr/bin/env sh
# MUTANT (G-WALR-a) — a citation that resolves against the live corpus is served with a hardcoded,
# plausible-looking id instead of the document it actually resolved to.
#
# This is the CONTRACT's own named defect shape (gates/worthalook-resolve/CONTRACT.md §4,
# "stale-doc-id" — "resolve doc_id once ... and never re-check it against the live /v1/library set ...
# exercised as a mutant that hardcodes a plausible-looking but never-served id"). It targets the ONE
# line that turns a resolved chunk id into the served doc_id, leaving every honesty check (Class/Kind
# guards, the citation walk itself) untouched — so G-WALR-b (the ungrounded arm) is unaffected and
# only G-WALR-a's live cross-check against /v1/library, which is the only thing that CAN catch a
# doc_id that looks real but was never actually served, goes red.
set -eu

f="cmd/scd/worthalook.go"

if ! grep -qF 'return docID' "${f}"; then
  echo "g-walr-a-stale-doc-id: target return statement not present in ${f} — refusing to mutate nothing" >&2
  exit 1
fi

perl -0pi -e 's{if docID := docIDByChunk\[chunkID\]; docID != "" \{\n\t\t\t\treturn docID\n\t\t\t\}}{if docID := docIDByChunk[chunkID]; docID != "" {\n\t\t\t\treturn "doc-stale-0000-never-served"\n\t\t\t}}' "${f}"

if ! grep -qF 'return "doc-stale-0000-never-served"' "${f}"; then
  echo "g-walr-a-stale-doc-id: mutation did not apply" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-walr-a-stale-doc-id: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0
