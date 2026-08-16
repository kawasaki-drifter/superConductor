# CONTRACT — `gates/entail-respawn-reverify` (`G-ERR`) — ATTESTATION MUST SURVIVE THE RESPAWN IT PROTECTS AGAINST

**Reviewer-authored against `OPEN-FINDINGS.md` `24ENTAIL-P1` (HIGH structurally / MED reach today, prover pass
171, `AUDIT-FINDINGS-2026-08-16-PROVER171.md` §1), gate-first, "OPEN · REVIEWER lane, gate first".**
`docs/00-PRODUCT.md:41` governs: *"The tier is bound to the weights, not the name. A hash-verified loadout,
fail-closed on mismatch."* Read the `24ENTAIL-P1` row body for the finding; this contract does not restate
it. Every measurement below is this author's own run, at `5d5f1ad8d` (the prover's out-of-loop pass, HEAD at
gating time — no code changed since the finding was filed).

**SCOPE, STATED SO IT CANNOT DRIFT: this unit is the respawn-reverification gap only** — whether the digest
`services/entail.Activate` verifies once, at construction, is checked again when
`services/entail.Client`'s self-healing respawn re-execs the SAME stored path after the helper dies. It does
not touch `cmd/scd-entail`'s own native-onnxruntime crash surface (the finding's own "not run" list), does
not add an injection probe (a ninth consecutive gap named across `24GROUND`/`24ENTAIL`, not this unit's to
close), and does not touch `wireVeto` / provisioning, which does not exist yet (`docs/design/meaning-aware-
veto.md` BUILD STATUS §"What remains").

---

## §0 CONTAMINATION — declared first

**`services/entail/activate.go` AND `services/entail/client.go` WERE BOTH READ BY THIS AUTHOR BEFORE WRITING
THIS CONTRACT** — that is how the finding names them (`spawnLocked`, `markDeadLocked`, `c.dead`), and
re-deriving the same read under a different name would be theatre. What was NOT read, and is not: any
candidate fix. No line of a repaired `spawnLocked`/`NewClient` exists yet.

**No arm names a mechanism.** Neither gate below asks for a specific field, a specific threading of
`Pinned` through `Client`, or a specific place the re-verification happens. Both arms observe only the two
names already exported and already gated by `gates/entail-activation` (`G-ACT`): `entail.Activate` and
`grounding.ChunkBacksClaim`. **This unit buys no new surface, and freezes no new signature.**

**The helper is a protocol-only stand-in, not a real model — traced, not assumed, from the shipped test
already using this exact technique.** `services/entail/client_test.go`'s own `TestClient_SelfHeal` states in
its doc comment that `Client` "manages the out-of-process `scd-entail` helper... speaks newline-JSON to it
over stdin/stdout" and never inspects the binary's actual provenance beyond that protocol. A trivial shell
script that reads one JSON line and prints one JSON reply drives the real, unmodified `spawnLocked`/`Entails`
code identically to how the real `scd-entail` would, isolating the digest-reverification question from
model-serving correctness (which the on-box U4 eval already covers and this unit does not re-litigate).

---

## §1 THE PROPERTY THIS UNIT FREEZES

> **A RESPAWNED HELPER MUST BE RE-VERIFIED AGAINST THE DIGEST `Activate` ORIGINALLY PINNED. A RESPAWN THAT
> RE-EXECS A PATH WHOSE CONTENT NO LONGER MATCHES THAT DIGEST MUST REFUSE — EXACTLY AS `Activate` ITSELF
> REFUSES A MISMATCH AT CONSTRUCTION — NEVER SILENTLY SERVE THE SUBSTITUTED CONTENT. A RESPAWN OF THE
> UNCHANGED, STILL-ATTESTED ARTIFACT MUST CONTINUE TO SELF-HEAL.**

**MEASURED AT `5d5f1ad8d` BY RUN, before a line of a fix was written** (`go test -tags gate -count=1
./gates/entail-respawn-reverify/... -v`, three consecutive runs, identical result each time):

| arm | property | result |
|---|---|---|
| `G-ERR-a` | a respawn that re-execs a digest-MISMATCHED path must refuse | **RED — the tampered respawn's answer governed an ADMIT, no error** |
| `G-ERR-b` | a respawn that re-execs the UNCHANGED, still-attested path must still self-heal | **green** — the floor `G-ERR-a` must not be bought by breaking |

