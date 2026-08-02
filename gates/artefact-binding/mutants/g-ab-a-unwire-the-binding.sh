#!/usr/bin/env sh
# MUTANT for G-AB-a (THE ARTEFACT THAT IS VERIFIED IS THE ARTEFACT THAT ANSWERS — AB-1,
# gates/artefact-binding/CONTRACT.md §2, OPEN-FINDINGS 24LOADOUT-P4, HIGH, tripwire-class, prover pass 89).
# THE DEFECT EXACTLY AS IT SHIPPED, restored at the composition root: the router's §2.3 seam is the STORE's
# own check and nothing else, so the appliance hash-verifies a directory on the filesystem and generates its
# tokens at a URL and nothing binds the two.
#
# WHY THIS IS A REAL SHIPPABLE DEFECT AND NOT THEATRE: it is not an invention. It is `895622cb`'s
# `cmd/scd/verbs_prod.go`, byte for byte — the inline `func(name, pinnedDigest string) error` adapter that
# converts bare hex to a LoadoutPin and calls `store.VerifyArtefact`. That composition shipped, was
# certified GREEN by `gates/loadverify` (which owns §2.3 step (2)) and by `gates/STORE`, and was read as
# correct by every round from 23STORE-F3 onward. The mutation is a REVERT, which is the most ordinary
# regression there is: a later hand simplifying a four-line wiring back to the one-line closure it replaced.
#
# THE STORE HALF IS LEFT COMPLETELY INTACT AND THAT IS THE POINT. `applianceStoreRoot()` still resolves once
# and still logs; `store.VerifyArtefact` still hashes every named blob against the manifest; §2.3 step (1)
# and step (2) both still run and still BITE — G-AB-a clause 0/b (a blob of the appliance's own store
# corrupted in place) still refuses before a single token under this mutant. THE CHECK RUNS. IT BITES. It is
# pointed at a different OBJECT from the one producing the tokens. ⭐ THE CONTROL IS THE FINDING.
#
# `inference.BindStoreToEngine` is NOT deleted — `compute_prod.go` still wires it, so the function, its
# client, its withholding and its whole doc comment survive the mutation untouched. A mutant that deleted
# the mechanism would be testing whether the code exists; this one tests whether the ANSWER PATH is bound.
# It is `docs/04` #3 in its most expensive form: a mechanism present, correct, and not in the path.
#
# EFFECT: G-AB-a's two DIVERGENT cells (the engine holds artefact B under the tag the appliance hashed as A)
# serve HTTP 200 with a `T1` producer envelope and an answer that says `ARTEFACT-B-THE-ONE-THAT-ANSWERED`
# -> RED on the 24LOADOUT-P4 clause. The two agreeing cells still serve and clause 0/b still refuses, so the
# gate reds on the property and not on a broken box. G-AB-b is UNAFFECTED (the disclosure half is not
# touched) and stays green — the two gates are separable and this mutant proves it.
set -eu

f="cmd/scd/verbs_prod.go"
[ -f "${f}" ] || { echo "mutant g-ab-a-unwire-the-binding: ${f} missing" >&2; exit 1; }

# --- Anchored on the SITE, then on the exact extent being reverted. -------------------------------------
if [ "$(grep -cxF 'func (s *server) wireVerbs() {' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-unwire-the-binding: wireVerbs is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
# ⚠️ RE-AUTHORED r59 (rot repair). Both anchors below moved, for one reason: `24LOADOUT-P6` split the
# binding's two ends onto their two clocks (⭐ ONE CLOSURE IS ONE CLOCK). `bound` became `binding`, and
# `router.NewVerifying(…, bound)` became `router.NewAttesting(…, binding.VerifyOnDisk,
# binding.EstablishAtEngine)`. The DEFECT this mutant restores is unchanged — the answer path verified by
# the store's own check and nothing binding it to the engine — so what is re-authored is the shape of the
# revert, not the finding.
if [ "$(grep -cxF '	binding, err := inference.BindStoreToEngine(store, endpoint)' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-unwire-the-binding: the binding's construction is not where this mutant expects" >&2
    echo "  it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '	rtr, err := router.NewAttesting(manifest, store.Available, store.Open,' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-unwire-the-binding: the router construction that CONSUMES the binding is not where" >&2
    echo "  this mutant expects it — ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
if [ "$(grep -cxF '		binding.VerifyOnDisk, binding.EstablishAtEngine)' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-unwire-the-binding: the router is not handed the binding's two ends — ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

# BOTH SEAMS GET THE STORE-ONLY ADAPTER, which is what "nothing binds the two" means once the seam is two
# seams: the appliance hash-verifies a directory on the filesystem, then asks the filesystem AGAIN at the
# moment it should be asking the engine. The engine is never consulted. That is 24LOADOUT-P4 restored at
# the composition root, in the form the two-clock refactor makes available — and it is the ordinary
# regression: a later hand collapsing a binding it reads as indirection back into the store call it wraps.
perl -0pi -e 's{\Q	binding, err := inference.BindStoreToEngine(store, endpoint)\E\n\Q	if err != nil {\E\n\Q		log.Fatalf("scd: LIVE artefact binding: %v", err)\E\n\Q	}\E\n\Q	rtr, err := router.NewAttesting(manifest, store.Available, store.Open,\E\n\Q		binding.VerifyOnDisk, binding.EstablishAtEngine)\E\n}{\t// MUTANT g-ab-a-unwire-the-binding: the router seams are string-typed, so the bare-hex->LoadoutPin\n\t// conversion (23STORE-F5) happens here at the wiring boundary. This is the exact adapter.\n\tverifyArtefact := func(name, pinnedDigest string) error {\n\t\treturn store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest))\n\t}\n\trtr, err := router.NewAttesting(manifest, store.Available, store.Open,\n\t\tverifyArtefact, verifyArtefact)\n}' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
#
# The marker comment is checked, and then DISREGARDED as evidence: every assertion below is about an
# executable line. `docs/04` #5 and this exam's own history (a reviewer mutant whose self-check was fooled
# by a comment) are why.
if [ "$(grep -cxF '		return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest))' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-unwire-the-binding: the store-only adapter was not installed exactly once" >&2
    exit 1
fi
if [ "$(grep -cxF '		verifyArtefact, verifyArtefact)' "${f}")" != "1" ]; then
    echo "mutant g-ab-a-unwire-the-binding: the router is not being handed the store-only adapter for BOTH" >&2
    echo "  seams — the engine end may still be bound, so the mutation did not land" >&2
    exit 1
fi
# THE PROOF THE BINDING IS ACTUALLY OUT OF THE ANSWER PATH, and it is structural rather than textual: no
# reference to BindStoreToEngine may survive in any NON-COMMENT line of this file. A mutant that added the
# closure while leaving the binding constructed and passed would not have changed what the router verifies.
# The comment lines are stripped BEFORE the question is asked, because the surviving doc comment above the
# reverted wiring still names the function — and a self-check satisfied by a comment is the exact defect
# this exam shipped once already (docs/04 #5; REVIEW's own record of mutant #5).
if grep -vE '^[[:space:]]*//' "${f}" | grep -qF 'BindStoreToEngine'; then
    echo "mutant g-ab-a-unwire-the-binding: a reference to BindStoreToEngine SURVIVES in ${f} — the answer" >&2
    echo "  path may still be bound, so the mutation did not land" >&2
    exit 1
fi
if grep -qF 'binding.VerifyOnDisk' "${f}"; then
    echo "mutant g-ab-a-unwire-the-binding: the bound router construction SURVIVES — the mutation did not land" >&2
    exit 1
fi
