# REVIEW — SPINE (S.1–S.6) · PHASE C: gate the next unit · 2026-07-17

**Reviewed at:** `9062e51`. **Toolchain:** Go 1.26.4 — I can compile and run gates, so nothing below rests on
reading. **Phase:** C. D0 is accepted and DONE (`REVIEW-D0.md`, 10/10 RED, re-confirmed green this session:
`go test -tags gate ./gates/D0/` → `ok`). L2.1 · L2.2 · L1.1 are gated-ahead and unbuilt. The next ungated
unit in `docs/02` §D-SPINE order is **SPINE**, so I gated it.

**I did NOT read any SPINE implementation — there is none.** The discipline holds by construction, not
willpower (`docs/03` §3 step 1). I may read earlier units, and I read `core/capability` (D0, done) to match
the house idiom; it cannot teach me anything about a unit that isn't written.

---

## What I did — gates added, **both halves**, effect not proxy

Six compile-isolated gate sub-packages under `gates/SPINE/`, one per S-unit, plus one `CONTRACT.md` covering
all six. Sub-packages (not one dir) so each is acceptable independently the moment ITS target lands — these
units land at different times (S.4 is SE/LIVE-blocked, S.6 needs prompts), exactly as D0 was accepted on the
scoped `./gates/D0/` target rather than the compile-coupled `./gates/...`.

Every gate observes a **value the production code computes**, never an import or a regex-over-source where a
behaviour was available. Each carries its **vacuity/other-half** partner in the same file, because a rule that
rejects everything passes the "it rejects a bad input" half for free.

| Unit | Package (reviewer-owned) | The effect gated | Both-halves partner | Named v1 defect / law |
|---|---|---|---|---|
| **S.1** injection | `services/guard` | `Screen` flags a real injection payload; `Spotlight`/`Unspotlight` boundary is unforgeable+lossless through the framed string | `Screen` passes benign text; no-bypass is structural (Screen takes only text) | docs/01 §6–§7, "verify the artefact not the tag" |
| **S.2** grounding | `api/grounding` | one uncited grounded claim fails **per-claim** even amid cited ones; dangling citation fails | ungrounded-class claim needs no citation (no over-refusal); a fully-cited answer passes | docs/01 §7, per-claim not per-answer |
| **S.3** provenance | `api/grounding` | `Derive(measured, non-measured) != measured`; `CanCiteAs(non-measured, measured) == false` | `Derive(measured,measured)==measured`; identity + measured-downgrade permitted | docs/00 §3, "no class launders" |
| **S.4** operator auth | `core/auth` | `SigningInput` is domain-separated per gate, payload-bound, nonce-bound, **length-unambiguous** | (each assertion is its own contrast pair) | docs/02 S.4, v1's shared-scheme cross-gate replay |
| **S.5** op-access | `services/guard` | full (layer × mode) table: op-access disables **exactly** refusal+redaction | protective four stay on under op-access; default mode enforces all six | docs/01 §6, "access not system" |
| **S.6** prompts | `api/prompts` | `VersionOf` is content-derived (edit ⇒ new version); every registered `Version==VersionOf(Text)` | `VersionOf` deterministic; `Get(unknown)` errors, no silent empty prompt | docs/04 #15, the ledger that drifted |

**`--apply-all` result:** N/A this round. **A mutant patches an implementation and cannot precede one**
(`docs/03` §3). The mutant pass is SPINE's future acceptance, after the builder builds each package. Writing a
mutant now would be the reviewer-authored `#3` defect from `docs/04` §3 (a name pointing at nothing) — I did
not.

**Verified the gates fail for the RIGHT reason** — missing target packages, not a defect in my gate code:

```
$ go vet -tags gate ./gates/SPINE/...
  gates/SPINE/s1/...: package superconductor/services/guard is not in std
  gates/SPINE/s2/...: package superconductor/api/envelope is not in std
  gates/SPINE/s4/...: package superconductor/core/auth is not in std
  gates/SPINE/s6/...: package superconductor/api/prompts is not in std
```

