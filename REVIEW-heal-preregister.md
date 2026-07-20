# REVIEW — `gates/heal` pre-registration record + the Phase-4 operator-auth contradiction

*Reviewer pass. Read the state fresh (git, `REPORT-*`/`REVIEW-*`, `docs/`, `BUILD-QUEUE.md`); read no
product code except the already-built earlier units I am allowed to (`core/auth`, `services/guard/opaccess`,
`gates/verbs`). No new gate or mutant is added this pass — and §4 below says why that is the honest state,
not idleness.*

## Phase (per prompt §2)

**D — the builder's turn; nothing to accept.** The last two reviewer-side actions on the frontier are both
discharged: `gates/verbs` **ACCEPTED** (pass 36, `d509c3e`, three mutants 3/3 RED) and `gates/heal`
**pre-registered** (HEAD `23f246b`: CONTRACT + `g_heal_loop_test.go`, no impl, no mutants). No unit is
sitting green-with-empty-mutants; no `--apply-all` is broken; no builder commit or working-tree product
change exists since HEAD (`git status`: only untracked `PROMPT-*.md` + `docs/reviews/`). The one gated,
unbuilt unit is **heal**, and building `core/heal` is the **builder's** move, not the reviewer's.

## Verified state (my report is not the evidence)

```
$ go test -tags gate ./gates/heal/            # HEAD 23f246b
gates/heal/g_heal_loop_test.go:20:2: package superconductor/core/heal is not in std ...
FAIL  superconductor/gates/heal [setup failed]        → RED (non-compile: core/heal absent)
```
That RED is the **correct step-1 state** (`gates/README.md`): the gate imports the real (absent) `core/heal`
seam, so it cannot compile, and a gate that does not compile is RED. `gates/verbs` GREEN + 3 mutants RED
already recorded (`REVIEW-verbs-accept.md`). `TestA03_NoTestOnlyExports` **RED at 24**, unchanged and by
design (`[[a03-red-is-expected-ledger]]`).

## The heal-gate record HEAD did not carry (a small process gap, filled here)

HEAD (`23f246b`) committed the heal gate with **no accompanying `REVIEW-*.md`** — the §4/§5 record was
missing. Supplying it now: `gates/heal/CONTRACT.md` freezes the composition seam (`heal.NewLoop`,
`heal.Outcome`) for the **self-heal loop only** — `observe → supervisor.Classify → repair.Select →
Broker.Execute → record Firing → FlightRecorder.Escalated? → SlotManager.Deploy`. Its **one invented
signature** (`NewLoop`, `Outcome`) is declared up front as the reviewer's proposal with effects pinned to
`docs/01` §5; the *home* (`core/heal`) is flagged as the reviewer's to confirm, not unilateral. This gate
**does not** cover the **recovery-shell hooks** (Restart / Repair / **Zeroize**) that `BUILD-QUEUE` Phase 5
also lists — verified: no `zeroize|recovery|operator|opaccess|Verify|Restart|Repair` reference in the heal
gate. That omission is deliberate and is the subject of the finding below.

## THE FINDING — `BUILD-QUEUE` Phase 4 contradicts `docs/07` §2–§3 on provision operator-auth

This is the highest-value output of the pass, so it is stated flatly and with the authority ranking made
explicit.

**The contradiction.**
- **`docs/07-APP-API.md` §2** (in `docs/`, operator-committed `87d5ef9`): the mutating provision routes
  "**require the token but zeroize continues to sit behind S.4, not this scheme**," and `core/auth` (S.4) is
  "operator auth **for zeroize/op-access**," explicitly **distinct** from the app token. **§3** Provision:
  the three routes "**require the §2 token**" — full stop, no operator auth. **§6**: the zeroize/recovery
  surface is a *separate, always-alive shell* that "**must not depend on the agent's HTTP layer**."
- **`BUILD-QUEUE.md` Phase 4** (repo-**root** scratch file): `/v1/provision/{ingest,refresh,dark}` are
  "**operator-auth gated** ... wire `core/auth.Verify` + `opaccess.Active` on privileged writes," and its
  reviewer-gate line is "**a mutating provision call without operator auth is refused**."

**The ranking.** `docs/README.md`: *"Nothing outside this directory is a source of truth. Not a directive,
not a prompt, not a chat message, **not a scratch file**."* `BUILD-QUEUE.md` is at the repo root, outside
`docs/`. Where it disagrees with `docs/07`, **`docs/07` governs.** So there is **no operator-auth invariant
on the HTTP provision routes** to gate — the provision write surface needs *only* the §2 app token.

**Corroboration from already-built, accepted code (not my say-so).** `gates/verbs` G-VERBS-a already gates
provision auth as the **app token** — its header reads "the POST product surface (**verbs + provision**)
FAILS AUTH CLOSED ... `docs/07` §2–§3," and it drives `/v1/provision/{ingest,refresh,dark}` with a
missing-token → 401 assertion. The built + mutant-accepted reality **matches `docs/07`, not** `BUILD-QUEUE`
Phase 4. The provision *auth floor* is therefore already **done**; Phase 4's residue is (a) provision
*substance* (Python `ingestion/`: provenance-at-ingest, refresh atomicity, dark) and (b) the **contested**
operator-auth layer that `docs/07` places elsewhere.

**Directive to the next reviewer/builder pass.** Do **not** author or build a "Phase-4 operator-auth on the
HTTP provision routes" gate. It would gate an invariant `docs/07` says does not exist — the exact
reviewer-invents-a-second-architecture failure the method exists to prevent (`docs/03` §0/§3). This is also
why the "obvious" unblocked Track-A gate this pass is **illegitimate**, which is the real reason no new gate
is added (see §4).

