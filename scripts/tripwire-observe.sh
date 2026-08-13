#!/usr/bin/env bash
#
# tripwire-observe.sh — the per-round tripwire OBSERVER (OPEN-FINDINGS 24TRIP-P6).
#
# Reviewer-authored, like everything that decides whether a round observed something.
#
# WHY THIS EXISTS. `just tripwire` used to judge every tripwire by `go test`'s EXIT CODE alone, and
# `go test -run <pattern>` that matches NO test exits 0. So a tripwire could stop being observed while
# the target printed `deterministic subset GREEN` and the index kept printing the line with its teeth
# named. MEASURED by the prover (pass 28, `AUDIT-...-PROVER28.md` F1): renaming
# `TestG22g_RecordRefusesRawDML`, or flipping ONE build tag on `gates/L2.2/g22g_raw_dml_test.go` from
# `//go:build gate` to `//go:build gate && livegate`, left `just tripwire` at exit 0 GREEN — and the
# mutant runner then reclassified that tripwire as a livegate one and DEFERRED it indefinitely. The
# append-only record — `docs/00` §3, "The system reports its own truth" — was observed by nothing,
# anywhere, and every mechanism said green.
#
# The guard already existed one file over: `scripts/mutants.sh` refuses a gate whose `-run` pattern
# matched no test (exit 4, "GATE DID NOT EXECUTE"). It was in the synthetic path and missing from the
# load-bearing one. This script is that guard, moved to where the round actually reads.
#
# THE RULE. An index line may claim it was observed this round only if the number of tests that RAN
# equals the number the line DECLARES. Not `>= 1` — EXACTLY the declared count, so that removing one
# member of a family (`TestG_L22h_` selects five) is a shortfall rather than a silent narrowing, and
# so that adding a test to a selection forces the reviewer to look at the declaration rather than
# letting the count drift. `--want 0` is refused: an index line that claims to observe nothing is not
# an observation, and a zero-count declaration is how this check would be neutered.
#
# A SKIP IS NOT A PASS (docs/06 never-fired vs working). Default policy is RED. `--skip unreachable`
# is for the entries whose unreachability is a real host property (no hdiutil, no Secure Enclave) —
# they print UNREACHABLE, which is a different word from green, and the caller decides.
#
# TWO RULES, EVALUATED INDEPENDENTLY (OPEN-FINDINGS 24TRIP-P8). The first draft returned from the skip
# branch ABOVE the count check, so under `--skip unreachable` the declared `--want` was inert at every
# value — `2`, `5`, `99` and `1` over one selection all produced byte-identical output and exit 0, and
# the declared count was not even printed, so the operator could not check it either. One of the two
# lines carrying the flag is tripwire #1, the seal: four members, three of which skip on this host every
# round. Unreachability is a statement about EXECUTION; the count is a statement about MEMBERSHIP. A
# round that could not execute still knows how many tests its selection contained, so `ran + skipped ==
# want` is checked FIRST and under every policy, and an honest unreachable line STATES the arithmetic.
#
# THE COUNT IS A PROPERTY OF THE TEST BINARY'S REPORT, NOT OF ITS OUTPUT (OPEN-FINDINGS 24TRIP-P9). The
# first draft counted `^--- PASS` lines in the transcript of the very tests it was counting — a proxy for
# the effect, and the observed party writing the observer's evidence. MEASURED: one test printing two
# `--- PASS:` lines at column 0 satisfied `--want 3`. Gate tests in this tree routinely echo captured
# `go test` transcripts (G0.6's runsGreenHere, G0.7's runObserver, the L1.3 livegates), so this was one
# success-path echo away from being live on a §3 family. Both paths now read `go test -json` events:
# anything a test PRINTS is JSON-escaped inside an `Output` event and cannot forge an `Action` one. The
# `--bin` path gets the same protection only with `-test.v=test2json` — plain `-test.v` piped through
# `go tool test2json` reconstructs events from the TEXT and forges exactly as before, which is measured
# in REVIEW-24TRIP-P7-P8-P9.md, not assumed.
#
# usage:
#   scripts/tripwire-observe.sh --label L --want N --run PAT --pkg ./gates/X/ [--tags 'gate']
#                               [--teeth TEXT] [--skip red|unreachable] [--bin PATH] [--out FILE]
#                               [--note TEXT]
#
# exit: 0 observed (or honestly UNREACHABLE under --skip unreachable) · 1 RED · 3 misuse
#
# `--bin PATH` runs an already-built (and possibly codesigned) test binary instead of `go test` — the
# seal family cannot be observed any other way, and it must be counted like everything else.

