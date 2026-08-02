#!/usr/bin/env sh
# G-RH-i mutant (c) — A CLIENT ADDED TOMORROW, IN THE PLACE THE OLD SHAPE OF THIS GATE COULD NOT REACH.
#
# This is `H-b57-1` as a mutation: *"I fixed it; nothing gates it, and a future `curl` added to any script
# is invisible again."* A fifth invocation is added to the launcher — an ordinary post-boot health probe,
# the exact kind of line the last four rounds each added one of — written the way somebody who had not
# read `24SPILL-P16` would write it: `--noproxy '*'` present, because that is the flag the file is full
# of, and no `-q`, because nothing tells them.
#
# IT IS PLACED AFTER `go build` ON PURPOSE. The arm of this gate that boots the whole launcher stops at the
# build (no `go.mod` in its copied root), so this site is reachable ONLY by the census arm — the half that
# reads each invocation out of the product file at run time and drives it. That is the half the builder
# named as the most valuable thing in the unit, and this mutant is the only one that can tell it apart
# from a gate that knows about three curls because somebody typed three curls into it.
#
# It is not `|| true`-guarded: `run.sh` sets `-uo pipefail` and NOT `-e`, so a failing probe does not stop
# the launcher — and a fake control here would red `gates/antipattern` A04 instead, which is a different
# gate's finding and would make this mutant's RED unattributable.
#
# Runs from the repo root. Explicit if/then. Verifies against CODE, not comments.
set -eu

f="scripts/run.sh"
anchor='[ "${code}" = "200" ] || say "note: /v1/worthalook returned ${code}'
probe='curl -s --noproxy '"'"'*'"'"' --max-time 5 -o /dev/null "${addr}/v1/status" -H "Authorization: Bearer ${tok}"'

if ! grep -qF "$anchor" "$f"; then
  echo "grh-i-c: step 7a's liveness check is not where this mutant anchors — refusing to apply." >&2
  echo "  RE-DERIVE against the property (every curl the shipped scripts run performs no configuration" >&2
  echo "  lookup, INCLUDING one added after this gate was written), never by re-pointing this grep." >&2
  exit 1
fi

before_sites="$(grep -c 'curl ' "$f")"

awk -v probe="$probe" '
  { print }
  index($0, "[ \"${code}\" = \"200\" ] || say \"note: /v1/worthalook returned") == 1 && !done {
      print probe
      done = 1
  }
' "$f" > "$f.grh-i-c" && mv "$f.grh-i-c" "$f"

after_sites="$(grep -c 'curl ' "$f")"
if [ "${after_sites}" -ne $((before_sites + 1)) ]; then
  echo "grh-i-c: the new invocation did not land (${before_sites} -> ${after_sites} curl lines)." >&2
  echo "  A mutant that mutates nothing and reports success is docs/04 #3." >&2
  exit 1
fi
if ! grep -qF "$probe" "$f"; then
  echo "grh-i-c: the added line is not the line this mutant claims to have added." >&2
  exit 1
fi
# AND IT MUST BE THE ONLY UNPROTECTED ONE. If the shipped sites had lost their `-q` too, this mutant would
# be measuring mutant (a)'s defect and claiming the census's.
if [ "$(grep -c 'curl -q ' "$f")" -lt 4 ]; then
  echo "grh-i-c: the shipped invocations no longer carry \`-q\` — this mutant must ADD one unprotected" >&2
  echo "  site and leave every existing one exactly as it was." >&2
  exit 1
fi
