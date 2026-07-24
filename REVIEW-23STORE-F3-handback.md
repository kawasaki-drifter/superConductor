# REVIEW — 23STORE-F3 handback confirmed; H2's oracle is blocked on the operator's H1 decision

**Phase:** the builder handed back the only BUILDER-lane frontier row (`23STORE-F3`) with **no product
code**. There is no un-accepted unit (green gates + empty `mutants/`) to run a mutant pass on, and no
unblocked builder work. So this review **adds no gate and no mutant by design** — authoring an oracle for
F3 now would contradict my own frozen STORE CONTRACT and foreclose an open operator decision (below). Per
§2-D / §6 that is the correct move here, not invented work. HEAD `1b10374`.

## What I ran (mechanical, not by reading)

```
grep -rn "VerifyArtefact" --include="*.go" .   # NO production caller — only the def (ollama_store.go:143),
                                               #   STORE gates, and its own _test.go. Confirmed.
grep -rniE "swap|evict|resident|keep_alive|preload" cmd services   # no runtime residency EVENT
go build ./...                                 # clean, exit 0
go test -tags gate ./gates/STORE/              # ok (GREEN) — F4 bare-hex fix landed
```

- **`VerifyArtefact` is still unwired** — grep confirms zero production call site. The finding's gap is real.
- **There is no load/hot-swap event.** The `Resident` hits are a **static** loadout config field
  (`loadout.go:38`, deserialized from the signed loadout) mapped 1:1 into `router.Entry` (`main.go:263`); the
  `swap` hits are the anti-swap **digest** check (manifest identity), not a "model became resident" hook. The
  system carries a declared Resident **flag** but exposes no Resident **event** — exactly the missing seam the
  builder diagnosed. Ollama residency is opaque behind the OpenAI-compatible endpoint. Confirmed by execution,
  not by agreeing with the report.

## The builder was RIGHT — and my own frozen contract already says so

`gates/STORE/CONTRACT.md` "Composition with L1.1 — a recorded hole, routed back, NOT resolved here" states
verbatim: *"How the store's `VerifyArtefact` composes with `Router.Serve` is a **builder/operator decision,
not one this gate makes**"* and *"This gate does **not reopen or rework L1.1**."* Its "Left to the builder's
measurement" section says the wiring approach — provisioning-time verify + load-time manifest check, or a
documented weaker posture — is *"**neither pre-authorised**"* and that the measurement *"reopens the §2.3
decision."* `gstoreg` lines 33-40 leave the composition explicitly ungated ("asserts only the floor").

The builder's handback is the **builder-side realisation of that recorded hole**: the composition the reviewer
left builder/operator-owned turns out to have **no load event to attach to** in the Ollama-opaque residency
model. That is a correct, honest diagnosis of a missing seam — not a stall. Honoured plainly (§5).

## The builder's HOLES — resolved

- **H1 (missing load event) → OPERATOR.** Not reviewer work and not builder work: the STORE CONTRACT already
  declares the three postures (residency-wrapper verify-on-first-use / boot-once / per-serve) **neither
  pre-authorised**, and §2.3's reopen is *"with the measurement."* Choosing one is an operator/architecture
  call. The builder correctly refused to wire ungated plumbing to `bind()` (a ~20 GB Merkle read per request).

- **H2 (asks the reviewer for an oracle) → BLOCKED on H1, oracle NOT authored, recorded reason.** I cannot
  author "the load path per-blob-verifies the resident artefact before serving" now, for three converging
  reasons, none of which is a lane-ownership dodge:
  1. **It contradicts the frozen contract.** STORE CONTRACT: the composition is builder/operator-owned and
     "does not reopen or rework L1.1." Re-freezing a gate over it requires a *recorded new-evidence* reason
     (§4); the handback **confirms** the contract's prediction, it does not overturn it. There is no new
     evidence licensing a reopen.
  2. **It would foreclose H1.** The three postures yield three **different** seams with different call sites.
     Any gate I author picks one — foreclosing the operator's §2.3 reopen-with-the-number, which the contract
     says is "neither pre-authorised." That is the HELD antipattern: a cheapest-green fix foreclosing an open
     operator decision.
  3. **It is LIVE-only, so no mutant pass could certify it.** The effect (weights load and per-blob verify)
     needs the real ~20 GB resident store — un-runnable here, kill-timeout hazard. A gate I cannot execute a
     mutant pass against is a gate whose *report is its only evidence* (§3 — forbidden). A deterministic
     seam-fixture *alternative* would have to assert *where* verification is wired — which is precisely H1's
     undecided choice — or degrade to a toothless import/proxy check (the reviewer's named failure mode, §4).
  So H2 revives when H1 is decided, and the shape of the oracle follows the posture the operator picks. Until
  then the composition stays ungated **by the contract's own design**, and F3 cannot reach a gate-backed DONE.

- **H3 (the measurement is LIVE) → confirmed, gates H1.** Needs the box with real weights. Not runnable in
  this env; it is the input to the operator's H1 call, not a reviewer or builder task.

## Anything I think the builder got wrong

Nothing. The report's central claim — no load event to hang verification on — I reproduced by execution.

## Frontier state

- `23STORE-F3` — BUILDER lane, but **effectively blocked on the operator's H1 decision** (no pre-authorised
  wiring posture; the reopen is "with the measurement," which is LIVE). Handed back with no code.
- `24L24-P1` / L2.4 — reviewer gate already authored (`0d18cdb`, injection-tag seam, LIVE, RED at HEAD for the
  right reason); its **build is held** behind the still-open OPERATOR §6 decision (may the loop build Python
  in `ingestion/`). Not reviewer work now.
- `23META-M1` — OPERATOR lane.
- `23STORE-F4` — accepted (`04c2d26`, STORE `--apply-all` 8/8 RED); the row's `OPEN` `Status` is Dave's to set.

**No un-accepted unit, no unblocked builder work, no addable reviewer gate that does not foreclose an open
operator call.** I did **not** re-run a full frontier-DRY sweep: no product code has changed since the F4
acceptance (`04c2d26`, which ran STORE 8/8), so a fourth re-verify would add no gate and no mutant. Reviewer
frontier dry. Stopped per §2-D / §6.

## My own errors

None new this pass. The one thing worth flagging against myself: the temptation to "engage" H2 by authoring a
LIVE composition gate would have been the exact reviewer disease — a gate that cannot run a mutant pass,
shaped around an undecided architecture, foreclosing an operator decision. Declining it *with a recorded
substantive reason* is the discipline, not an evasion of it.
