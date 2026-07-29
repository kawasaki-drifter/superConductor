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
  output="$("${bin}" -test.run "${run}" -test.count=1 -test.v 2>&1)"; rc=$?
else
  output="$(go test -tags "${tags}" -count=1 -v -run "${run}" "${pkg}" 2>&1)"; rc=$?
fi

[ -n "${out}" ] && printf '%s\n' "${output}" > "${out}"

# Top-level results only: `go test -v` prints subtest results indented, and counting those would let a
# single test with N subtests satisfy a declaration of N separate tripwires.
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
ran="$(printf '%s\n' "${output}" | grep -c '^--- PASS')"
skipped="$(printf '%s\n' "${output}" | grep -c -- '--- SKIP')"

where="${pkg}"
[ -n "${bin}" ] && where="$(basename "${bin}") "
line="$(printf '  %-36s -> %s %s' "${label}" "${where}" "${run}")"
[ -n "${teeth}" ] && line="${line}  [${teeth}]"

emit() { printf '%s  %s\n' "${line}" "$1"; }

if [ "${rc}" -ne 0 ]; then
  emit "RED (go test exit ${rc})"
  printf '%s\n' "${output}" | tail -25 >&2
  exit 1
fi

if [ "${skipped}" -gt 0 ]; then
  if [ "${skip}" = "unreachable" ]; then
    emit "UNREACHABLE-THIS-ROUND (${skipped} skipped — a SKIP is NOT a pass)${note:+ · ${note}}"
    exit 0
  fi
  emit "RED (${skipped} skipped; a tripwire that starts skipping is not observed — docs/06 never-fired vs working)"
  printf '%s\n' "${output}" | tail -25 >&2
  exit 1
fi

if [ "${ran}" -ne "${want}" ]; then
  emit "RED (${ran} test(s) RAN, ${want} declared)"
  {
    echo ""
    echo "TRIPWIRE NOT OBSERVED: '${label}' declares ${want} test(s) and ${ran} ran."
    if [ "${ran}" -lt "${want}" ]; then
      echo "A -run pattern that matches nothing exits 0. Renaming the test, deleting it, or moving its"
      echo "file behind another build tag all look like this. Do NOT lower the declared count to make"
      echo "this green — that is the exact defect (OPEN-FINDINGS 24TRIP-P6). Restore the observation."
    else
      echo "MORE tests ran than the line declares. Probably legitimate — a test joined the selection —"
      echo "but the declaration is now stale, and a stale declaration cannot detect the next removal."
      echo "Raise the count deliberately, having looked at what joined."
    fi
    echo "  pattern: ${run}   package: ${where}   tags: ${tags}"
  } >&2
  exit 1
fi

emit "green (${ran}/${want} EXECUTED this round)${note:+ · ${note}}"
exit 0
