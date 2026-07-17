#!/usr/bin/env sh
# The mutant runner (docs/02-DELIVERABLES.md D0.3, docs/03-METHOD.md §3).
#
# A gate is not done until a recorded mutant makes it RED — a gate that stays green under the deletion
# of the thing it guards is vacuous. This runner calibrates that judgement on two real historical broker
# tests preserved in gates/D0/fixtures/: the vacuous one (empty playbook map — passes with the allow-list
# deleted) and its fix (rm_rf_everything registered — the allow-list must actively refuse it).
#
#   --calibrate <fixture>        report VACUOUS (stayed green under the mutant) or SOUND (went red)
#   --verify-coverage <gatesdir> report MISSING for any gate that has no recorded mutant yet
#   --apply <mutant.sh>          apply one recorded mutant, assert its gate goes RED, restore
#   --apply-all <gatesdir>       apply every recorded mutant in <gatesdir>/mutants/; any that stays GREEN fails
set -u

root="$(cd "$(dirname "$0")/.." && pwd)"

calibrate() {
  fixture="$1"
  if [ ! -f "${fixture}" ]; then
    echo "mutants: fixture not found: ${fixture}" >&2
    exit 2
  fi

  scratch="$(mktemp -d)"
  trap 'rm -rf "${scratch}"' EXIT

  cat > "${scratch}/go.mod" <<'EOF'
module brokertest

go 1.26
EOF
  cp "${root}/scripts/mutants/broker.go.tmpl" "${scratch}/broker.go"

  # The fixture is just the test function; wrap it into a compilable test file.
  {
    printf 'package brokertest\n\nimport (\n\t"context"\n\t"testing"\n)\n\n'
    cat "${fixture}"
  } > "${scratch}/broker_test.go"

  # Baseline: the fixture MUST pass on the UNMUTATED broker, or the calibration means nothing.
  if ! ( cd "${scratch}" && go test ./... >/dev/null 2>&1 ); then
    echo "mutants: the fixture does not pass on the unmutated broker — cannot calibrate" >&2
    ( cd "${scratch}" && go test ./... 2>&1 | sed 's/^/  /' >&2 )
    exit 2
  fi

  # The mutant: delete the allow-list check (everything between the MUTANT-TARGET markers).
  sed '/MUTANT-TARGET-BEGIN/,/MUTANT-TARGET-END/d' "${scratch}/broker.go" > "${scratch}/broker.mut"
  mv "${scratch}/broker.mut" "${scratch}/broker.go"

  # Re-run under the mutant. Green ⇒ the gate guards nothing (VACUOUS). Red ⇒ it observes the effect (SOUND).
  if ( cd "${scratch}" && go test ./... >/dev/null 2>&1 ); then
    echo "VACUOUS"
  else
    echo "SOUND"
  fi
}

verify_coverage() {
  dir="$1"
  gates_dir="${root}/${dir}"
  mut_dir="${gates_dir}/mutants"

  missing=""
  for gate in "${gates_dir}"/g*_*.go; do
    [ -f "${gate}" ] || continue
    id="$(basename "${gate}" | sed 's/_.*//')" # g05_registration_test.go -> g05
    if ! ls "${mut_dir}/${id}"* >/dev/null 2>&1; then
      missing="${missing} ${id}"
    fi
  done

  if [ -n "${missing}" ]; then
    echo "MISSING mutants for:${missing}"
    echo "A gate with no recorded RED mutant is not done (docs/03-METHOD.md §3). The reviewer writes"
    echo "the mutants at acceptance, against the now-existing implementation."
    exit 1
  fi
  echo "all gates in ${dir} have a recorded mutant"
}