set -uo pipefail

label=""; want=""; run=""; pkg=""; tags="gate"; teeth=""; skip="red"; bin=""; out=""; note=""

while [ "$#" -gt 0 ]; do
  case "$1" in
    --label) label="${2:-}"; shift 2 ;;
    --want)  want="${2:-}";  shift 2 ;;
    --run)   run="${2:-}";   shift 2 ;;
    --pkg)   pkg="${2:-}";   shift 2 ;;
    --tags)  tags="${2:-}";  shift 2 ;;
    --teeth) teeth="${2:-}"; shift 2 ;;
    --skip)  skip="${2:-}";  shift 2 ;;
    --bin)   bin="${2:-}";   shift 2 ;;
    --out)   out="${2:-}";   shift 2 ;;
    --note)  note="${2:-}";  shift 2 ;;
    *) echo "tripwire-observe: unknown argument '$1'" >&2; exit 3 ;;
  esac
done

die() { echo "tripwire-observe: $*" >&2; exit 3; }

[ -n "${label}" ] || die "--label is required (it is the index line)"
[ -n "${run}" ]   || die "--run is required"
[ -n "${want}" ]  || die "--want is required: an index line that declares no count cannot be short of it"
case "${want}" in ''|*[!0-9]*) die "--want must be a non-negative integer, got '${want}'" ;; esac
if [ "${want}" -lt 1 ]; then
  die "--want 0 on '${label}': an index line that claims to observe nothing is not an observation.
This is the vacuity 24TRIP-P6 is about, expressed as a declaration instead of a rename."
fi
if [ -z "${bin}" ] && [ -z "${pkg}" ]; then
  die "--pkg is required unless --bin is given"
fi
case "${skip}" in red|unreachable) ;; *) die "--skip must be 'red' or 'unreachable', got '${skip}'" ;; esac

if [ -n "${bin}" ]; then
  output="$(go tool test2json -t "${bin}" -test.run "${run}" -test.count=1 -test.v=test2json 2>&1)"; rc=$?
else
  output="$(go test -json -tags "${tags}" -count=1 -run "${run}" "${pkg}" 2>&1)"; rc=$?
fi

[ -n "${out}" ] && printf '%s\n' "${output}" > "${out}"

