# superConductor — the one entrypoint (docs/05-REPO.md §2).
# `just run | gates | mutants | test | lint | build`

default:
    @just --list

# Bring the appliance up and USE it. Writes .run/address + .run/pids (docs/05-REPO.md §4).
run:
    bash scripts/run.sh

# Stop everything `just run` started; remove .run/. Leaves no processes.
run-stop:
    bash scripts/run-stop.sh

# THE EXAM. Reads gates/ and NOTHING else — the builder's own tests do not decide done
# (docs/03-METHOD.md §2). Do not widen this target.
gates:
    go test -tags gate ./gates/...

# The mutant coverage check (docs/03-METHOD.md §3): a gate with no recorded red mutant is not done.
#
# TREE-WIDE since 2026-07-23. It previously verified `gates/D0` ONLY, so every other unit's mutant pass
# rested on pasted terminal output: the mechanism docs/03 §3 makes load-bearing for *done* was mechanically
# enforced for one unit out of thirty-three. Audit findings 21-F2 / 23-F3 (AUDIT-FINDINGS-2026-07-21.md,
# AUDIT-FINDINGS-2026-07-23.md), both HIGH, both unresolved for two days because the reopen channel was
# inert (AUDIT-FINDINGS-2026-07-23-META.md).
#
# Walks every directory holding gate files at ANY depth — L0/l0*, L3/l3*, L4/l4*, SPINE/s* are nested, and
# a top-level-only loop would silently re-create a narrower version of the same hole.
mutants:
    #!/usr/bin/env bash
    set -uo pipefail
    fail=0
    for d in $(find gates -name 'g*_*.go' -not -path '*/mutants/*' -exec dirname {} \; | sort -u); do
      bash scripts/mutants.sh --verify-coverage "$d" || fail=1
    done
    if [ "$fail" -ne 0 ]; then
      echo ""
      echo "mutants: at least one gate has no recorded mutant. A gate with no recorded RED mutant is not done."
      exit 1
    fi

# The builder's own tests. These do NOT decide done.
test:
    go test ./...

lint:
    golangci-lint run

build:
    go build ./...
