#!/usr/bin/env bash
# Bring the appliance up and leave it running (docs/05-REPO.md §4). scd writes .run/address and
# .run/pids once it is listening. Build takes what it takes; the G0.1 budget is start->answer.
set -uo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "${root}"
mkdir -p .run

# Boot seam (docs/08 §3, CONTRACT D-1): honor ${SCD_BUILD_TAGS} so the SAME wiring boots the
# fixture-tagged daemon under the substance gate (SCD_BUILD_TAGS=gate → //go:build gate fixture
# ModelProvider + corpus) and the real build in production. `just build` never sets this var, so the
# shippable binary cannot contain the fixture path — the NATSEC invariant holds mechanically.
if [ -n "${SCD_BUILD_TAGS:-}" ]; then
  build_cmd=(go build -tags "${SCD_BUILD_TAGS}" -o .run/scd ./cmd/scd)
else
  build_cmd=(go build -o .run/scd ./cmd/scd)
fi
if ! "${build_cmd[@]}"; then
  echo "run: scd build failed" >&2
  exit 1
fi

# Daemonize: nohup so the daemon survives this script exiting.
nohup .run/scd --run-dir "${root}/.run" >.run/scd.log 2>&1 &

# Return only once it is actually listening (.run/address exists). Bounded so a stuck start fails
# loudly rather than hanging.
for _ in $(seq 1 100); do
  if [ -f "${root}/.run/address" ]; then
    exit 0
  fi
  sleep 0.1
done

echo "run: scd did not come up within 10s; log follows" >&2
cat .run/scd.log >&2
exit 1