# Top-level results only. A subtest's event carries a `Test` name containing `/`, so the patterns below
# exclude it: counting subtests would let one test with N subtests satisfy a declaration of N separate
# tripwires, and the package-level `pass` event (which carries no `Test` field at all) would satisfy a
# declaration on its own.
#
# The two patterns are now SYMMETRIC. They did not used to be — `ran` was anchored (`^--- PASS`) and
# `skipped` was not (`--- SKIP`), and `go test -v` indents subtest results, so a single skipped SUBTEST
# anywhere in a selection disarmed the top-level declaration (OPEN-FINDINGS 24TRIP-P8, secondary).
# MEASURED at the time: a top-level PASS with one skipping subtest read as `RED (1 skipped)`. An
# asymmetry between two counters that are compared against each other is a defect on its own.
#
# NO ERROR-SWALLOWING SUFFIX ON THESE TWO LINES, and that is not a style note: `grep -c` exits 1 when
# the count is 0 while still printing `0`, so the idiomatic swallow would be a fake control (docs/03,
# gates/antipattern A04) in the middle of the counter — discarding the one signal this script exists to
# produce. There is no `set -e` here, so the substitution's non-zero status is discarded anyway and
# `ran` is `0`, which is exactly the shortfall the check below must see.
#
# A04 caught the first draft of this file, which had the swallow on both lines. It then caught the
# COMMENT that explained why the swallow had been removed, because A04 matches the literal text and
# cannot tell a mention from a use — the same shape as G0.6's own first draft, which opened its scan at
# a comment quoting the heading it was looking for. A04 is frozen and I did not touch it: making it
# comment-aware is the direction `docs/04` #5 warns about. The cost is this paraphrase. Recorded in
# REVIEW-24TRIP-P6-24LEDGER-P1-24MUT-P4.md §6.
ran="$(printf '%s\n' "${output}" | grep -cE '"Action":"pass",[^}]*"Test":"[^"/]+"')"
skipped="$(printf '%s\n' "${output}" | grep -cE '"Action":"skip",[^}]*"Test":"[^"/]+"')"

# The JSON is the verdict channel; this is the human one. Every line a test wrote is in an `Output`
# event, escaped — unescaping it for the operator's eyes changes nothing about what was counted.
transcript() {
  printf '%s\n' "${output}" \
    | sed -n 's/^.*"Output":"\(.*\)"}$/\1/p' \
    | tail -30 \
    | while IFS= read -r l; do printf '%b' "${l}"; done
}

where="${pkg}"
[ -n "${bin}" ] && where="$(basename "${bin}") "
line="$(printf '  %-36s -> %s %s' "${label}" "${where}" "${run}")"
[ -n "${teeth}" ] && line="${line}  [${teeth}]"

emit() { printf '%s  %s\n' "${line}" "$1"; }

if [ "${rc}" -ne 0 ]; then
  emit "RED (go test exit ${rc})"
  transcript >&2
  exit 1
fi

# RULE ONE — MEMBERSHIP. How many tests did the selection contain? Checked before, and independently of,
# whether they could execute. This is the rule 24TRIP-P8 found sitting BELOW the unreachable return.
if [ "${skipped}" -gt 0 ] && [ "${skip}" = "unreachable" ]; then
  emit "UNREACHABLE-THIS-ROUND (${skipped} skipped — a SKIP is NOT a pass)${note:+ · ${note}}"
  exit 0
fi
selected=$((ran + skipped))
if [ "${selected}" -ne "${want}" ]; then
  emit "RED (${ran} ran, ${skipped} skipped, ${want} declared)"
  {
    echo ""
    echo "TRIPWIRE NOT OBSERVED: '${label}' declares ${want} test(s); the selection contained ${selected}"
    echo "(${ran} ran, ${skipped} skipped)."
    if [ "${selected}" -lt "${want}" ]; then
      echo "A -run pattern that matches nothing exits 0. Renaming the test, deleting it, or moving its"
      echo "file behind another build tag all look like this. Do NOT lower the declared count to make"
      echo "this green — that is the exact defect (OPEN-FINDINGS 24TRIP-P6). Restore the observation."
      echo "A member that SKIPS still counts as selected: a host that cannot execute a tripwire is a"
      echo "different thing from a tripwire that is no longer there (OPEN-FINDINGS 24TRIP-P8)."
    else
      echo "MORE tests were selected than the line declares. Probably legitimate — a test joined the"
      echo "selection — but the declaration is now stale, and a stale declaration cannot detect the next"
      echo "removal. Raise the count deliberately, having looked at what joined, and raise it in"
      echo "gates/D0/g10_tripwire_membership_test.go too — that file is where the count is declared."
    fi
    echo "  pattern: ${run}   package: ${where}   tags: ${tags}"
  } >&2
  exit 1
fi

# RULE TWO — EXECUTION. The membership arithmetic held; did the tests actually run?
if [ "${skipped}" -gt 0 ]; then
  if [ "${skip}" = "unreachable" ]; then
    emit "UNREACHABLE-THIS-ROUND (${ran} ran, ${skipped} skipped, ${want} declared — a SKIP is NOT a pass)${note:+ · ${note}}"
    exit 0
  fi
  emit "RED (${ran} ran, ${skipped} skipped; a tripwire that starts skipping is not observed — docs/06 never-fired vs working)"
  transcript >&2
  exit 1
fi

emit "green (${ran}/${want} EXECUTED this round)${note:+ · ${note}}"
exit 0
