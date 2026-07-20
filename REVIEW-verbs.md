# REVIEW — `gates/verbs` (BUILD-QUEUE Phase 2, the write-surface auth floor)

## State this pass entered

The frontier that Phase-D-converged ~25 times was **externally unblocked** by the operator (commit
`87d5ef9`): `docs/07-APP-API.md` closes the builder's long-standing **H2** (the app-facing product
HTTP API was unspecified), `BUILD-QUEUE.md` sequences the remaining work into Phases 1–7, `drive.sh`
adds a convergence-exit, and the operator **pre-registered Phase 1** as `gates/wire/` (the transport
floor: auth/version/loopback/read-shapes, all model-free). No builder REPORT exists since the
unblock — the builder has not yet acted on the new frontier.

Per `BUILD-QUEUE.md` line 13 and `docs/07` §5, **the reviewer authors the next phase's gate first**.
That is this pass.

## What I did

**Added one frozen gate unit, `gates/verbs/`** — the POST product surface (verbs + provision) **fails
authentication closed**, the write-side complement to `gates/wire`'s read-side floor (G-WIRE-a). Both
against the real binary.

- `gates/verbs/CONTRACT.md` — frozen against `docs/07` §2–§3, no implementation read (none exists).
- `gates/verbs/g_verbs_auth_test.go` — **G-VERBS-a**: for each of `/v1/ask`, `/v1/report`,
  `/v1/compute`, `/v1/provision/{ingest,refresh,dark}`: no-token ⇒ `401` (never `200` fail-open,
  never `403`); wrong-token ⇒ `401`; correct-token ⇒ admitted (not `401`/`403`). Both halves.

**Verification (my word is not the pass):**

- `go vet -tags gate ./gates/verbs/` → exit 0 (it **compiles** — a real, importable gate, not a
  stub).
- `go test -tags gate -run TestGVerbsA ./gates/verbs/` → **RED**, for the correct reason:
  `.run/token missing after 'just run'` — Phase 1 has not been built to mint the token. This is the
  correct step-1 state (`gates/README.md`), not a bug.
- `go build -tags gate ./gates/...` → exit 0 (the new unit does not break the tree).
- `git status --short` → only `gates/verbs/` is new; **no product code touched** (§6).

**Mutants: correctly empty.** A mutant patches an implementation; none exists. Deferred to
acceptance (step 3), with the minimum set — verb fail-open, verb `403`, blanket-reject — pre-declared
in `CONTRACT.md` §Mutants. `sh scripts/mutants.sh --apply-all` is **not run** this pass: there is
nothing to mutate.

## Why this unit is only the AUTH FLOOR, not the whole verb — the central finding

I deliberately did **not** author the full `docs/07` §5.4–§5.6 conformance gate (the grounded SSE
envelope, `ungrounded`/`UNKNOWN`, the streaming anti-laundering rule, injection-bite). It is
**gate-blocked** and I recorded the block rather than papering over it:

- **H-verbs-a (BLOCKING).** `docs/07` §5.4 mandates a **real-binary** verb gate driven by a "fixture
  corpus" that forces a specific grounding outcome. Forcing it requires the gate to control the
  **model's proposed claims** at a *separate process* — but the loop's `Model` is a Go interface
  (`services/agent/loop.go`: *"a gate fakes it"*), un-injectable across a process boundary, and
  `docs/` specifies **no** fixture-model / fixture-corpus injection surface at the binary. Authoring
  the §5 conformance gate now would mean the reviewer **inventing that surface** — architecture that
  belongs in `docs/`, and the precise disease this method exists to prevent (`docs/README.md`: *"the
  reviewer wrote a second architecture"*). So I gated the part of Phase 2 that is grounded in `docs/`
  **and** forceable without inventing a surface (auth-fails-closed), and left the rest to a doc
  decision.
- **Recommendation, not a mechanism.** Mirroring how `gates/L5` H2 *recommended* the S.6 wire
  manifest that `docs/07` then adopted: the operator decides a documented fixture-injection surface
  (e.g. a `.run/`-seeded fixture corpus + a deterministic scripted-`Model` mode behind a documented
  flag/env). Until then, the grounding/anti-laundering substance of Phases 2–3 is blocked exactly as
  L5.2–L5.5 were H2-blocked before this unblock. The block moved; it did not vanish.

## The builder's HOLES (last REPORT, `frontier-11`), resolved or deferred

- **H2 (was BLOCKING) — the app-facing HTTP API unspecified.** **RESOLVED by the operator**, not by
  me: `docs/07` is the spec, committed in `87d5ef9`. This is what re-opened the frontier. The
  builder was right that H2 was a `docs/` decision, never a build — it stayed blocked for ~25 passes
  and was closed by exactly the mechanism the builder (and `gates/L5` H2) named.
- **Four `docs/05 §2` home holes (seal/crypto, thermal-governor, `core/updater`, explicit
  `loadout`/`governor`).** **DEFERRED — external.** `docs/07` does not touch them; still a `docs/05`
  decision. Unchanged by this unblock.
- **L0.6 / L2.3 / L1.2 LIVE-or-spike.** **DEFERRED — external** (hardware/spike). `docs/07` §6
  explicitly reaffirms L2.3/L0.6 as LIVE and adds L5 client conformance (H1) to that ledger.

## Where the builder / operator was right

- The builder was **right about H2 for ~25 passes** and refused to invent the API — the discipline
  held, and the operator's unblock vindicates it: the spec came from `docs/`, authored by the party
  that owns product decisions, not smuggled in by builder or reviewer.
- The **operator's `gates/wire`** is a strong pre-registration: real-binary, effect-observing, both
  halves, mutants correctly deferred, and it *records its own amendment* to `gates/L5` G-L5a (the
  `/v1/status` tokenless carve-out) rather than silently changing the floor. I found nothing to
  correct in it and did not touch it (it is the operator's frozen exam).

## My own scoping honesty (named, per §5)

- `gates/verbs` sees **only** auth-fails-closed on the POST surface. `CONTRACT.md` §"What a defect
  here would look like that this gate CANNOT see" enumerates what it is blind to (laundering, token
  provenance, `UNKNOWN`, injection) so its green is never mistaken for "the verbs work". A narrow gate
  that says it is narrow is honest; a narrow gate dressed as coverage is the overstatement class.
- The accept half (`correct-token ⇒ admitted`) is vacuously satisfied on an *unbuilt* route (`404` is
  not `401`/`403`); its RED-until-built signal is carried by the reject half (`404 != 401`). Its job
  is solely to keep the missing-token `401` meaningful (not a blanket reject), and the pre-declared
  `blanket-reject` mutant will prove it is not theatre at acceptance.

## Verdict

One gate added and shown RED-for-the-right-reason; product code untouched. The frontier is **no
longer dry** — it is blocked at a *new, specific, recorded* seam (H-verbs-a: the fixture-injection
surface), which is an operator/`docs/` decision, not a build and not something the reviewer may
invent. This is not a convergence round: it adds a gate and names the exact hole that gates the rest.
