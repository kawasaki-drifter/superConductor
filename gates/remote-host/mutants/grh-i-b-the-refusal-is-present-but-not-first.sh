#!/usr/bin/env sh
# G-RH-i mutant (b) — THE REFUSAL IS PRESENT AND IT IS NOT REACHED.
#
# `-q` is still on the preflight invocation. It is no longer the FIRST parameter, and curl honours `-q`
# only there — every other position is silently accepted and does nothing. So the flag is in the diff, in
# the review, and in every source-shape assertion anyone might write, and the socket moves anyway.
#
# THIS IS THE LAWS-OF-THE-EXAM SHAPE, AT THE FIX ITSELF: *a refusal PRESENT is not a refusal REACHED.* It
# is also an entirely ordinary thing to ship — a flag reordered while adding an option, a formatter, a
# rebase that lands `-q` after `-s`. Nothing about the resulting line looks wrong.
#
# MEASURED ON THIS BOX BEFORE THIS MUTANT WAS WRITTEN (curl 8.7.1, one process, two listeners, a `.curlrc`
# naming `connect-to`): `-q` FIRST -> the ENGINE was reached; `-q` LAST -> the PEER was reached; no `-q`
# -> the PEER was reached. The mutation is the middle row, and it is why this is not mutant (a) again.
#
# It touches ONE site, deliberately: run.sh's preflight, which BOTH of this gate's methods reach (the whole
# launcher executed, and the census that reads each site out of the file and drives it). A mutant that
# moved all four would not distinguish them.
#
# Runs from the repo root (scripts/mutants.sh --apply cd's there). Explicit if/then. Verifies against CODE.
set -eu

f="scripts/run.sh"

# The site, identified by its DESTINATION rather than by its option list, so the check does not go stale
# the next time an option is added. A comment cannot satisfy it: the awk clause requires the line to be a
# curl INVOCATION and comment lines are excluded explicitly (H-r55-1).
site_has_q() {
  awk '/^[[:space:]]*#/ {next} /\/api\/version"/ && /curl -q / {n++} END {exit !(n==1)}' "$f"
}
site_has_trailing_q() {
  awk '/^[[:space:]]*#/ {next} /\/api\/version" -q/ && /curl -s / {n++} END {exit !(n==1)}' "$f"
}

if ! site_has_q; then
  echo "grh-i-b: the launcher's preflight is not one \`curl -q \` invocation naming /api/version —" >&2
  echo "  refusing to apply (it would mutate nothing and report success, docs/04 #3)." >&2
  echo "  RE-DERIVE against the PROPERTY — the launcher's preflight curl performs no configuration" >&2
  echo "  lookup, and the flag that does that is only honoured FIRST — never by re-pointing this grep." >&2
  exit 1
fi

before_q="$(grep -c -- ' -q' "$f")"

# Take `-q` off the front of that one invocation and put it back at the end, after the URL. `$&` is the
# whole match.
#
# NEITHER SIDE OF THIS SUBSTITUTION SPELLS A SHELL VARIABLE, and that is not tidiness. Perl INTERPOLATES
# before `\Q` quotes, so a pattern written `\Q"${ollama_root}/api/version"\E` matches
# `"/api/version"` — the shell variable is read as a perl one, expands to nothing, and the mutation
# silently does not apply. MEASURED here on the first draft of this file; the guard below is what caught
# it. Match a substring with no `$` in it instead.
perl -i -pe 'next unless m{/api/version"}; s{curl -q }{curl }; s{ollama_root\}/api/version"}{$& -q}' "$f"

if site_has_q; then
  echo "grh-i-b: the preflight still reads \`curl -q \` — the mutation did not take." >&2
  exit 1
fi
if ! site_has_trailing_q; then
  echo "grh-i-b: the mutated preflight is not in the shape this mutant claims (\`-q\` present, and LAST)." >&2
  echo "  This is a bug in the mutant, not in the code." >&2
  exit 1
fi
# AND THE FLAG IS STILL THERE, tree-wide. The whole claim of this mutant is that a present-but-unreached
# refusal reads as a correct one; had the mutation DELETED it, this would be mutant (a) with a worse name.
if [ "$(grep -c -- ' -q' "$f")" -ne "${before_q}" ]; then
  echo "grh-i-b: the count of \`-q\` in $f changed (${before_q} -> $(grep -c -- ' -q' "$f"))." >&2
  echo "  This mutant must MOVE one, never remove one." >&2
  exit 1
fi