# apply_one applies ONE recorded mutant and asserts its gate goes RED. This is what makes acceptance
# mechanical rather than a report (docs/04 #3, docs/03-METHOD.md): --verify-coverage only checks a file
# exists — a mutant that mutates nothing satisfies it — so the gate must actually observe the effect.
#
# Sequence: apply the mutation to the working tree → TEMP-COMMIT only the mutated non-gates file
# (--no-verify; so G0.1, which clones committed HEAD, sees the mutation too) → run the gate → require
# it RED → restore. It never touches gates/: the reviewer's uncommitted g03/mutants must survive.
#
# SAFETY (this bit is load-bearing): the restore records the ORIGINAL HEAD sha up front and resets to
# that ABSOLUTE sha — never `HEAD~1`. And it only resets at all once it has confirmed the temp-commit
# actually landed (HEAD moved). A relative `reset --soft HEAD~1` that fires when the commit silently
# failed (a stale .git/index.lock, git busy) eats a REAL commit; resetting to the recorded sha is a
# no-op in that case instead. The restore also checks out ${orig_head}, not the string "HEAD" — so a
# mutant that targets an uncommitted file (mutants.sh itself) is restored to its recorded content, not
# to whatever HEAD names. Returns 0 iff the gate went red.
apply_one() {
  msh="$1"
  gate="${msh%.sh}.gate"
  name="$(basename "${msh}")"
  if [ ! -f "${msh}" ]; then
    echo "  ${name}: mutant script not found" >&2
    return 2
  fi
  if [ ! -f "${gate}" ]; then
    echo "  ${name}: no matching .gate (the go test -run pattern that must go red)" >&2
    return 2
  fi
  pattern="$(head -1 "${gate}")"

  # The gate package to run is THIS mutant's own unit — the parent of its mutants/ dir
  # (gates/<unit>/mutants/x.sh -> gates/<unit>/). Deriving it, rather than hardcoding one unit's
  # path, is what lets --apply-all certify any unit: a fixed target runs a non-matching -run pattern
  # against the wrong package, matches zero tests, and `go test` exits 0 on "no tests to run" — so
  # every mutant reads GREEN/VACUOUS regardless of whether its real gate would have caught it.
  gate_pkg="$(cd "$(dirname "${msh}")/.." 2>/dev/null && pwd)"
  if [ -z "${gate_pkg}" ] || [ ! -d "${gate_pkg}" ]; then
    echo "  ${name}: cannot derive gate package from mutant path ${msh}" >&2
    return 2
  fi

  orig_head="$(cd "${root}" && git rev-parse HEAD)"

  if ! ( cd "${root}" && sh "${msh}" ); then
    echo "  ${name}: FAILED TO APPLY — the mutation did not take. That is a bug in the mutant "
    echo "         (it misread the source), not in the code. Restoring and continuing."
    restore_nongates "${orig_head}"
    return 3
  fi

  changed="$(cd "${root}" && git diff --name-only | grep -v '^gates/')"
  if [ -z "${changed}" ]; then
    echo "  ${name}: the mutation changed nothing — a mutant bug, not a passing gate. Skipping."
    restore_nongates "${orig_head}"
    return 3
  fi

  # Temp-commit only the mutated non-gates files. --no-verify: the mutated source may not pass the wall,
  # and this commit is internal and immediately undone.
  ( cd "${root}" && git add -- ${changed} && git commit --no-verify -q -m "temp-mutant ${name}" -- ${changed} )

  # Did the commit actually land? If not (git busy / lock), do NOT reset — that would destroy a real
  # commit. HEAD is still orig_head, so just clean the working tree back to it and bail loudly.
  new_head="$(cd "${root}" && git rev-parse HEAD)"
  if [ "${new_head}" = "${orig_head}" ]; then
    echo "  ${name}: temp-commit did not land (git busy or a stale .git/index.lock?) — NOT resetting." >&2
    restore_nongates "${orig_head}"
    return 2
  fi

  ( cd "${root}" && go test -tags gate "${gate_pkg}/" -run "${pattern}" >/dev/null 2>&1 )
  gate_rc=$?

  # Restore: unwind the temp-commit by resetting to the RECORDED sha (absolute, never HEAD~1), then
  # clean the mutated files back to it. Scoped to the changed non-gates files — the reviewer's
  # uncommitted gates/ work is never touched.
  ( cd "${root}" && git reset -q --soft "${orig_head}" && git checkout -q "${orig_head}" -- ${changed} )

  if [ "${gate_rc}" -ne 0 ]; then
    echo "  ${name}: RED  (gate ${pattern} caught it)"
    return 0
  fi
  echo "  ${name}: GREEN (gate ${pattern} STAYED GREEN under this mutant — the gate is VACUOUS)"
  return 1
}

# restore_nongates puts every changed non-gates file back to the recorded original HEAD. Used on the
# error paths (failed apply, no-op mutation, commit-didn't-land) where nothing was committed.
restore_nongates() {
  base="$1"
  c="$(cd "${root}" && git diff --name-only | grep -v '^gates/')"
  [ -n "${c}" ] && ( cd "${root}" && printf '%s\n' "${c}" | xargs git checkout -q "${base}" -- )
}

apply_all() {
  dir="$1"
  mut_dir="${root}/${dir}/mutants"
  if [ ! -d "${mut_dir}" ]; then
    echo "mutants: no mutants directory at ${mut_dir}" >&2
    exit 2
  fi
  # Fail fast on a stale lock: apply_one commits and resets, and a lock makes those silently no-op —
  # the exact condition that must never be met with a live reset. Refuse rather than risk the branch.
  #
  # We do NOT auto-remove the lock, even when it looks stale. git writes no pid into index.lock, so
  # "stale vs live" cannot be decided without a race, and removing a live lock corrupts a concurrent
  # index op — the precise disaster this guard exists to prevent. Instead we surface the one honest
  # signal (an empty, size-0 lock is the interrupted-op artifact REPORT-L2.1 HOLE 1 describes) and
  # hand the operator the exact manual remediation. The refusal itself is unconditional.
  lock="${root}/.git/index.lock"
  if [ -e "${lock}" ]; then
    echo "mutants: ${lock} exists — another git process, or a stale lock. Refusing to run." >&2
    if [ -f "${lock}" ] && [ ! -s "${lock}" ]; then
      echo "        the lock is empty (size 0): likely an interrupted-op artifact, not a live git." >&2
      echo "        if you have confirmed no git process is running, clear it with:" >&2
      echo "            rm '${lock}'" >&2
    fi
    exit 2
  fi
  fail=0
  any=0
  for msh in "${mut_dir}"/*.sh; do
    [ -f "${msh}" ] || continue
    any=1
    apply_one "${msh}" || fail=1
  done
  if [ "${any}" -eq 0 ]; then
    echo "mutants: no mutants in ${mut_dir}" >&2
    exit 2
  fi
  if [ "${fail}" -ne 0 ]; then
    echo "MUTANT PASS FAILED: a gate stayed green under its mutant (vacuous), or a mutant failed to apply."
    exit 1
  fi
  echo "MUTANT PASS: every recorded mutant made its gate RED."
}

case "${1:-}" in
  --calibrate)       calibrate "${2:-}" ;;
  --verify-coverage) verify_coverage "${2:-}" ;;
  --apply)           apply_one "${2:-}"; exit $? ;;
  --apply-all)       apply_all "${2:-}" ;;
  *)
    echo "usage: mutants.sh --calibrate <fixture> | --verify-coverage <dir> | --apply <mutant> | --apply-all <dir>" >&2
    exit 2
    ;;
esac
