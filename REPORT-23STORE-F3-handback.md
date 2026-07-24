# REPORT — 23STORE-F3 HANDBACK: the load path has no load event to hang verification on

**Engaged the one BUILDER-lane frontier row (`23STORE-F3`, unblocked by 23STORE-F4) by execution,
not by lane label.** Traced the full production load path and confirmed the finding's gap is real —
but wiring `VerifyArtefact` "into the load path" presupposes a load-time / hot-swap event the
architecture does not expose. **No production code written**: writing ungated plumbing to an
undecided load event is the anti-pattern the loop guards against (a gate would learn its shape from
the implementation; §3 *"your report is not evidence"*).

## What I ran (HEAD `04c2d26`)

```
git symbolic-ref --short HEAD        # main
go build ./...                       # clean, exit 0
go test -tags gate ./gates/STORE/    # ok (GREEN) — F4 bare-hex fix landed
grep -rn VerifyArtefact **/*.go      # still NO production caller (ollama_store.go:143 def only)
grep -rn swap|evict|resident|keep_alive|preload  cmd services   # no residency/swap event in Go
```

## The gap is real; the wiring point is not

`router.Serve` (`router.go:262`) hashes the single stream `open(name)` returns against `Entry.Digest`
— **step (1), manifest identity**. Under §2.3-generalised, `Entry.Digest` is the manifest digest and
that stream is the manifest bytes, so Serve verifies the tag→manifest binding. **Step (2), the
manifest→blobs Merkle check (`VerifyArtefact`), is unwired** — a blob altered in place (manifest
untouched) is not caught. Exactly the finding.

The load path is **entirely per-request**:
`bind()` (`compute.go:186`, before every SSE stream) → `rtr.Serve()` (step 1) → `provider.For()`
(`ollama.go:38-42`, *"It NEVER re-verifies the blob"*, binds the tag). There is **no "model became
resident" event** anywhere in scd: `router.go:75-77` notes the reasoning/specialist models "load on
demand," but residency is managed **opaquely inside Ollama** behind the OpenAI-compatible endpoint.
scd cannot observe a hot-swap.

So the three concrete places to call `VerifyArtefact` each fail:

| Where | Problem |
|---|---|
| **per-request `bind()`** | A ~20 GB Merkle read (measured 8.95 s) on **every** request. Untenable; §2.3 says verification is a load-time act, never per-serve. |
| **boot-once** (`wireCompute`) | Perf-tenable, but catches only pre-boot tamper. The finding exists to catch a blob altered **after** provisioning; post-boot/pre-serve tamper is missed. CONTRACT: a weaker posture is "**neither pre-authorised**." |
| **per-hot-swap** | Correct §2.3 semantics — but **there is no Go event for it**. A tag-keyed verify-once-then-cache degrades to boot-once: no residency signal to invalidate the cache on a re-swap. |

**"Wire into the load path, parallelised, then re-measure ... if the parallel figure cannot fit a
swap"** presupposes a *swap* to measure against. The Ollama-opaque residency model exposes none.

## Why I did not build it anyway

- **No gate observes the composition.** STORE CONTRACT lines 103-107 and `gstoreg` lines 33-34
  deliberately leave `VerifyArtefact ⟷ Router.Serve` **builder/operator-owned and ungated** (the L1.1
  Serve seam is frozen to a single-stream hash and this gate "does not reopen or rework L1.1"). So any
  wiring I write has **no done-oracle** — my report would be the only evidence (§3), and a future
  refactor could silently un-wire it, reintroducing this exact gap with nothing to catch it.
- **The completing step is LIVE and operator-terminal.** "Re-measure parallelised over 20 GB" needs
  the real resident store (un-runnable here; kill-timeout hazard per prior passes), and its outcome
  "**reopens the §2.3 decision with the number**" — an OPERATOR call, not a builder one.

## HOLES — routed to reviewer / operator

- **H1 — the missing load event (architecture / OPERATOR §6-adjacent).** §2.3 load-time
  verification needs a "model became resident / hot-swapped in" hook. scd has none. Resolve before
  builder plumbing: expose a residency-tracking wrapper around the Ollama endpoint that fires verify
  on first-use-per-residency (needs a swap/evict signal — `/api/ps` poll? keep_alive-scoped cache?),
  **or** an operator accepts a documented weaker posture (boot-once), **or** accepts per-serve and the
  measurement proves it fits. None pre-authorised — the CONTRACT and finding both say the measurement
  reopens the decision.
- **H2 — no oracle (REVIEWER lane).** If F3 is to be built and *stay* built, it needs a gate observing
  "the load path per-blob-verifies the resident artefact before serving" (LIVE, or a deterministic
  seam gate over a small fixture — the same class the STORE gates use for `VerifyArtefact` correctness,
  extended to the *composition*). Today the composition is ungated by design; that is fine for a
  builder/operator-owned seam, but it means F3 cannot reach a gate-backed DONE.
- **H3 — the measurement is LIVE.** Not runnable in the builder env; it gates H1's operator decision.
  Needs the box with real weights.

## Anything in GATES.md / CONTRACT.md I think is wrong

Nothing wrong. The STORE CONTRACT is internally honest: it *predicted* this exact tension (lines
98-116, "Composition with L1.1 — a recorded hole" and "Left to the builder's measurement"). This
report is the builder-side realisation of that recorded hole: the composition it left builder-owned
turns out to have **no load event to attach to** in the current Ollama-opaque residency model, so it
is blocked on an architecture/operator decision (H1) plus a reviewer oracle (H2), not on builder
plumbing. Recording that so the next pass does not re-derive it or, worse, wire ungated plumbing to
`bind()` and ship a 20-GB-per-request hot path.

## Frontier state

The only BUILDER-lane frontier row is `23STORE-F3` (handed back here). `24L24-P1`/L2.4's build is
held behind the still-open **OPERATOR §6** decision (may the loop build Python in `ingestion/`) —
confirmed by the reviewer's own frontier note in `REVIEW-23STORE-F4-accept.md` lines 85-86.
`23META-M1` is OPERATOR lane. **No unblocked builder work remains. Stopped per §2 / §7.**
