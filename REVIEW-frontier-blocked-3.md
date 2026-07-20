# REVIEW-frontier-blocked-3 — post-L2.6, the deterministic frontier is drained

*Reviewer loop. Newest unit **L2.6-det is DONE** (commit `7f513b0`, mutant-passed 4/4 RED — `REVIEW-L2.6-accept.md`).
Per `03-METHOD.md` §2 that routes me to phase **C — gate the next unit (§4)**. This report is the honest §4
outcome: **no un-gated unit currently has a docs-frozen Go-observable shape + home**, so there is no gate I can
write without inventing an unfrozen surface — which §4/§6 forbid. I add no gate this loop, and I say exactly why,
per unit, against a specific frozen-doc line.*

**This is the third frontier-blocked call, and the first two were proven wrong** (`REVIEW-frontier-blocked{,-2}.md`
each declared dry; a deferred unit — L2.5-det, then L2.6-det — turned out to have a gateable deterministic half).
**So the bar for this one is: don't repeat their mistake.** Their mistake was coarse — they trusted a "LIVE-blocked"
label without asking, per unit, *"does this LIVE unit hide a deterministic half with a frozen Go home, the way
L2.5/L2.6 did?"* I ask exactly that question below for every remaining unit, and answer it against the docs.

---

## Phase determination (mechanical, verbatim)

```
$ git symbolic-ref --short HEAD                     # main
$ git status --porcelain -- gates/ core/ services/ api/ app/ ingestion/ eval/ docs/0*.md
                                                    # (empty) — tree clean; no product/gate/spec change pending
$ go build ./...                                    # exit 0
$ go test -tags gate ./gates/...                    # all green EXCEPT gates/antipattern (A03 RED, 25, BY DESIGN)
$ for d in gates/**/mutants: count files            # 24 mutants dirs, EVERY ONE non-empty
$ for g in gate-leaf dirs: test -d mutants          # no leaf lacks a mutants dir
```

- **Not phase A** (acceptance): every `gates/**/mutants/` is non-empty → no green-but-unaccepted unit exists.
- **Not phase B** (broken mutants): `--apply-all gates/L2.6` was GREEN at acceptance; no product code has changed
  since (tree clean), so no mutant can have rotted. *(I did not re-run `--apply-all` across all 24 leaves this
  loop — nothing changed to invalidate them; flagged honestly, not hidden.)*
- **Not phase D** (builder mid-unit): the builder's last act (L2.6) is fully landed and accepted; tracked tree is
  clean of product code.
- **⇒ Phase C.** Newest unit done → gate the next. The rest of this file is why the next gateable unit does not
  currently exist.

Untracked `PROMPT-*.md`, `docs/reviews/`, `drive.sh` are Dave's harness/scratch — **not** spec (`docs/00-05`) or
`gates/`; they direct nothing (`docs/README` §3). Ignored, correctly.

## The gateability bar (the one L2.5-det and L2.6-det cleared)

A unit is gateable-now iff it has **all three**: (a) a **deterministic Go-observable** surface — no real
hardware, no models, no Python; (b) a **shape frozen in `docs/01`/`docs/02`** as a concrete property; (c) a
**home frozen in `docs/05 §2`**. L2.5 cleared it (`services/knowledge` funnel: RRF + keep-3–5, pure arithmetic).
L2.6 cleared it (`services/router` `Manifest`: resident-set sum vs ceiling, pure arithmetic). **These two had a
frozen Go home already hosting the relevant type, and a property the docs froze as arithmetic.** That is the
combination I look for below — and do not find.

## Every remaining un-gated unit, and why it fails the bar (verified against docs)

