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

case "${1:-}" in
  --calibrate)       calibrate "${2:-}" ;;
  --verify-coverage) verify_coverage "${2:-}" ;;
  *)
    echo "usage: mutants.sh --calibrate <fixture> | --verify-coverage <gates-dir>" >&2
    exit 2
    ;;
esac