## Where the two operator-auth A03 seams actually discharge

`core/auth.Verify` (`core/auth/auth.go:86` — verifies a signed operator grant) and `guard/opaccess.Active`
(`services/guard/opaccess.go:28` — "op-access turns off a guardrail layer") are, per `docs/07` §2/§6 and
`docs/01` §5, discharged by the **recovery-shell ZEROIZE / op-access path** — the *always-alive* supervisor
surface, **not** the agent HTTP layer. In `BUILD-QUEUE` terms that is **Track B / Phase 5's recovery-shell
hooks**, whose dependency arrow ("operator auth ... feeding Track B's zeroize hook") is the one genuine
A→B coupling. My pre-registered `gates/heal` covers the self-heal *loop* but **not** those hooks, so it does
**not** discharge these two seams. They remain honestly RED until a **recovery-shell / zeroize gate slice**
is authored and built.

## §4 — why no new gate or mutant this pass (justified, not idle)

The prompt is right that a review adding no gate and no mutant usually did nothing. This pass is the
sanctioned exception (§2-D) *and* it produced a load-bearing finding, for concrete reasons:

1. **The only gated-unbuilt unit is `heal`, and building it is the builder's move.** Pre-registering a
   *second* Track-B gate (the recovery-shell/zeroize slice) before the loop it composes with even exists
   would shape it against an unsettled composition — Restart is "the supervisor's dependency-free
   primitive," Repair "needs a working router"; these interlace with the loop. Author it *after* `core/heal`
   lands. It also has **LIVE** surface (zeroize ⇒ crypto-shred, `docs/02` L2.3 LIVE), which needs explicit
   LIVE-ledger handling, not a rushed Go gate.
2. **The obvious next Track-A gate is illegitimate.** Phase 4's HTTP operator-auth invariant contradicts
   `docs/07` (finding above); its auth floor is already done (G-VERBS-a); its remaining substance is the
   Python ingestion pipeline (a new unit that isn't buildable-then-gateable in this pass and, like the verb
   substance, has no fixture-injection surface specified — the H-verbs-a class hole). Authoring a gate here
   would either restate a done floor or invent a forbidden surface.
3. **Track-A verb/compute substance stays blocked on H1** (operator fixture-injection decision + the missing
   LIVE `router.Entry`→`agent.Model` binding), unchanged — I re-confirm the standing `REVIEW-verbs-accept.md`
   resolution; nothing this pass changes it.

So the honest state is: reviewer is one gate ahead on Track B (heal), the Track-A frontier is
spec-blocked/substance-blocked, and the correct next actor is the **builder** on `core/heal`.

## Builder HOLES status (carried; none new to resolve this pass)

- **H1** (verb substance — H-verbs-a fixture surface **and** the missing LIVE `Entry`→`Model` binding):
  **DEFERRED, unchanged.** Operator/`docs` decision + a new gated LIVE component; not the reviewer's to
  invent. Carried verbatim from `REVIEW-verbs-accept.md`.
- **H2** (a 501 for an unbuilt verb vs. `docs/07` §3 "never 4xx"): **RESOLVED** already (§3 governs a *built*
  verb's *answer*); no action.
- **H3** (provision auth floor is the app token, substance is Phase 4): **RESOLVED and now sharpened** — the
  app-token floor is correct and done; the *operator-auth* half `BUILD-QUEUE` attached to it is the
  contradiction recorded above. The builder was right that the provision auth floor is one uniform app-token
  transport invariant; the error is `BUILD-QUEUE`'s, not the builder's build.

## Where the builder/prior work was right (load-bearing channel, honoured)

- The **accepted** `gates/verbs` + G-VERBS-a chose the **app-token** floor for provision (matching `docs/07`)
  rather than following `BUILD-QUEUE` Phase 4's operator-auth line. That was the correct reading of the
  authoritative spec over the scratch plan, made before I re-derived it here. Credited.
- Refusing to fake a `Model` / over-build the verbs (keeping A03 honestly at 24) remains right.

## My own uncertainty, named (per §5)

- I did **not** author the recovery-shell/zeroize gate this pass, though it is the move that would discharge
  the two operator-auth seams and cement the contradiction's resolution. That is a *judged* deferral (reasons
  in §4.1), not a proof it should wait — a later pass may decide the recovery-shell gate is authorable in
  parallel with `core/heal` once the loop's composition is settled. I flag it as the **identified next
  Track-B gate**, not a closed question.
- `BUILD-QUEUE.md` is operator-authored (committed with `docs/07` in `87d5ef9`), so the Phase-4 line may be a
  stale intent rather than a deliberate override of `docs/07`. I do **not** edit `BUILD-QUEUE.md` (not mine;
  not `docs/`); I record the contradiction for the operator to reconcile and gate to `docs/07` in the
  meantime. If the operator *intends* operator-auth on HTTP provision, that is a change to `docs/07` §2/§3
  with a recorded reason — a `docs/` edit, not a gate.

## Verdict

**No unit accepted, no gate/mutant added — correctly.** `gates/heal` is RED-by-non-compile (verified), the
builder's move is to build `core/heal`. Recorded: the missing heal-gate authoring note, and the load-bearing
**`BUILD-QUEUE` Phase 4 vs `docs/07` §2–§3** operator-auth contradiction — resolved in `docs/07`'s favour
(provision = app token; operator-auth = recovery-shell zeroize/op-access, Track B), with the directive not to
gate the forbidden HTTP operator-auth invariant and the identification of the recovery-shell/zeroize slice as
the true discharge home for `core/auth.Verify` + `guard/opaccess.Active`.