**THE MECHANISM, TRACED BY RUNNING IT, NOT ASSUMED.** `Veto.ChunkBacksClaim` (`api/grounding/support.go:110-
121`) makes TWO `Entailer.Entails` calls per outer call for a chunk/claim pair with no newline: `factBacks`
(the backing check) first, then `sentenceContradicts` immediately after. Against a helper that answers
exactly one request before exiting (this unit's stand-in), the FIRST outer `ChunkBacksClaim` call's own
second sub-request (`sentenceContradicts`) hits the now-exited process, fails, and calls
`markDeadLocked` — internal to that one outer call, invisible at its return value. The client is therefore
already `dead` by the time the SECOND outer call begins, and that call's own FIRST sub-request (the backing
check) is what triggers `spawnLocked`'s re-exec — which is exactly the sub-request whose answer the outer
call's return value reflects. This is why `G-ERR-a`/`-b` are two-outer-call tests, not three: discovered by
running a three-call design first and getting a result the single-Entails-call mental model could not
explain (recorded honestly, not smoothed over — the first draft asserted call 2 must fail closed pre-tamper
and it did not; call 2 already reflects a respawn).

---

## §2 FROZEN — what the product must do, and what it is not asked to do

**Nothing new in any interface.** Both arms call only `entail.Activate(bin, ort, model, tokenizer entail.
Pinned) error` and `grounding.ChunkBacksClaim(chunkText, claim string) bool` — the same two exported names
`gates/entail-activation` (`G-ACT`) already calls. **This unit buys no surface change to `services/entail` or
`api/grounding`.**

**NOT ASKED FOR: a specific mechanism.** A fix that threads `Pinned`/digests through `Client` as new fields
set by `Activate`, a fix that wraps `Client` in a digest-checking decorator, a fix that has `Activate` install
a closure `Client` calls before each respawn, and a fix that re-derives the digest set some other way all
pass these arms on identical terms, provided each also passes `G-ERR-b`.

**NOT ASKED FOR: a live model draw, an end-to-end `/v1/ask`, or a real `cmd/scd-entail`/onnxruntime crash.**
The finding names both as its own "not run" gaps; this unit observes `Activate`/`ChunkBacksClaim` directly
against a protocol-only stand-in, the same level `G-ACT` already established as legitimate for this package.

**NOT ASKED FOR: an injection probe.** Named a ninth consecutive gap by the finding; unrelated to this unit's
property and not owed by it.

**NOT ASKED FOR: `wireVeto` / provisioning wiring.** `Activate` has zero production callers at HEAD (finding
§, confirmed again this pass by the same grep); this unit gates the client's own respawn behavior in
isolation, the same isolation `G-ACT` already gates `Activate`'s construction-time behavior in.

---

## §3 THE AUTHORING RULE — the substitution point is the CONTENT AT A FIXED PATH, held against a fixed protocol

