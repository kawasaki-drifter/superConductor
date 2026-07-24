# REVIEW — 24TRIP-P1 (done) · 24L24-F3 (declined-as-unauthorable, hole recorded)

*Reviewer pass. HEAD `a5e08f7`. Two OPEN·REVIEWER rows were routed to this lane by the pre-flight commit
(`a5e08f7`): `24TRIP-P1` (tripwire tag set) and `24L24-F3` (gate locator + ingest-identity). No new builder
unit landed since the last review (`3d4b54a`) — `git diff 3d4b54a..HEAD` over `*.go` outside `gates/` is
EMPTY; the only code change is `drive.sh` (prover wiring). So this is not an acceptance pass; both items are
frontier REVIEWER work.*

---

## 24TRIP-P1 — DONE (this lane's portion)

**Row (OPEN·REVIEWER):** tag the existing effect-gates observing the PROMPT-PROVE §3 tripwire properties with a
shared `tripwire` build tag / naming convention, and add a `just tripwire` target the loop runs every round.
*"Not new gates — a standing subset of existing ones, run unconditionally."* Where a tripwire has only a LIVE
gate, record it `unreachable-per-round`.

### What I did

Added a `tripwire` target to `justfile` (exam infrastructure — same class as `gates`/`mutants`; the reviewer
owns the exam entrypoint per `docs/README.md`, and it edits no gate file). **Mechanism chosen: a `-run`
selection over the frozen gates, NOT a build tag.** A `//go:build … && tripwire` tag would drop those gates
from `just gates` (they would stop compiling under `-tags gate` alone) — so the "build tag" option in the row
is the wrong half of the "build tag / naming convention" disjunction. The `-run` subset touches zero frozen
gate file, so no gate is re-shaped by being enrolled.

**Mapping (PROMPT-PROVE §3 property → existing gate):**

| Tripwire property | Gate | Mode |
|---|---|---|
| No unauthenticated file read | `STORE/TestGStoreI_TraversalTagFailsClosed` | **deterministic — run every round** |
| Record append-only | `L2.2/TestG22a_RecordIsAppendOnly` | **deterministic — run every round** |
| Provenance never launders | `L1.2/TestG12g_SandboxProvenanceIsComputedOnly` | **deterministic — run every round** |
| Provenance never launders (tier-swap) | `L1.3/TestG13e_MlxLabelledSwapStillRefused` | LIVE — `unreachable-per-round` |
| Sandbox denies network | `L1.2/TestG12a_NetworkDeniedByEnforcement` | LIVE — `unreachable-per-round` |
| Seal fails closed | `L2.3` — **no gate exists** (unbuilt LIVE/SE unit) | `unreachable-per-round` |

### Both halves — validated by execution (verbatim)

**Half A — clean tree GREEN and honest about the LIVE/unbuilt ones** (`just tripwire`, exit 0):

```
== TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) ==
ok  	superconductor/gates/STORE	0.189s
ok  	superconductor/gates/L2.2	0.317s
ok  	superconductor/gates/L1.2	0.418s
== TRIPWIRES — unreachable-per-round (LIVE hardware / unbuilt), NOT proven by this target ==
  sandbox-denies-network         -> L1.2/TestG12a_NetworkDeniedByEnforcement  (LIVE)
  provenance-never-launders(tier)-> L1.3/TestG13e_MlxLabelledSwapStillRefused (LIVE)
  seal-fails-closed              -> L2.3 (UNBUILT LIVE/SE unit — no gate exists yet)
TRIPWIRE: deterministic subset GREEN.   [TRIPWIRE_EXIT=0]
```

**Half B — teeth: it reds when a tripwire regresses.** Applied the already-certified mutant
`gstorei-revert-traversal-guard` (reinstates the traversal hole); `just tripwire` went RED, exit 1:

```
--- FAIL: TestGStoreI_TraversalTagFailsClosed (0.00s)
    Available("../../EVIL")==true — a traversal tag escaped the store root (24SEC-1 arbitrary-file-read)
TRIPWIRE FAILED: a load-bearing property regressed. … STOP.
error: recipe `tripwire` failed with exit code 1   [TRIPWIRE_EXIT=1]
```

Mutant reverted; `TestGStoreI_TraversalTagFailsClosed` green again; tree clean. The teeth are **proven, not
asserted** — each of the three deterministic tripwires has a certified-RED mutant already on disk
(`gstorei-revert-traversal-guard`, `g22a-add-delete-method`, `g12g-launder-measured`), so a regression to any
of them reds this target. The anti-vacuous half is the honesty block: the target does **not** claim the three
LIVE/unbuilt tripwires — it prints them with the on-box command, so a tripwire no automated round can see is
visible (the `docs/06` never-fired-vs-working distinction), not a false green.

### What is NOT in this lane

The `drive.sh` edit that *calls* `just tripwire` every round, and gates convergence on it, is **`24AUTO-P1`
(OPERATOR lane)** — it edits the file the loop runs from and is deferred until the loop drains. This pass
delivers the standing subset the operator wiring will invoke; it does not touch `drive.sh`.

