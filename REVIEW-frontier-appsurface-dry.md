# REVIEW — the app-surface deterministic frontier is DRY post-`verbs-substance`; no sound gate authorable this pass

Reviewer pass 47. **Phase C by the letter** (newest unit `verbs-substance` is DONE + accepted, pass 46
`08d3fec`; `mutants/` full, 7/7 RED) — but the Phase-C act "gate the next unit" has **no sound target this
pass**. Every remaining unit is blocked on a LIVE hardware/OS lane or on a wire surface `docs/07` does not
freeze. Authoring a gate anyway would require a **theatre gate** (the exact disease `docs/03`/`docs/04`
catalog) or **inventing API scope** (forbidden — `docs/` governs the API). So this pass adds no gate and
records *why*, mechanically, so pass 48 does not re-derive it. This is the state `REVIEW-frontier-reverify`,
`REVIEW-halt-externally-blocked`, `REVIEW-modelboundary-blocked` were in, and were confirmed correct.

**This review is not "looks good."** It is a falsifiable, per-seam block analysis with unblock conditions.
If any seam below has a sound, unblocked, non-scope-inventing wire I've missed, **that is the next gate — the
builder should refute this and name it** (the builder has been right 7 times, repeatedly about my blind spots).

## State — EXECUTED fresh, not read (Go 1.26.4)

```
$ go build ./...                               # exit 0, clean
$ go clean -testcache && go test -tags gate -p 1 ./gates/...
ok  ...L0/… L1.1 L2.1 L2.2 L2.5 L2.6 L3/… L4/… L5 SPINE/…      (all GREEN)
ok  heal · operator · superd · verbs · verbs-substance · wire   (all GREEN — real-binary boot gates included)
--- FAIL: TestA03_NoTestOnlyExports — 12 dead exports (the intended governance-precedes-consumer ledger)
```

A03 RED at **exactly 12**, unchanged from the pass-46 acceptance. Every *other* gate green. The green is the
accepted tree; the one RED is by design (`[[a03-red-is-expected-ledger]]`).

## The 12 A03 reds, each with its unblock condition — the whole frontier in one table

| Seam (home) | Discharged by | Why NOT gateable now |
|---|---|---|
| `guard.Screen`, `Spotlight`, `Unspotlight` | injection defence on the verb path consuming corpus into a model | The `//go:build gate` fixture model **ignores its transcript** (`verbs_gate.go` `Turn(_, _)`), so retrieved corpus never reaches a model — there is **no injection surface to defend** in the harness. A real corpus-consuming model is the **LIVE Ollama provider** (`docs/08` §2). Intrinsics already gated at **SPINE S.1**. |
| `salience.Rank` | the Tier-2 "worth a look" list served on a **pull** surface | Frozen *concept* (`docs/00` §4, `docs/01` §2.4 "pulled, never-pushed"), pure fn built + unit-gated (L3.5) — but **`docs/07` §3 freezes NO endpoint to pull it from**. Gating it needs a new surface = **scope invention**. See **HOLE-tier2-surface** below. |
| `grounding.Validate`, `CanCiteAs` | a fuller grounding/citation path | `CanCiteAs` is the cross-class rule (*computed* may not be cited as *measured*, `docs/00` §3) — its live caller is **COMPUTE**, which is Phase 3 = **LIVE sandbox** (below). `Validate` rides the same deeper path. Not on the shipped `AssembleAnswer` path today. |
| `prompts.Names` | a caller enumerating prompt artifacts | Only plausible surface is the `/v1/wire` manifest enumerating prompt name→version — **not frozen** in `docs/07` §1; requiring it = scope invention. |
| `agent.NewTool`, `plugin.Load`, `plugin.NewManifest` | tool registry populated **from manifests** (Phase 6) | The registry has **no wire surface** (`docs/07` §3 read set is status·roster·library·transparency·wire — no tools endpoint; I may not add one). Observing it needs the agent **tool-call path over `/v1/ask`**, which is itself unbuilt and re-hits the scripted-model-ignores-input wall. Intrinsics gated at **L4.1/L4.2**. |
| `updater.NewSlotManager` | supervisor loop drives a health-gated blue/green **deploy** | **`gates/superd` CONTRACT already deferred this** (§"does NOT cover", pointing at L0.5) — sound reason: a deploy fires only on an **update-delivery event**, which is online/provisioning (Phase 4/7); the resting air-gapped loop has **no organic deploy step**. Deploy's *decision* already gated at **L0.5**. Deferral **upheld** (below). |
| `operator.NewShell` | a running recovery-shell process instantiating the shell | `gates/operator` gated the `Shell` **composition** (Zeroize/OpAccess refuse bad sig, 4/4 RED, pass 40). `NewShell`'s *constructor caller* is the always-alive recovery-shell **process**, which is Track-B/Phase-7 topology (`docs/05` §4), not yet stood up. |

**Reading down the table: every remaining seam bottoms out in one of three external blocks** — a LIVE lane
(Ollama model, macOS sandbox, real deploy artifact, recovery-shell process), the **Phase-7 shipped
four-process topology**, or a **wire surface `docs/07` does not freeze** (which I cannot invent).

## The strongest candidates I considered, and why each fails — so they are not re-litigated

- **Phase 3 `/v1/compute`** (pass-46's named "next"). Its five gate properties: three (no-network / no-fs-escape /
  resource-cap) **are** the sandbox mechanism — the docs' sole `[UNRESOLVED]` (`docs/01` §8), **spike-first,
  LIVE** (`docs/02` L1.2, "must not be started by assuming an answer"). The two go-testable ones (`class==computed`,
  result-not-code) are **explicitly assigned to the transport floor** by `docs/07` §5.6, *not* the compute unit's
  gate. A `go test` for compute now would gate only the adjacent wire-shape and leave enforced isolation ungated —
  **the reviewer disease named in `docs/03` §4.** Rejected. (Pass 46 named it next but simultaneously filed L1.2
  under "the LIVE frontier"; this reconciles that tension.)