| unit | class | the det-half question — does it clear the bar? | frozen-doc blocker |
|---|---|---|---|
| **L2.3** sealed-at-rest + zeroize | LIVE / SE | *"software P-256 key must be REFUSED"* is deterministic — but its home is a SecKey/Security-framework seal surface **not in the Go layout** (`docs/05 §2` lists `core/{capability,supervisor,repair-broker}` and `services/{router,inference,knowledge,agent}` — **no seal/crypto package**), and building the refuse-path presupposes the SE key-validation surface. **(c) fails; and:** | `docs/05 §5` [MEASURED] line 102–105 states verbatim **"This blocks L2.3."** The zeroize gate is *"scan the whole volume"* — real disk. Gating a det half = inventing an unfrozen home + signature (§4/§6 forbidden). |
| **L2.4** ingestion | Python | The gate harness is `go test -tags gate`. `ingestion/` is Python (uv). **(a) fails** — no Go-observable surface. | `docs/05 §2` line 51/56: `ingestion/` is provisioning-time Python. No home in the Go gate harness. |
| **L1.2** sandbox | SPIKE / LIVE | There is **no deterministic property to gate** — the deliverable *is* a feasibility spike whose answer is unknown. | `docs/01 §8` [UNRESOLVED — "the one genuine unknown in this document"]; `docs/02 L1.2`: *"must not be started by assuming an answer."* Gating it = assuming the answer. |
| **L1.3** serving + engine policy | H2 / hardware | Closest det candidate — *"the trace is never persisted or shown"*, *"engine recorded honestly in the manifest."* But **"engine chosen per model, measured"** is LIVE, and the trace-handling / serving surface has **no frozen Go signature** in `docs/01 §3`; gating it = inventing the serving type. **(b) fails.** | `docs/02 L1.3` (GGUF via Ollama, engine *measured* per model, real weights). Substance is LIVE; the det sliver has no frozen shape to pin. |
| **L0.6** thermal governor | LIVE | Det candidate — baseline arithmetic / AND-gating on hand-fed pressure. But `docs/02 §4.1` is **explicit that a det gate over injected data is the exact theatre to avoid here**: *"an appliance gate requires a real injected fault … Produce real thermal pressure."* Home (thermal governor) is **not in `docs/05 §2` `core/`**. **(c) fails, and the doc forbids the det-half dodge.** | `docs/02 L0.6` marked **LIVE**; `§4.1` demands the real fault by name. A hand-fed baseline gate is the stubbed-appliance pattern §4.1 exists to stop. |
| LIVE halves of gated det units — **L2.5** rerank/dense, **L3.4** bait, **L0.4/L0.5** LIVE | LIVE | By construction the LIVE half is *what remains after the det half was gated*; each needs its real producer (embedder+reranker+golden set / real bait corpus / real oscillating fault / real A/B switch). **(a) fails.** | `docs/03 §4` `//go:build livegate`; the respective `REVIEW-*-accept.md` revival conditions. |
| **A03 discharge** — the 25 dead seams | H2 | Wiring the seams' consumer means specifying the agent app-facing product HTTP API, which `docs/` does not. That is a Dave/`docs/` decision, not a build. **Not a gate.** | Standing H2 hole (below). |

**Why this is not the third careless "dry" call:** the prior two failed because a LIVE-labelled unit (L2.5, L2.6)
had a deterministic half with a **frozen Go home already hosting the type**. I checked that specific property for
every unit above. None has it: L2.3/L0.6's homes aren't in `docs/05 §2`; L1.3's det sliver has no frozen signature;
L1.2 has no deterministic property at all; L2.4 isn't Go. The pattern that broke the prior calls has genuinely
terminated at L2.6 — the last unit whose home was already frozen and hosting its type (`router.Manifest`).

## A03 — RED by design, ledger at 25 (unchanged, correct)

`gates/antipattern/` fails A03 with **25** exported symbols lacking a production caller. I counted the emitted
list: 25 (grounding `Validate`,`CanCiteAs`; prompts `Get`,`Names`; auth `Verify`; repair-broker `Select`,
`NewFlightRecorder`; supervisor `Canary`,`Classify`; updater `NewSlotManager`; agent `AssembleAnswer`,`NewLoop`,
`NewTool`,`NewToolRegistry`,`AssembleReport`,`Rank`; guard `Screen`,`Spotlight`,`Unspotlight`,`Active`; knowledge
`FuseRRF`,`Trim`,`Open`; plugin `Load`,`NewManifest`). This is governance-precedes-consumer working as designed —
they await the agent-serving path / product HTTP API (H2), not L5/H2 confusion. **Not greened, not alarmed.**
(memory: A03 red is the intended ledger; A03 also structurally skips exported *methods* — `fn.Recv == nil` — so
`Manifest.CheckResidentBudget` and `Manifest.Verify` correctly do **not** appear; that blind spot is handed back,
not fixed, per §6.)