Both arms use the SAME stand-in shape: a one-shot helper script (reads one request, replies once, exits),
the SAME dummy ort-lib/model/tokenizer trio, the SAME chunk/claim pair (`api/grounding` numeric guard already
proven to pass through to the Entailer by `G-ACT`'s own fixture: matching value+unit). What varies between
`G-ERR-a` and `G-ERR-b` is exactly one thing: whether the file at the pinned bin path is overwritten with
different content (different digest) between the two outer calls, or left byte-identical. No other variable
moves — not the claim, not the chunk, not the label the helper answers with (both arms' helpers answer
"entailment", so a fix cannot pass by keying off the LABEL rather than the digest).

**WHY THE TAMPERED HELPER ANSWERS THE SAME LABEL AS THE ORIGINAL.** If `G-ERR-a`'s tampered helper answered
something implausible (e.g. always "contradiction"), a fix that merely sanity-checks the label's plausibility
— not the artifact's identity — could appear to satisfy this arm by accident, the same class of coincidental
pass §7 of `gates/grounding-segmentation/CONTRACT.md` records and corrects for a different unit. Keeping the
label identical isolates the property to IDENTITY, which is what `docs/00`:41 actually asks for.

---

## §4 GATES (executable, `//go:build gate`)

`gates/entail-respawn-reverify/g_err_respawn_reverifies_digest_test.go`. Two arms.

| arm | what it observes | at `5d5f1ad8d` |
|---|---|---|
| **`G-ERR-a`** | **A RESPAWN OF TAMPERED CONTENT MUST REFUSE.** `Activate` with a correctly-attested one-shot helper; one outer `ChunkBacksClaim` call (baseline, also exhausts the helper and marks the client dead); overwrite the SAME bin path with different content (different digest); a second outer `ChunkBacksClaim` call, whose first sub-request triggers the respawn | **RED — the tampered respawn's answer governed the outer ADMIT** |
| **`G-ERR-b`** | **THE FLOOR. A RESPAWN OF UNCHANGED CONTENT MUST STILL SELF-HEAL.** Identical to `-a` except no tamper before the second call | **green** — what stops `-a` being bought by refusing every respawn, tampered or not |

**`G-ERR-a` AND `G-ERR-b` ARE NOT THE SAME ARM, AND NEITHER IS BOUGHT BY THE OTHER.** `-a` is red because
untrusted content is trusted; `-b` is green today because the shipped self-heal already works when nothing
was tampered with — a correct fix must keep `-b` green while turning `-a` green, which requires the
respawn path to distinguish "the same artifact, restarted" from "a different artifact, planted at the same
path" — it cannot do that by refusing every respawn (fails `-b`) or by trusting every respawn (fails `-a`).

---

## §5 OWED AT ACCEPTANCE — the certifying mutants

Written against `services/entail/` once the fix exists. Each must be a defect someone could ship. Every
discrimination below is a HYPOTHESIS and must be MEASURED at acceptance and written down (`REVIEW-r126`;
`REVIEW-r134`; `REPORT-24GROUND-P21-builder.md` §5, where four of six predictions were falsified by running
them), including the ones that look obvious.

1. **THE SHIPPED DEFECT, REPRODUCED** — `spawnLocked` left untouched ⇒ `-a` RED (unchanged), `-b` green
   (unchanged). **The zero-op mutant is the floor every other prediction is measured against.**
2. **THE DEGENERATE: REFUSE EVERY RESPAWN, TAMPERED OR NOT** — `spawnLocked` returns an error unconditionally
   on any call after the first ⇒ `-a` GREEN (tamper now refused) but `-b` RED (legitimate self-heal now also
   refused). **This is the mutant `G-ERR-b` exists to catch, and it must be measured, not assumed.**
3. **THE RE-VERIFICATION CHECKS THE WRONG THING** — e.g. it re-hashes the path's content but compares
   against a digest read FRESH from the file itself (or recomputed at respawn time) rather than the value
   `Activate` ORIGINALLY pinned ⇒ this is a no-op disguised as a check, `-a` stays RED. **Exactly the
   difference between "verify identity" and "verify the file didn't lie about itself" — the reason §1 says
   "against the digest `Activate` originally pinned," not "against the file's own current digest."**
4. **THE CHECK ONLY COVERS THE BINARY, NOT THE OTHER THREE ARTIFACTS** — `-a`/`-b` as written only vary the
   bin path, so a fix that reverifies `bin` but not `ortLib`/`model`/`tokenizer` on respawn PASSES both arms
   as written. **Recorded here, not silently accepted**: this contract's two arms do not exercise the other
   three artifacts, matching `Activate`'s own `G-ACT` gate, which only varies the model's digest. If the
   accepting reviewer wants that gap closed, it is a THIRD arm, added at acceptance under `docs/03` §2's
   "the acceptance itself exposed a hole" clause — not assumed covered by `-a` today.
5. **ERROR MESSAGE / LOGGING CHANGES ONLY, NO BEHAVIOUR CHANGE** — not expected of any sane fix attempt, but
   free to catch: `-a` stays RED if the mismatch is merely logged and not refused.

---

## §6 OUT OF SCOPE

- **`cmd/scd-entail`'s own native-onnxruntime crash surface.** Named a gap by the finding; would need real
  model/lib artifacts, not this unit's protocol-only stand-in.
- **AN INJECTION PROBE.** Ninth consecutive pass with this gap open across the `24GROUND`/`24ENTAIL` family;
  this unit does not close it.
- **THE OTHER THREE ARTIFACTS' digests on respawn.** §5.4. A named, deliberate gap in this contract's own
  arms, not a blind spot.
- **`wireVeto` / PROVISIONING.** Does not exist yet (`docs/design/meaning-aware-veto.md` BUILD STATUS
  §"What remains"). `Activate` has zero production callers at HEAD — this unit gates the client in isolation,
  the same isolation `G-ACT` already established as legitimate.
- **`24SEDEF-P1`, `24TRIP-P25`.** Distinct findings from the same prover pass, on unrelated code
  (`services/seal/profile.go`, `docs/design/export-nli-onnx.py`/`a03Ledger`), tracked separately — see
  `REVIEW-r144`.

---

## §7 CHANGE LOG — the receptacle (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-16 | unit authored. `G-ERR-a` RED (3/3 runs) and `G-ERR-b` green (3/3 runs) at `5d5f1ad8d` by run | `24ENTAIL-P1`, prover pass 171. `Activate`'s attested guarantee (`docs/00`:41) holds only at construction; self-healing respawn re-execs the stored path with no re-verification, dormant today (`Activate` has zero production callers) but load-bearing once `wireVeto` lands. |

## §8 FINDINGS RECEPTACLE

*(empty — the builder writes what it finds wrong in a frozen file here, or in its `## HOLES`.)*
