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
mutants:
    bash scripts/mutants.sh --verify-coverage gates/D0

# The builder's own tests. These do NOT decide done.
test:
    go test ./...

lint:
    golangci-lint run

build:
    go build ./...