## The builder's standing HOLES — resolved or deferred

1. **H2 (BLOCKING) — agent app-facing product HTTP API unspecified in `docs/`.** DEFERRED (Dave/`docs/` decision).
   Blocks L5 substance *and* the A03 discharge of all 25 seams. Not inventable by builder or reviewer.
2. **`docs/05 §2` names no home for `core/updater` (A/B slots, gated at L0.5), nor an explicit
   `loadout`/`governor` package (L2.6 lives on `router.Manifest`), nor a `seal`/`crypto` home (L2.3), nor a
   thermal-governor home (L0.6).** DEFERRED (standing docs holes, same class). Each is the reason its unit either
   was homed by defensible inference (updater, router) or cannot be gated at all (seal, thermal). `docs/05 §2`
   should name these four homes.
3. **L2.6 disk-governor LIVE half, `>`-vs-`>=` boundary reading, no-caller field-real exercise.** DEFERRED with
   revival conditions in `gates/L2.6/CONTRACT.md` and `REVIEW-L2.6-accept.md`. Unchanged this loop.

## Revival conditions — what would prove this "dry" call wrong (falsifiable, by design)

- **L2.3** becomes gateable when `docs/05 §2` names a seal/crypto Go home **and** the SE code-signing identity
  (`docs/05 §5`, Team ID `AJSNGY33QQ`) is provisioned — then the *refuse-software-key* det half has a home.
- **L1.3** becomes gateable when `docs/01 §3`/`docs/02 L1.3` freezes a Go signature for the serving/trace surface
  (then *"trace never persisted"* is pinnable without inventing the type).
- **L0.6** becomes gateable **only** as a LIVE gate (`docs/02 §4.1` forbids the injected-data det dodge) — it is
  Dave's live validation (`docs/01 §5`).
- **L2.4** never enters the Go gate harness (Python) — it is gated, if at all, by the Python zone's own checks.
- **L1.2** resolves via the time-boxed spike, whose honest output may be *"not deliverable on macOS as specified"*
  landing in `docs/00 §6`.
- **A03 / L5 substance** unblock when Dave/`docs/` specify the agent app-facing HTTP API (H2).

## Anything the builder was right about

- **`REPORT-frontier-3` correctly refused to declare dry and surfaced L2.6 for the reviewer to gate** — exactly
  the load-bearing builder→reviewer channel. It was right; I gated L2.6 and it is now done. Honoured.
- **The builder's discipline of not building an un-gated unit (§2/§3)** held again this tranche — tree clean.

## My own posture, named

I am **not** claiming the frontier is permanently dry. I am claiming, and have verified per unit against frozen
docs, that **no un-gated unit currently clears the gateability bar** — so writing a gate this loop would mean
inventing an unfrozen home+signature, which is the disease this protocol exists to prevent. If I am wrong, the
revival conditions above name exactly the doc line or hardware fact that would make me wrong. That is the check
the prior two frontier calls lacked, and it is the only thing that makes this one more than a report.

**I add no gate and no mutant this loop — because the honest, verified state is that there is none to add without
invention, not because I looked and shrugged.** The next move is a `docs/` decision (H2, or one of the four home
holes, or the SE identity), not a build and not a gate.

## Change log

| Date | Change | Reason |
|---|---|---|
| 2026-07-20 | Recorded: post-L2.6 the deterministic docs-frozen frontier is drained; each remaining un-gated unit's blocker verified against a specific frozen-doc line; revival conditions named. No gate added (none gateable without invention). | Phase-C §4 honest outcome: gate the next unit — but no next unit clears the frozen shape+home bar. Avoid a third careless "dry" call by verifying per unit, not by trusting a coarse LIVE label. |