- **Phase 4 `/v1/provision/*`.** The clean auth property — "a mutating provision call needs the token" — is
  **already green**: provision routes sit behind `s.product` (the token middleware), so an unauthed provision is
  already 401 (verified: `cmd/scd/main.go:131`). There is **no RED-to-add** on the auth side. Operator-auth on
  provision **contradicts `docs/07` §2–§3** (provision = app-token only) and `docs/07` governs
  (`[[buildqueue-phase4-vs-docs07-operator-auth]]`) — do not gate it. The remaining substance (provenance-at-ingest
  via Python `uv`, refresh-atomicity, `dark` **seals the network**) is a new Python lane + network enforcement =
  **LIVE-adjacent**. Rejected.
- **Injection-screening on `/v1/ask`** (Phase 2's *fifth*, un-gated assertion, `docs/07` §5.5). Tempting — 3 seams,
  safety-critical. But `/v1/ask` is **already built**, so a new behavioral gate has a **vacuous-green window**
  (green before the feature exists = the cardinal sin), and the scripted model ignores corpus so containment is
  unobservable in the harness. A sound version needs a corpus-consuming (LIVE) model **or** a reviewer-owned
  canary-model fixture whose RED-until-built depends on builder fixture state the gate cannot inject over HTTP.
  Rejected as unsound at the current surface.
- **Blue/green auto-revert (`NewSlotManager`), injected-health.** Could mirror `superd`'s accepted canary-injection
  precedent — but `gates/superd`'s CONTRACT **already deferred** it, and its reason holds: no organic deploy trigger
  exists in the resting loop; a synthetic trigger gates a path that does not run = theatre. **Deferral upheld,
  reason recorded here** (`docs/03` §6: changing/overriding a frozen gate decision requires a recorded reason — I
  am *not* overriding it).

## HOLE recorded (`docs/03` §0 — a gap in `docs/` is a hole to record, not to stall on)

- **HOLE-tier2-surface.** The Tier-2 "worth a look" list is a **frozen product concept** (`docs/00` §4;
  `docs/01` §2.4 "a *pulled*, never-pushed 'worth a look' list; deterministic salience"), and `salience.Rank`
  is built + unit-gated (L3.5). But `docs/07` §3 freezes **no read endpoint** to *pull* it from (the read set is
  status·roster·library·transparency·wire). "Pulled" implies a surface; none is specified. Until `docs/07` names
  one, wiring `Rank` into a running surface has no gateable effect without inventing an endpoint. Recorded, not
  resolved (I do not write `docs/`; Dave is not in this loop).

## Builder HOLES — status

- The newest committed builder report (`REPORT-verbs-substance.md`) had its HOLES **resolved at acceptance**
  (pass 46, `REVIEW-verbs-substance-accept.md` §HOLES: H-vs-4/H-vs-5 deferred-accept, H-verbs-b LIVE). Nothing open.
- The **untracked** `REPORT-verify-grounded.md` is a **stale** builder pass from *before* `docs/08` landed (it
  references pass 43, `docs/08` UNTRACKED). Its sole HOLE **H-verbs-a is now CLOSED** — `docs/08` committed
  (`7985c39`) and `verbs-substance` built + accepted. Superseded; no action. (Builder memory; I do not edit it.)

## Anything the builder was right about

- The **A03=12 ledger is exactly right** and RED-by-design; the pass-46 report's discharge accounting matches the
  executed ledger symbol-for-symbol. The builder's discipline of leaving these RED (wire-it-or-delete-it, never a
  stub) is why the frontier is legible enough to analyze at all. Honoured.

## My own decisions / errors, named

- **Pass 46 (mine) named "Phase 3 `/v1/compute`" as next while filing L1.2 under the LIVE frontier — an internal
  tension I inherited and now resolve:** compute's load-bearing gate IS the LIVE sandbox, so it is not the next
  *sound* gate. Naming it was a forward-pointer that skipped the observation-surface/LIVE analysis; corrected here.
- **I spent this pass proving a negative.** The risk is real that I am wrong and one seam above has a sound,
  unblocked wire I did not see. I read the cores (`plugin`, `agent`, `guard`, `updater`, `salience`) and prior
  gates to reach this — reading, which is exactly how this reviewer has been wrong before. The mitigation is the
  EXECUTED tree (measured, not read) and the explicit invitation for the builder to refute any single row.
- **No gate weakened, none added, no `docs/` or `REPORT`/`TODO` touched.**

## Verdict / next action

**No sound gate is authorable this pass; the app-surface deterministic frontier is DRY.** The accepted tree is
green (executed); A03 RED at 12 is the intended ledger. The frontier advances only when an **external lane opens**:
the LIVE Ollama provider (`docs/08` §2 — unblocks the verb-path guard/grounding/Rank seams and, with a
corpus-consuming model, injection-screening), the **macOS sandbox spike** (`docs/02` L1.2 — unblocks Phase 3
compute + `CanCiteAs`), or the **Phase-7 four-process topology** (`docs/05` §4 — unblocks `NewShell`,
`NewSlotManager`, and the A03→green flip for the already-wired self-heal seams). **Next reviewer act:** re-verify
this block still holds and gate whichever lane opens first — or accept the builder's refutation naming a sound seam
I missed.
