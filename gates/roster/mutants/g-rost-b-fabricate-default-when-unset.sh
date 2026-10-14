#!/usr/bin/env sh
# MUTANT for G-ROST-b, the control (a box started with SC_LOADOUT UNSET serves [] honestly).
#
# THE DEFECT: a developer "helpfully" falls back to a hardcoded default roster entry when SC_LOADOUT is
# unset, instead of leaving s.loadout at the empty Manifest() — the exact docs/04 #2/#6 shape ("the system
# fabricates a state it never measured") the control exists to catch. Without -b, a fix for G-ROST-a that
# serves SOMETHING non-empty regardless of whether SC_LOADOUT was actually read would still pass -a
# vacuously; this mutant proves -b is the one that would catch it. G-ROST-a is untouched by this mutation
# (its own SC_LOADOUT-set branch is unchanged), so this isolates the control from the defect it controls
# for.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/main.go"

anchor='			log.Printf("scd: SC_LOADOUT=%s set but could not populate served roster at boot: %v", loadoutPath, lerr)
		}
	}'

if ! grep -qF 'log.Printf("scd: SC_LOADOUT=%s set but could not populate served roster at boot: %v", loadoutPath, lerr)' "${f}"; then
  echo "mutant g-rost-b-fabricate-default-when-unset: boot-time SC_LOADOUT block not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/(\t\t\tlog\.Printf\("scd: SC_LOADOUT=%s set but could not populate served roster at boot: %v", loadoutPath, lerr\)\n\t\t\}\n\t\})\n/$1 else {\n\t\ts.loadout.Store(&router.Manifest{Entries: []router.Entry{{Name: "default-model", Capability: "reason", Tier: "frontier", Origin: "local-test", Resident: true}}})\n\t}\n/' "${f}"

# Verify against CODE: the fabricated-default else branch must actually be present now.
if ! grep -qF 'Name: "default-model", Capability: "reason", Tier: "frontier", Origin: "local-test", Resident: true' "${f}"; then
  echo "mutant g-rost-b-fabricate-default-when-unset: fabricated default entry not found after mutation — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: cmd/scd/main.go stores a hardcoded non-empty roster when SC_LOADOUT is unset"
