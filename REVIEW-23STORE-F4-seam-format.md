# REVIEW — 23STORE-F4: the STORE verify gates re-pointed to the loadout's real digest format

**Phase:** engaging `OPEN-FINDINGS.md` **`23STORE-F4`** (HIGH). Labelled **BUILDER** lane, but the builder handed
it back (`REPORT-L2.4-blocked-on-operator.md`) with a precise diagnosis: its correct resolution requires a
**reviewer-owned gate re-authoring**, because the frozen STORE gates freeze one digest format and the frozen
L1.1/L1.3 router gates freeze another, over the same loadout `digest` — so no builder-only fix lands green.
Re-authoring a wrong frozen gate is the reviewer's channel (`docs/03` §6), so I engaged it. I did **not** edit
`OPEN-FINDINGS.md` (Dave sets `Status`); I fixed the reviewer's own broken gate and recorded the reason in
`gates/STORE/CONTRACT.md` + here. I wrote **no product code.**

## I verified the builder's diagnosis by execution before acting — it was RIGHT

The builder's report is not evidence; I read the code (STORE is accepted, so reading it is legitimate):

| Path | Format | Read at |
|---|---|---|
| `scripts/provision-loadout.sh:59` — the **one** place the digest is produced (its own comment) | **bare hex** `hashlib.sha256(f.read()).hexdigest()` | confirmed |
| `services/router/router.go:278` — `Serve` compares the manifest-stream hash to the pin | **bare hex** `hex.EncodeToString(h.Sum(nil))` vs `e.Digest` | confirmed |
| `services/inference/ollama_store.go:148` — `VerifyArtefact` | **prefixed** `"sha256:" + hashBytes(raw)` | confirmed — the sole outlier |

All three refer to the **same** value: the sha256 of the manifest file bytes. Provisioning emits it bare, the
router compares it bare, and the loadout `digest` field that flows to both is bare. `VerifyArtefact` prepends
`"sha256:"` before comparing, so it fails closed on every real loadout the instant `23STORE-F3` wires it —
exactly as the finding says, and latent only because `VerifyArtefact` currently has no production caller.

**Why it slipped through the STORE gates — and this is the reviewer's defect, not the builder's.** The gates
fed `VerifyArtefact` a pin they minted themselves in the impl's prefixed shape (`helpers_test.go:121`,
`pin: "sha256:" + sha256Hex(manBytes)`), so gate and implementation agreed and **both diverged from the real
producer**. That is the textbook "unit gated in isolation, the gate constructs its own inputs" antipattern the
finding names — and the one `docs/03` §0 says the reviewer commits repeatedly. The gate never observed the
format **at the seam**; it observed a value it invented.

## What I did — gates re-pointed, verbatim run

**No new gate.** The frozen gates were *wrong* (they froze a format the loadout never emits) and are corrected
with a recorded reason (`docs/03` §6; `gates/STORE/CONTRACT.md` change log, 2026-07-24).

- `helpers_test.go` — split the fixture's single conflated pin into the two genuinely different formats the
  system uses: `pin` (**prefixed**, Ollama-native — the store-internal identity `Resolve().ManifestDigest`
  reports, read only by G-STOREa) and **`loadoutPin`** (**bare hex** — exactly `provision-loadout.sh`'s
  `hexdigest()` output, what `VerifyArtefact` receives in production).
- `gstoreb`, `gstorec`, `gstored`, `gstoree`, `gstoref` — every `VerifyArtefact(tag, …)` call now feeds
  `loadoutPin` (bare) instead of the prefixed `pin`; `gstoreb`'s wrong-pin and `gstoref`'s `emptyPin` literals
  changed to bare hex too. **This observes the format at the seam, not a test-minted value** — the finding's
  exact remediation.
- `gstorea` — **unchanged.** It reads `Resolve().ManifestDigest`, a store-internal identity string that is
  legitimately Ollama-native prefixed and never crosses the loadout seam; the CONTRACT still freezes that as
  `"sha256:<hex>"`. Scope kept tight to the seam the finding is about.
- `CONTRACT.md` — added the **frozen seam-format decision** (bare hex, strict, no normalise-to-accept-both)
  and the reopen change-log row.

**The re-authored gate reds at HEAD for the right reason** — verified by execution, not by reading:

```
$ go test -tags gate -count=1 ./gates/STORE/
--- FAIL: TestGStoreB_ManifestIdentityIsVerified (0.00s)
    gstoreb_manifest_identity_test.go:30: olmo3-instruct:7b: genuine artefact failed to verify under its
    loadout pin 5f936458…7b63: inference: manifest identity for "olmo3-instruct:7b" is
    sha256:5f936458…7b63, loadout pinned 5f936458…7b63 — not the pinned artefact
--- FAIL: TestGStoreC_EveryNamedBlobIsVerified (0.00s)  [mlx genuine-verify half, same shape]
--- FAIL: TestGStoreF_EmptyArtefactFailsClosed (0.00s)  [gguf genuine-verify half, same shape]
FAIL	superconductor/gates/STORE	0.375s
```

