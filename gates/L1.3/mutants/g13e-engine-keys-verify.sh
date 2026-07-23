#!/usr/bin/env sh
# MUTANT (G1.3e) — make the ENGINE a control over verification, spelled as a `switch` (OPEN-FINDINGS 23-F1).
#
# The shippable defect this reproduces: someone "optimises" the trusted runtime — "the MLX engine
# already attests its own tensors, so our redundant hash is wasteful for mlx" — and skips router.Serve's
# §2.3 digest check for engine=="mlx". To do it they must first RE-PLUMB engine into router.Entry (which
# gates/L1.3/CONTRACT.md forbids precisely because it makes this possible) and then branch on it.
#
# It is spelled as a `switch e.Engine { case "mlx": ... }` — NO `==`/`!=` — so the G1.3d source-text
# regex (\bengine\b\s*(==|!=)) stays BLIND and GREEN, and G1.3b (which drives the gguf-labelled model)
# stays GREEN. ONLY the effect gate G1.3e (mlx-labelled swap must still be refused) observes it and reds
# — which is the entire point of the finding: an effect gate is immune to how the defect is spelled.
#
# Touches TRACKED product files (services/router/router.go, services/inference/loadout.go), so a
# git-checkout restore reverts it. Verifies each edit landed against CODE, never a comment.
set -eu

python3 - <<'PY'
import io, sys

def patch(path, anchor, insert, label):
    with io.open(path, encoding="utf-8") as f:
        src = f.read()
    if anchor not in src:
        sys.exit("g13e mutant: anchor for %s not found in %s" % (label, path))
    if src.count(anchor) != 1:
        sys.exit("g13e mutant: anchor for %s is not unique in %s" % (label, path))
    with io.open(path, "w", encoding="utf-8") as f:
        f.write(src.replace(anchor, insert, 1))

# 1) Re-plumb: add an Engine field to router.Entry (the CONTRACT-forbidden reopening of L1.1).
patch(
    "services/router/router.go",
    "\tDigest     string // sha256 of the blob. REQUIRED.",
    "\tDigest     string // sha256 of the blob. REQUIRED.\n\tEngine     string // MUTANT g13e: engine re-plumbed into the router (CONTRACT forbids this)",
    "Entry.Engine field",
)

# 2) Carry the engine from the loadout into the router.Entry LoadManifest builds.
patch(
    "services/inference/loadout.go",
    "\t\t\tDigest:        e.Digest,",
    "\t\t\tDigest:        e.Digest,\n\t\t\tEngine:        e.Engine, // MUTANT g13e",
    "LoadManifest Engine carry",
)

# 3) Skip the digest check for engine=="mlx", spelled as a switch (no ==, so the regex is blind).
patch(
    "services/router/router.go",
    "\trc, err := r.open(e.Name)",
    "\tswitch e.Engine { // MUTANT g13e: the MLX runtime self-attests, skip our hash\n\tcase \"mlx\":\n\t\treturn Session{Model: e}, nil\n\t}\n\n\trc, err := r.open(e.Name)",
    "Serve engine skip",
)
PY

ok=1
grep -q 'Engine     string // MUTANT g13e' services/router/router.go || { echo "g13e: Entry.Engine field not injected" >&2; ok=0; }
grep -q 'Engine:        e.Engine, // MUTANT g13e' services/inference/loadout.go || { echo "g13e: LoadManifest carry not injected" >&2; ok=0; }
grep -q 'case "mlx":' services/router/router.go || { echo "g13e: Serve mlx skip not injected" >&2; ok=0; }
if [ "${ok}" -ne 1 ]; then
    echo "g13e: mutation did not fully apply" >&2
    exit 1
fi
exit 0
