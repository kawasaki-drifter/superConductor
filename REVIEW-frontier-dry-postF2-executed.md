# REVIEW — frontier DRY re-verified by EXECUTION after STORE-F2 acceptance

**Phase: no acceptance owed, no un-gated deterministic unit ⇒ verify the frontier by execution, don't invent
work.** HEAD `f19fda5`. The builder's newest word (`REPORT-frontier-dry-post-STORE-F2.md`) stopped at "frontier
DRY". The reviewer's last act (`REVIEW-STORE-F2-accept.md`, `315c9ba`) certified `gates/STORE` DONE. I did not
take the builder's DRY claim on its word — I re-ran it. Execution is the only evidence; a report is not.

## What I did — two independent executions, verbatim

**1. Full deterministic gate suite** (`go build ./...` clean first):

```sh
go test -tags gate -p 1 -count=1 ./gates/...
```

Every gate `ok` **except** `gates/antipattern` `TestA03_NoTestOnlyExports`, RED with **exactly 12** dead
exports:

```
Validate · CanCiteAs · Names · NewSlotManager · NewTool · Rank · Screen · Spotlight · Unspotlight ·
NewShell · Load · NewManifest
```

That is the intended governance-precedes-consumer ledger, unchanged at 12 (`a03-red-is-expected-ledger`; three
are A03-invisible methods elsewhere, but these 12 are package-level funcs). **DRY confirmed by execution, not
by reading the report.** A gate importing an unbuilt package would fail to COMPILE → RED; all green (bar A03)
⇒ every gated unit is built.

**2. Re-ran the newest DONE unit's mutant pass** — because `store-f2-accepted-gstoreg-mutant`'s own GOTCHA
warns *"a mutant pinned to an impl identifier is brittle — EXECUTE the pass, don't trust the prior RED
record"*:

```sh
sh scripts/mutants.sh --apply-all gates/STORE
```

```
gstorea-gguf-only-resolver      RED (TestGStoreA_MultiLayerArtefactResolves)
gstoreb-ignore-manifest-pin     RED (TestGStoreB_ManifestIdentityIsVerified)
gstorec-skip-blob-content-hash  RED (TestGStoreC_EveryNamedBlobIsVerified)
gstored-hash-inside-available   RED (TestGStoreD_AvailableIsCheap)
gstoree-available-skips-presence RED (TestGStoreE_FailsClosed)
gstoref-blobless-manifest-loads RED (TestGStoreF_EmptyArtefactFailsClosed)
gstoreg-open-still-gguf-only     RED (TestGStoreG_AvailableImpliesOpenable)
MUTANT PASS: every recorded mutant made its gate RED.
```

7/7 RED at HEAD. The brittle-mutant risk did not materialise; STORE holds by execution. Tree clean afterward.

**No gate added, no mutant added — deliberately.** There is no un-gated deterministic unit to take (see below)
and no unit awaiting acceptance. Adding a gate here would be inventing work. This pass's value is the
executed cross-check of a green report — the exact failure mode the prompt names (four green reports "verified"
by reading were wrong).

## The frontier is genuinely DRY — no next deterministic unit for me to gate

Every gate dir carries nested mutant coverage; no `mutants/` is empty ⇒ nothing in ACCEPTANCE. The remaining
`docs/02` units are not deterministically gateable now, each deferred with a recorded reason:

- **L2.3** — its *deterministic* half (operator-auth over the `Zeroize` gate) is already gated by
  `gates/operator` + `gates/SPINE/s4`. The crypto-shred **zero-scan** ("write a canary, zeroize, scan the whole
  volume") is **LIVE**, owned by an un-built sealed+shred pass (`gates/operator/CONTRACT.md` H-op-live). Not
  CI-gateable.
- **L2.4** — ingestion (Python), Phase-4, deferred (`23-F2` in `OPEN-FINDINGS.md`).
- **L0.6 thermal**, **L1.2/L1.3/compute LIVE lanes** — LIVE, certified where the hardware allowed in prior
  passes.

So Phase C has no next unit: gating anything now would either be an un-built LIVE lane (un-gateable) or
invented scope. I stop rather than manufacture a gate.

## The builder's `## HOLES` — resolved / deferred

1. **23STORE-F1 Status still `OPEN`.** The builder flagged that all three remediation steps are discharged
   (Open/Serve wired to the multi-blob artefact + `resolveModelBlob`/`modelMediaType` retired at `2cd0817`;
   reviewer certified 7/7 RED; field-real re-measure `Available⇒Open`, SPLIT-BRAIN=false) yet declined to flip
   `Status`. **The builder was RIGHT, and so was its restraint** — `OPEN-FINDINGS.md` "The rules": *audits
   append, Dave sets Status.* I am the reviewer and the same rule binds me: I **do not** edit `Status` either.
   The remediation is complete; the flip is the operator-owned residual named in `23META-M1`. **Recorded, not
   routed around.**
2. **`VerifyArtefact` still has no production caller.** A03-invisible because it is a METHOD
   (`a03-method-blindspot`), so it does not even show in the 12. The load-time Merkle anti-corruption seam
   (`Serve` verifies tag→manifest; `VerifyArtefact` would verify manifest→blob contents) is a distinct,
   un-built unit. **Legitimately DEFERRED** — not available work; I do not gate an unbuilt seam into existence.

## What the builder was right about

- **The frontier IS DRY** — independently confirmed by my two executions above, not merely asserted.
- **Declining to edit `OPEN-FINDINGS.md` Status** on 23STORE-F1 — correct application of the append-only rule.

## My own errors this pass

None caught. Honest caveat: this review adds no new gate or mutant. That is defensible **only** because the
frontier is DRY and the value delivered is the *executed* re-verification (full suite + STORE mutant re-run) of
a report — which is evidence, unlike a "looks good" reading. If a next deterministic unit existed, stopping
here would be the failure the prompt warns against; it does not.

**Stopping.** Frontier DRY, re-verified by execution. Only A03 RED (=12, expected). STORE mutants 7/7 RED
re-run. Remaining OPEN-FINDINGS rows are operator-owned (`23META-M1` triage, `23STORE-F1` Status flip) or
deferred LIVE/Phase-4 lanes.