That is the correct starting state (`gates/README.md`: "The gates do not compile until the implementation
exists"). `gofmt -e` parses all six clean, so the non-compile is a missing dependency, not a syntax error of
mine. **I cannot run these gates green or prove they bite until the builder builds** — that proof is the
mutant pass at acceptance, and this report is not a substitute for it.

## The builder's `## HOLES`

**None to reconcile this round.** This is a gating round (phase C); the builder has not built SPINE and has
produced no REPORT for it. The load-bearing builder channels — its HOLES, and where it was right — reappear at
SPINE acceptance. There is nothing to invent here, and I did not.

## Holes I am recording (carried from `CONTRACT.md`) — do not block gating, they shape the build

1. **`docs/` names no home for the spine's code.** SPINE is declared "not a track" (`docs/02` §D-SPINE) and
   `docs/05` §2's topology lists no security/governance package. The homes are the reviewer's, chosen to fit
   the topology: guardrail layer → `services/guard`; governance algebra over the envelope → `api/grounding`;
   operator auth (security-critical, Python-free) → `core/auth`; prompts → `api/prompts` (the one `docs`
   names). **The builder may argue any of these** — that channel has been right seven times and it is how a
   reviewer-invented contract gets corrected. If a home is wrong, the fix is a `CONTRACT.md` change with a
   recorded reason, not a second place for the code to live.
2. **S.4's Secure-Enclave identity binding is LIVE and unspecified.** `docs/05` §5 gives Team ID `AJSNGY33QQ`
   and says the SE needs a real code-signing identity, but no API surface. I gated the **key-independent**
   property (the signed bytes are domain-separated and payload-bound); the SE non-extractability gate is LIVE
   and belongs with L2.3's SE work. The S.4 gates are declared **LOGIC-ONLY** in the file header — their
   green is necessary and not sufficient, stated at design time per `docs/03` §4, not discovered later.
3. **S.6 "prompt version logged in every answer"** is the effect of L3 stamping `Producer.PromptVersion`.
   L2.1's envelope is frozen and does not *require* a non-empty prompt version, so that enforcement lands at
   the ANSWER/REPORT production site (L3), not here. This gate proves the versions **exist and cannot drift**;
   the *per-answer logging* is gated when L3 lands. Flagging it so it is not silently assumed covered.
4. **S.6's retrieval golden set (recall@k, citation accuracy)** is a runtime eval over a provisioned corpus —
   effectively LIVE, an `eval/` + L2.5 concern. Not gated here.

## Anything the builder was right about

Nothing this round — the builder was not in it. Recorded so the omission does not read as me withholding
credit: `REVIEW-D0.md` documents the three reviewer artifacts the builder caught, and that channel stays open.

## My own errors, named

1. **S.1 Spotlight first gated the wrong thing.** My first draft returned a `Spotlighted` value with
   `Data()` and gated `Spotlight(hostile).Data() == hostile`. That is a **proxy**: `Data()` can trivially
   return a stored copy of the original, passing the round-trip while the *model-facing* framing stays
   forgeable — the very "measures something near the effect instead of the effect" failure the brief and
   `drive.sh`'s own guard comment name. Caught it before committing and reshaped the contract to
   `Spotlight(string) string` + `Unspotlight(framed) (string, bool)`, so recovery runs THROUGH the framed
   string and a forgeable boundary corrupts the parse. The effect is now the boundary itself, not a copy
   beside it.
2. **Reviewer-invented surface is large this round.** Six units, four new package homes, none specified by
   `docs/`. That is exactly the over-reach shape the brief warns produces broken gates. I mitigated by keeping
   every gate behavioral (no import/regex proxies), pairing each with its vacuity half, and recording every
   invented home as a hole the builder may argue — but I expect to be wrong somewhere in here, and the mutant
   pass plus the builder's push-back are what will find it. **This report is not evidence the gates bite. It
   says only that they are written, that they parse, and that they fail for the right reason.**

## Next

The builder builds toward these contracts (any track order per `docs/02`). SPINE acceptance is a FUTURE phase-A
round, **per sub-unit**: when `services/guard` lands, accept S.1/S.5 on the scoped target and write their
mutants; likewise `api/grounding` → S.2/S.3, `core/auth` → S.4 (logic-only; SE binding deferred LIVE),
`api/prompts` → S.6. Do not read any SPINE implementation until its gate is frozen and green.
