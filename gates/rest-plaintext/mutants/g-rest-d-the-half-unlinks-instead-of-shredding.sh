#!/usr/bin/env sh
# MUTANT for G-REST-d. CONTRACT.md §6, named there in advance by r59 and OWED at this acceptance.
#
# THE DEFECT: knowledge.ComputeHalf's Destroy is reduced to a bare os.RemoveAll(dir). That is `24STAGE-P2`
# in one character — verbatim the defect `staging_shred.go`'s own comment names as the reason
# ShredStagingDir exists rather than os.RemoveAll ("performs no OVERWRITE, so the bytes of the main file
# outlive the unlink"). It is the family's OWN historical defect, not one invented for this arm.
#
# ⭐ MUTATE A NEW DETECTOR TOWARD ITS FAMILY'S OWN HISTORICAL DEFECT, VERBATIM.
#
# EFFECT: G-REST-d RED, and it reds through the arm's CONTROL discrimination — "THE DESTRUCTION IS AN
# UNLINK, NOT A DESTRUCTION" (bytes survive + path gone), which is the branch CONTRACT §7's design predicts
# for this mutation and not the main assertion. G-REST-a and G-REST-b are deliberately NOT red: they sweep
# with a filepath.Walk and a walk cannot observe an inode with no name. That asymmetry IS the finding
# (`24REST-P1`), reproduced here as a mutation rather than argued.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-rest-d-unlink: $f missing" >&2; exit 1; }

if ! grep -qF 'func ComputeHalf(dir string) cryptoshred.Half {' "$f"; then
    echo "mutant g-rest-d-unlink: ComputeHalf not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

# PRECONDITION, MEASURED ON THE CODE: the compute half's Destroy is the shred TODAY. If it is not, this
# mutant would be "mutating" a line that is already something else and the RED it produced would be about
# an unknown tree. The anchor is the Name that precedes it, which is unique to this half — StagingHalf's
# Destroy line is byte-identical and must not be touched.
if ! perl -0ne 'exit(index($_, "Name:    \"compute working plaintext\",\n\t\tDestroy: func() error { return ShredStagingDir(dir) },") >= 0 ? 0 : 1)' "$f"; then
    echo "mutant g-rest-d-unlink: the compute half's Destroy is not \`ShredStagingDir(dir)\` at the expected site — the mutant has ROTTED; re-author it against ComputeHalf's current destruction" >&2
    exit 1
fi

perl -0pi -e 's#Name:\s+"compute working plaintext",\n\t\tDestroy: func\(\) error \{ return ShredStagingDir\(dir\) \},#Name:    "compute working plaintext",\n\t\t// MUTANT g-rest-d-unlink: the half removes the NAME and leaves the bytes on the medium\n\t\tDestroy: func() error { return os.RemoveAll(dir) },#' "$f"

# --- THE SELF-CHECK, AGAINST CODE. -------------------------------------------------------------
# The marker is a comment, so it is evidence the substitution RAN and nothing more. What proves the
# MUTATION is the Destroy line itself, matched anchored at its own indentation.
grep -qF 'MUTANT g-rest-d-unlink' "$f" || { echo "mutant g-rest-d-unlink: marker not present after mutation" >&2; exit 1; }
if ! grep -qF '		Destroy: func() error { return os.RemoveAll(dir) },' "$f"; then
    echo "mutant g-rest-d-unlink: the mutated Destroy line is NOT in the file — the marker landed but the mutation did not" >&2
    exit 1
fi

# OVER-APPLY: the STAGING half's identical Destroy must survive untouched, or this mutant proves something
# wider than it claims (24STAGE-P5's shape: a guard that counts an idiom the tree has two of).
if ! grep -qF 'Name:    "provisioned staging corpus",' "$f"; then
    echo "mutant g-rest-d-unlink: the staging half was disturbed — over-applied" >&2; exit 1
fi
surviving="$(grep -c 'return ShredStagingDir(dir)' "$f" || true)"
if [ "${surviving}" != "1" ]; then
    echo "mutant g-rest-d-unlink: expected exactly ONE surviving ShredStagingDir Destroy (the staging half's), found ${surviving}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-rest-d-unlink: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-rest-d-unlink applied: the compute half unlinks the run root instead of shredding it"
