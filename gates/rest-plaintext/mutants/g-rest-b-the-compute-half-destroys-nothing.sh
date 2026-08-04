#!/usr/bin/env sh
# MUTANT for G-REST-a and G-REST-c.
#
# THE DEFECT: knowledge.ComputeHalf's Destroy returns nil WITHOUT destroying anything — the half is present
# in every composition and in every census, and it does nothing. This is the harder half of the same finding
# and the one a source census cannot see: `24ZERO-P2`'s discipline is that a destruction's error is never
# discarded, which says nothing about a destruction that succeeds at doing nothing. Only an EFFECT sweep
# tells the difference between a half that ran and a half that returned.
#
# EFFECT: G-REST-a RED and G-REST-c RED (the planted compute plaintext is still readable after the sweep).
# G-REST-b is deliberately NOT red — the half is still composed, which is the whole point: the census arm
# and the effect arm fail on DIFFERENT defects, and neither subsumes the other.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-rest-b: $f missing" >&2; exit 1; }

anchor='		Destroy: func() error { return ShredOwnedRoot(dir) },
		Gone:    func() (bool, error) { return stagingPlaintextGone(dir, applianceOwned) },
	}
}

// ComputeHalf'
if ! grep -qF 'func ComputeHalf(dir string) cryptoshred.Half {' "$f"; then
    echo "mutant g-rest-b: ComputeHalf not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

# Neuter ONLY ComputeHalf's Destroy, leaving StagingHalf's identical line untouched: the substitution is
# anchored on the Name that follows, which is unique to this half.
perl -0pi -e 's#Name:\s+"compute working plaintext",\n\t\tDestroy: func\(\) error \{ return ShredOwnedRoot\(dir\) \},#Name:    "compute working plaintext",\n\t\tDestroy: func() error { return nil }, // MUTANT g-rest-b: the half destroys NOTHING and reports success#' "$f"

grep -qF 'MUTANT g-rest-b' "$f" || { echo "mutant g-rest-b: marker not present after mutation" >&2; exit 1; }

# The STAGING half must be untouched — else this mutant proves something wider than it claims.
if ! grep -qF 'Name:    "provisioned staging corpus",' "$f"; then
    echo "mutant g-rest-b: the staging half was disturbed — over-applied" >&2; exit 1
fi
staging_destroy="$(grep -c 'return ShredStagingDir(dir)' "$f" || true)"
if [ "${staging_destroy}" != "1" ]; then
    echo "mutant g-rest-b: expected exactly ONE surviving ShredStagingDir Destroy (the staging half's), found ${staging_destroy}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-rest-b: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-rest-b applied: ComputeHalf destroys nothing and reports success"