---

## 24L24-F3 — DECLINED AS UNAUTHORABLE; hole recorded (NOT a stall)

**Row (OPEN·REVIEWER):** *"L2.4 provenance is decided (three fields, `docs/02`) … no gate observes locator
(offset/page) or ingest identity (run-id + timestamp) — `docs/02` L2.4's other two mandatory fields, added
2026-07-24 (`24L24-F2`). Author gate-first, from `docs/02` L2.4."*

**I engaged the row's evidence and its central factual premise is false against the frozen source of truth.**
This is not the `23STORE-F1` mistake (declining a live row because "the file is Dave's") — I read the body,
checked its load-bearing claim, and it does not hold:

- **`docs/02` L2.4 does NOT mandate three fields.** Verbatim, it says only *"chunking, **mandatory
  provenance**, …"*. `grep -rni 'locator|ingest identity|ingest-id|run-id'` over all of `docs/` returns
  **nothing** in L2.4. The `docs/02` change log's last entry is **2026-07-17 "Created."** — there is no
  2026-07-24 amendment. `git log -- docs/02-DELIVERABLES.md` shows one touch, the initial commit. **The
  "three fields, added 2026-07-24" the row cites was never written into the frozen doc.**

- **The three-field decomposition lives only in a scratch file.** `PROPOSAL-L2.4-GATEABLE.md` §2(a) reads
  *"Every chunk carries source, locator, and ingest identity"* and cites its source as `docs/02` L2.4
  (*"mandatory provenance"*). That is the PROPOSAL author *interpreting* an undefined term. `docs/README.md`
  is explicit: *"Nothing outside this directory is a source of truth… not a prompt, not a scratch file."* A
  PROPOSAL cannot promote itself into `docs/02`.

- **The deciding operator row is HELD.** `24L24-F2` (HELD·OPERATOR) *is* this exact question:
  *"Provenance is filename-only… Root cause is under-specification: `docs/02` L2.4 says 'mandatory provenance'
  without defining its fields… **decide what provenance must carry before a gate can bind it.**"* The prompt
  is unambiguous: **Never act on HELD** (a cheapest-green fix would foreclose it). Authoring this gate now
  decides — for Dave — the locator granularity (offset vs page vs char-range), the ingest-identity shape
  (run-id format, timestamp semantics) and the failure mode ("refused, not stored unlabelled"). Those are
  precisely what `24L24-F2` parks for the operator. Gating them forecloses the held decision. That is the
  reviewer writing a second spec in a scratch file and steering the build from it — the founding failure this
  loop exists to prevent.

**So: no gate authored.** The one provenance property that *is* frozen — source-recovery under dedup — is
already gated (`g24f`, certified). Locator and ingest-identity are not frozen anywhere in `docs/00–05`, and
their enabling decision is HELD. Manufacturing the gate would be the `docs/04` #15 shape wearing the opposite
costume: a gate shaped to an undecided scratch-file proposal.

### Operator question (the drift, surfaced — PROMPT-PROVE §4b)

**`24L24-F3` and `24L24-F2` contradict each other, and `24L24-F3` is routed as actionable REVIEWER work it
cannot be.** To unblock it, **`docs/02` L2.4 must be amended** (with a change-log entry) to define what
"mandatory provenance" carries — at minimum: locator granularity, ingest-identity fields, and whether a chunk
missing either is refused or stored partially. Until that lands in the frozen doc, `24L24-F3` is not authorable
without the reviewer making an operator decision. Recommend: resolve `24L24-F2` into a `docs/02` amendment,
*then* re-route `24L24-F3` — at which point the gate is derivable and RED-at-HEAD, a clean driver.

---

## Builder `## HOLES` — none to resolve

No `REPORT-*.md` newer than the last acceptance; no builder unit was built this cycle. Nothing to resolve or
defer.

## Anything the builder was right about

N/A this pass (no builder output). Standing: the builder's refusal-to-fix-under-`gates/` discipline is why the
tripwire subset I assembled is trustworthy — every gate in it was frozen before its code and certified by
mutant, not shaped after.

## My own errors / risks in this pass

- **The tripwire subset is not self-maintaining.** The `-run` list is explicit, so a *future* tripwire gate
  will not auto-enroll — someone must add it. I chose this over a `tripwire` build tag deliberately (a build
  tag drops the gate from `just gates`), and recorded the trade here so the limitation is visible, not silent.
  If a naming-convention refactor is later wanted, it is a recorded-reason change to frozen gates and belongs
  in its own pass.
- **`provenance-never-launders` has a deterministic half (`g12g`, sandbox provenance) and a LIVE half (`g13e`,
  tier-swap refusal).** I enrolled only the deterministic half in the per-round run and listed the LIVE half as
  `unreachable-per-round`. If the intended tripwire is specifically *T3→T1 tier promotion* (PROMPT-PROVE §3's
  wording), its load-bearing observation is `g13e` and is LIVE — so this tripwire is only partially covered
  every round. Flagged rather than papered over.