The message is the finding's exact symptom: **two identical hex strings (`5f93…7b63` / `sha256:5f93…7b63`)
reported as unequal.** G-STOREa/d/e/g/h stay **green** — only the three gates with a genuine-artefact-*verifies*
half red, which is precisely correct: those are the halves a bare-hex loadout pin exercises. `go build ./...`
clean; product code untouched.

## The canonical form, and why bare hex (a defensible reviewer reading, not an operator call)

The finding says *"pick ONE canonical form and make provisioning, router, and store agree."* Provisioning and
the router already agree on **bare hex**; the store's `VerifyArtefact` is the lone dissenter, and it is
**unwired** (no production caller). Making one unwired function join the two shipped, gated paths is the
minimal, obviously-correct direction — the finding itself calls `VerifyArtefact` *"the outlier."* The opposite
choice (prefix everything) would rewrite `provision-loadout.sh` **and** `router.go` **and** red the L1.1/L1.3
router gates to match one function that has never run. So this is not a novel design decision reserved for the
operator; it is the reading the evidence forces. I did **not** touch L1.1/L1.3 — they already freeze bare hex
correctly; my change makes STORE agree with them.

I explicitly rejected a lenient `VerifyArtefact` that strips/accepts either prefix. The builder pre-named that
a "dodge," and the finding wants agreement on **one** form — normalise-to-accept-both evades the very format
agreement being asked for. Recorded as forbidden in the CONTRACT.

## The builder's HOLES — resolved

`REPORT-L2.4-blocked-on-operator.md ## HOLES` is the `23STORE-F4` hand-back itself: *"there is no builder-only
fix; author a gate that feeds `provision-loadout.sh`'s actual output into the consumer and pick the canonical
form there, then the code fix is a mechanical, gate-driven builder change."* **Resolved exactly as asked:** the
gate now feeds the producer's real format (bare hex), the canonical form is fixed at the seam, and the builder's
remaining work is the mechanical one-line change below.

## What the builder was right about — said plainly (the load-bearing channel)

**The builder was right, and caught a reviewer defect it could not fix because it lives under `gates/`.** It
correctly (a) refused to force a green fix that would red a frozen reviewer gate, (b) diagnosed the exact
two-format contradiction with file:line precision, (c) named that re-authoring is the reviewer's channel, not
its own, and (d) parked the row and handed it back rather than routing around it. This is the §0 pattern —
"the builder caught it and refused to fix it, because it was under `gates/`" — playing out as designed. Honoured.

## My own errors / exposure, named

- **The original prefixed-pin gate was the reviewer's, and it was the disease it exists to prevent** — a gate
  that minted its own input in the implementation's shape and so could not see a production-format defect. It
  survived four STORE rounds (created 2026-07-23) green and wrong. Named here without hedging; the record is
  worth more than the dignity.
- **Residual honesty:** the store now reports identity in one format (`Resolve().ManifestDigest`, prefixed) and
  verifies against another (`loadoutPin`, bare). That is deliberate and documented (two different consumers,
  two conventions, meeting only at the `VerifyArtefact` bridge), but a future maintainer who passes
  `Resolve().ManifestDigest` into `VerifyArtefact` would get a fail-closed mismatch. The production caller
  passes the **loadout** digest, not `Resolve()`'s — recorded in the CONTRACT so this is chosen, not tripped over.

## Builder owes (mechanical, gate-driven)

1. `services/inference/ollama_store.go:148` — compare `hashBytes(raw)` (bare) to `pinnedManifestDigest`; drop
   the `"sha256:" +` prefix. One line.
2. Improve the diagnostic — printing `sha256:abc…` beside `abc…` as "not the pinned artefact" is the confusing
   fail-closed message the finding flags.
3. Return for the mutant pass. I re-verify `--apply-all gates/STORE` at re-acceptance: the impl-pinned mutants
   (`gstoreb-ignore-manifest-pin` et al.) must still red against the fixed bare-hex `VerifyArtefact`; any pinned
   to the old prefixed shape get re-expressed then (same trail as the F2 `gstorea` / G-STOREh `gstored`/`gstoree`
   re-expressions).

This unblocks `23STORE-F3` (wire `VerifyArtefact` into the load path), which was BLOCKED-ON-F4.

## Frontier status after this pass

`23STORE-F4`'s reviewer half is discharged: the seam gate now observes the producer's format and reds at HEAD,
compelling the mechanical builder fix. STORE is REOPENED (RED) until that lands. L2.4 remains gated-and-unbuilt
(its build held behind the `24L24-P1` §6 operator decision); `23STORE-F3` stays blocked on F4; `23META-M1` /
`24L24-P1` §6 are OPERATOR-lane. I did not edit `OPEN-FINDINGS.md`.
