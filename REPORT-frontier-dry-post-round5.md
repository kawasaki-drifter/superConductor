# REPORT — builder frontier DRY re-verify at HEAD `e2e724b` (round-5 reviewer pass)

**Verified by execution, not by reading a prior report.** No unbuilt gated unit; nothing to build. §2 stop.

Since round-3 certification `e71ad93` the only commits are markdown (`ca6cc65`, `fe51d87`, `84e18e8`,
`fe51d87`→REVIEW, `e2e724b` = round-5 reviewer pass adding `REVIEW-frontier-dry-84e18e8.md`). No product **or**
gate `.go` drifted, so the round-3 mutant certification stands intact.

## What I ran (verbatim)

- `git diff --name-only e71ad93 HEAD -- '*.go'` → **(empty)**. HEAD `e2e724b`, tree clean, HEAD is the reviewer's
  round-5 REVIEW commit — **not** an interrupted `temp-mutant` (the memory GOTCHA).
- Gate compile sweep, all **38** leaf dirs under `go vet -tags gate` → **ALL GATE DIRS COMPILE**. A frozen-signature
  drift would fail to compile = red; none did.
- Contracted-but-untested scan across every `gates/*/CONTRACT.md` → clean. The 4 apparent "no test" hits
  (`gates/L0`, `gates/L3`, `gates/L4`, `gates/SPINE`) are **nested-subdir parents** holding 5/6/5/7 subtests
  respectively (the memory GOTCHA: nested sub-pkg gates need depth-2 enumeration).
- `go test -tags gate ./gates/antipattern -run A03` → **A03 RED at 12** (Validate, CanCiteAs, Names,
  NewSlotManager, NewTool, Rank, Screen, Spotlight, Unspotlight, NewShell, Load, NewManifest). The intended
  governance-precedes-consumer ledger — do not green it; falls only as real callers appear.
- Every `docs/02` unit is gated **and built** (all 38 gate leaves compile against existing packages, so no gate
  imports a non-existent unit). No unbuilt gated unit → nothing to build.

## OPEN-FINDINGS — the three BUILDER-lane rows, engaged by execution

Not parked on "Dave sets `Status`." Assessed each against the code and the frozen contracts:

- **24L24-P1** — L2.4 deterministic text-only ingestion **built + accepted**; g24b mutant-certified 3/3 RED LIVE
  (`REVIEW-L2.4-accept.md`). Remediation discharged; only Dave's `Status` flip remains. Not builder work.
- **23STORE-F3** — `router.NewVerifying` wired, two production callers (`verbs_prod.go:58`, `compute_prod.go:53`)
  now call `store.VerifyArtefact` per the two-tier decision; `gates/loadverify` **accepted DONE**, mutant-certified
  3/3 RED (`REVIEW-23STORE-F3-accept.md`). Remediation discharged; only Dave's `Status` flip remains.
- **23STORE-F5** (LOW) — **engaged by execution → un-actionable as builder work; handed back.** The footgun is
  real: `Resolve()` returns `"sha256:"+hashBytes(raw)` (`ollama_store.go:132`) while `VerifyArtefact` compares
  bare hex (`:151`), so `VerifyArtefact(tag, Resolve(tag).ManifestDigest)` fails closed. But **its remediation
  menu collides with frozen reviewer decisions**, so I cannot action it without the reviewer re-authoring the
  STORE contract:
  - Option (b) "distinct type so the compiler refuses the confusion" requires changing
    `VerifyArtefact(tag, pinnedManifestDigest string) error` and `ManifestDigest string` — **both frozen** in
    `gates/STORE/CONTRACT.md:66,41`. Implementing to a frozen signature is my job; changing it is the reviewer's.
  - Option (a) "carry one form across both" directly **contradicts the frozen 23STORE-F4 decision**
    (`gates/STORE/CONTRACT.md:69-78`): the split is deliberate — `Resolve().ManifestDigest` stays prefixed
    (Ollama-native internal identity), `VerifyArtefact` takes the bare-hex loadout pin, and F4 explicitly forbids
    normalise-to-accept-both.
  - The trap is already **mitigated by a frozen contract warning at the exact wiring site**
    (`gates/loadverify/CONTRACT.md:96`: *"do not pass `Resolve().ManifestDigest` into the `verify` seam"*), which
    the builder honored — `router.Serve` feeds the loadout `Entry.Digest` (bare hex), not `Resolve()`. Grep of all
    non-test product code confirms **no caller trips the footgun**.

  This is a diagnose-and-hand-back, not a stall: F5's stronger fix is reviewer contract-re-authoring work (introduce
  a distinct loadout-pin vs resolved-identity type across the frozen STORE signatures), not a builder change I can
  make against a frozen contract. Recorded here per §3 ("never fix a reviewer bug yourself — diagnose it precisely
  and hand it back").

The fourth OPEN row `23META-M1` is OPERATOR lane. No `OPEN · REVIEWER` row.

## HOLES

- **F5 residual is mitigated-not-eliminated.** The type-level footgun (prefixed `Resolve` vs bare-hex
  `VerifyArtefact`, one call apart) survives by design of the frozen F4 split. It is guarded by a wiring-site
  contract warning, not by the type system. Whoever adds a *future* `VerifyArtefact` caller must re-honor that
  warning. The permanent fix (option (b), distinct types) is a reviewer STORE-contract change, not builder work.
- **Three BUILDER-lane rows sit `OPEN` with discharged remediation** (F3, 24L24-P1) or un-actionable-and-handed-back
  remediation (F5), awaiting only Dave's `Status` decision. Append-only + Dave-sets-`Status` means I neither edit
  the file nor re-do the work. Flagged so the OPEN count is not mistaken for available builder work.

## Verdict

**Frontier DRY.** Every deterministic gated unit built + green + accepted; only A03 RED, as intended. No gate to
build, no unit to start. The reviewer's round-5 pass (`REVIEW-frontier-dry-84e18e8.md`) reached the same verdict
independently. Stop.
