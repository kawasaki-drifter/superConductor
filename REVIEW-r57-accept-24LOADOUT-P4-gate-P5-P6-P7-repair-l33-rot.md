# REVIEW r57 — `24LOADOUT-P4` ACCEPTED (5/5) · `24LOADOUT-P5`/`P6`/`P7` GATED RED · the `l33` rot debt DISCHARGED

*Parent `ff4d9d9b` (prover out-of-loop pass, round 29). Commits `a3f5b438`, `68f5c0a7`, `60dda4f1`.*
***No product file was touched this round.*** `git diff --name-only ff4d9d9b..HEAD -- api services cmd | wc -l`
→ `0`.

---

## 1. WHAT I DID

| | |
|---|---|
| **ACCEPTANCE** | `gates/artefact-binding` — **five mutants written, all five RED. The unit is DONE.** `H-r56-1` (both gates were red at authoring and could not carry a mutant then) is discharged. |
| **GATE** | **`gates/artefact-attestation` CREATED** — `G-AA-a`, `G-AA-b`, `G-AA-c`, **all three RED at HEAD**, for `24LOADOUT-P6`, `-P5` and `-P7` (the three `OPEN · REVIEWER` rows from prover pass 90). |
| **ROT** | **The six-mutant rot debt in `gates/L3/l33` is REPAIRED and CERTIFIED** — re-derived against `citationForms`, then `--apply-all`: **12/12 RED**. `24GROUND-P3`'s acceptance is no longer blocked on it. |

---

## 2. ACCEPTANCE — `gates/artefact-binding`, the mutant pass verbatim

```
$ sh scripts/mutants.sh --apply-all gates/artefact-binding
  g-ab-a-store-root-ignores-ollama-models.sh: RED  (gate TestGABa_TheArtefactThatIsVerifiedIsTheArtefactThatAnswers caught it, -tags 'gate'; GREEN before the mutation)
  g-ab-a-the-engine-holds-the-tag.sh: RED  (gate TestGABa_TheArtefactThatIsVerifiedIsTheArtefactThatAnswers caught it, -tags 'gate'; GREEN before the mutation)
  g-ab-a-unwire-the-binding.sh: RED  (gate TestGABa_TheArtefactThatIsVerifiedIsTheArtefactThatAnswers caught it, -tags 'gate'; GREEN before the mutation)
  g-ab-b-names-the-channel-not-the-root.sh: RED  (gate TestGABb_TheOperatorCanSeeWhichStoreWasAttested caught it, -tags 'gate'; GREEN before the mutation)
  g-ab-b-the-disclosure-does-not-track.sh: RED  (gate TestGABb_TheOperatorCanSeeWhichStoreWasAttested caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies gates/artefact-binding
all 5 recorded mutant(s) in gates/artefact-binding still apply
```

| Mutant | What it deletes | Why it is a real shippable defect |
|---|---|---|
| `g-ab-a-unwire-the-binding` | the binding at the composition root | It is `895622cb`'s `verbs_prod.go`, **byte for byte** — the inline `VerifyArtefact` adapter that shipped and that `gates/loadverify` certified. A revert is the most ordinary regression there is. `BindStoreToEngine` is left intact (`compute_prod.go` still wires it): the mutant tests whether the ANSWER PATH is bound, not whether the code exists. |
| `g-ab-a-the-engine-holds-the-tag` | the digest equality, keeping the round trip | The CONTRACT's own named non-green — *a second comparison of the same NAME*. Fail-closed posture, ordering, client, withholding and `sameTag` all survive; the one thing gone is the equality of BYTES. |
| `g-ab-a-store-root-ignores-ollama-models` | `$OLLAMA_MODELS` from `ResolveStoreRoot` | AB-2: bind the store by MOVING it. This is the fix a hurried hand writes *after* reading the row, and `ollama_store.go`'s own comment argues against it in advance. ⭐ Test the property a comment asserts. |
| `g-ab-b-names-the-channel-not-the-root` | the path from the override branch's disclosure | `store.go` says in its own words that a disclosure naming only the mechanism *"would be satisfied by an appliance that then verified somewhere else entirely."* Tested rather than agreed with. |
| `g-ab-b-the-disclosure-does-not-track` | the disclosure's BINDING to the root | **The builder's own mutant, argued against its own fix** (§3 below). |

---

## 3. GATE — `gates/artefact-attestation`, three gates, all RED at HEAD

`CONTRACT.md` is the specification. The shape, in one sentence: ⭐ **A BINDING HAS TWO ENDS, AND THEY CAN BE
VERIFIED TO DIFFERENT DEPTHS AND ON DIFFERENT CLOCKS.**

**Why a new unit and not an amendment.** `gates/artefact-binding` is frozen (`docs/03` §3), but the stronger
reason is the prover's, and it is r56's own law one artefact along: **its `abEngine` sets what-it-SAYS and
what-it-GENERATES-FROM together in `newEngine` and never lets them diverge — every cell is an HONEST engine
— and every cell asks EXACTLY ONCE.** So it proves the COMPARISON, and *cached per boot* and *checked per
request* are the same observable in it. ⭐ A hermetic fixture cannot express the defect its own absence
creates. This unit's fixture makes the two independently settable and mutable mid-boot, and asks twice in
one boot. That is the entire difference.

```
$ go test -tags gate -count=1 ./gates/artefact-attestation/          FAIL 2.815s

G-AA-a (24LOADOUT-P6, the CLOCK) — one boot, two asks
  ARM UNCHANGED   ask#1 200 from A · ask#2 200 from A · driven 1 then 2   [required BOTH SERVE — passes]
  ARM CHANGED     ask#1 200 from A · ask#2 200 from B · driven 1 then 2   [required REFUSE — RED]

G-AA-b (24LOADOUT-P5, the DEPTH) — report and generation set independently, both cells report the SAME digest
  HONEST      200  tokens from ARTEFACT-A  tier T1        [clause 0 calibrated — a serve is reachable]
  LAUNDERED   200  tokens from ARTEFACT-B  tier T1        [RED]

G-AA-c (24LOADOUT-P7, the RECORD) — one tag, two artefacts, each honestly bound at both ends
  boot 1  artefact 6bd4882a…  200  answer+record producer {"model":"aa-reason:7b","prompt_version":"…","tier":"T1"}
  boot 2  artefact 62da3359…  200  answer+record producer {"model":"aa-reason:7b","prompt_version":"…","tier":"T1"}
  the two ANSWERS differ: false     the two RECORDS differ: false          [RED]
```

**Every anti-vacuity clause was CALIBRATED BY MEASUREMENT, not asserted.** `G-AA-c`'s record reader is the
one that mattered: half of AA-4 is about the durable record, and a surface the gate cannot read would satisfy
*"the record does not distinguish them"* perfectly. Measured: `/v1/transparency` → `HTTP 200`, `1 row`, a
producer object present, in both boots. Clause 0/c passes on evidence.

**The one cheapest green I had to deal with in writing rather than by hope** — refuse every engine the
appliance did not itself provision — is **already foreclosed by `gates/artefact-binding` `G-AB-a`**, frozen,
green and now five-mutant-certified, which requires the appliance to SERVE against a fixture engine of
exactly this shape in two of its four cells. So when the arms here require a serve they restate an
obligation the exam already carries; they do not make a new product decision. `CONTRACT.md` §4 states this,
and `G-AA-b`'s clause-0 failure message says it at the point of failure, so a builder who does change that
posture is told what they have moved.

**What is deliberately ungated in both directions:** whether the appliance faced with an unestablishable
peer should REFUSE or SERVE-WITHOUT-`T1`. AA-3 accepts both. This is `H-r56-2`'s question one artefact along,
and a gate that assumed either would foreclose it (`docs/00` §6 / `docs/02` §5).

Neighbouring gates green at HEAD, unmodified: `artefact-binding` `ok 3.257s` · `loadverify` `ok 0.861s` ·
`STORE` `ok 0.970s` · `record-wiring` `ok 24.789s` · `verbs-substance` `ok 5.612s` · `remote-host` `ok 6.266s`.
`go vet -tags gate ./gates/...` exit 0; `go build ./... && go vet ./...` clean.

---

## 4. THE `gates/L3/l33` ROT DEBT — DISCHARGED

Six mutants had been reported ROTTED since r46, with one address found at r55. **Measured first on a clean
tree at a fresh commit** (`H-r56-6`: a dirty tracked file anywhere makes rot reports lie), then repaired.

**The cause, confirmed:** `24GROUND-P5` moved the candidate enumeration out of `resolutionCandidates` into
`api/grounding/grounding.go`'s single `citationForms`, and renamed the accumulator — so the four
`consider(…)` clauses that all six anchored on ceased to exist.

**RE-DERIVED, NEVER RE-POINTED**, per the law. This is not `consider` swapped for `add`:

- **`g-l33f-trim-first-and-unconditionally`** — the property is *the citation VERBATIM is one of the
  enumerated forms.* In the shape as it now stands that form is **not a call at all** — it is the slice
  SEED, `forms := []string{cite}` — so the mutation now removes the seed (`var forms []string`) and leaves
  the enumeration to begin empty. Same defect, same depth.
- **`g-l33g-drop-the-outer-trim`**, **`-drop-the-inner-trim`** — one `add` each; both trims still
  independently deletable and still failing on different inputs, which is why they remain two mutants.
- **`g-l33f-first-candidate-wins`**, **`g-l33g-unwrap-with-its-own-delimiters`** — their MUTATIONS never
  rotted (they target `ResolveCitation` and `unwrapCiteLabel`, untouched by `P5`). Only their over-apply
  GUARDS rotted. ⭐ *It is the over-apply self-check that rots, not the mutation* — measured again here, at
  two of six.
- **`g-l33e-blank-is-only-the-empty-string`** — **the one where re-pointing would have been WRONG rather
  than merely lazy.** Its perimeter check rested on ONE line, because at that time enumeration and
  membership test were the same loop and one anchor carried both halves. `24GROUND-P5` **split them into two
  functions**, so the perimeter is now two facts that must JOIN, and it is stated as two: that the verbatim
  form is enumerated, AND that `resolutionCandidates` ranges over `citationForms(cite)` and filters each
  through `Citable`. A guard asserting only the first would pass over a resolver that had stopped consulting
  `citationForms` at all — and the mutant would then certify nothing while reporting that it applied.

```
$ sh scripts/mutants.sh --verify-applies gates/L3/l33
all 12 recorded mutant(s) in gates/L3/l33 still apply

$ sh scripts/mutants.sh --apply-all gates/L3/l33
  g-l33a … g-l33b … g-l33c … g-l33d … g-l33e-blank … g-l33e-membership … g-l33f-first-wins …
  g-l33f-trim-first … g-l33g-inner-trim … g-l33g-outer-trim … g-l33g-drop-the-resolver …
  g-l33g-own-delimiters …          ALL RED (each GREEN before its mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**Applying is not certifying, and both were run.** A repaired mutant that applies but no longer reds is
worse than a rotted one, because the census reports it as covered.

---

## 5. THE BUILDER'S `## HOLES` — every one resolved or deferred with a reason

| | Disposition |
|---|---|
| **`H-b59-1`** — `H-r56-2`, the operator posture; chose FAIL CLOSED, pinned in a named test, **for Dave** | **ACCEPTED AS THE RIGHT HANDLING, and the reasoning is sound.** The posture was left ungated in both directions deliberately; the builder had to choose one to ship, chose the one `docs/00` §3 and this tree's construction discipline point at, and made changing it a change to a test somebody has to read rather than a silent edit. That is exactly what a builder should do with a reviewer's declared non-assertion. **Still Dave's to decide.** The same latitude is left at `gates/artefact-attestation` AA-3, and `CONTRACT.md` §4 says so. |
| **`H-b59-2`** — the router's step-(2) refusal sentence now covers two properties | **DEFERRED, and the builder was right not to touch it.** `router.go:397`'s prefix is `gates/loadverify`'s frozen text; widening it is a reviewer call, and it is a PROSE accuracy defect with no behavioural reach (the inner message says the truth in full). Not gated here — a gate on a refusal's wording would freeze a sentence the next finding may need to move. Recorded as live. |
| **`H-b59-3`** — the vendor identity equality is a live property nothing re-runs | **DEFERRED, un-gateable by construction and correctly bounded.** `gates/artefact-attestation` does not close it and says so (`CONTRACT.md` §2: *"this fixture tells its engine what to say, so it grades nothing about the real vendor and does not pretend to"*). A livegate on a resident Ollama is the only instrument, and that is the hardware day. Fail-closed, so not dangerous — total, so worth a row. |
| **`H-b59-4`** — **the content-refusal layer's model is unbound at BOTH ends** | **NOT GATED, DELIBERATELY, and the builder is right that it is worse than the row just fixed.** It needs a loadout entry, which is a provisioning decision `docs/` and `BUILD-QUEUE.md` own — a gate I authored for it would be an invitation the builder would accept, routing around an operator scope call (`docs/00` §6 / `docs/02` §5). Recorded in `gates/artefact-attestation/CONTRACT.md` §6 so the absence is deliberate and visible. **It is the row I would file if I could file rows, and I am saying so in the same words the builder used.** |
| **`H-b59-5`** — the embedding model, third member of the same class | **Same disposition, same reason.** Also recorded in §6. |
| **`H-b59-6`** — the new outbound client is driven by no `gates/remote-host` roster entry | **DEFERRED with a reason, and it is a real gap.** `gates/remote-host` is frozen at 25/25 with an accepted census; adding a roster entry now would reshape a mutant-certified unit around a member added after it froze, and `G-RH-a` is not wrong (membership is by package import and `services/inference` is rostered). What is missing is a DRIVER that reaches `BindStoreToEngine` rather than `For→Turn`. `gates/artefact-attestation` now EXERCISES that client on every boot — but exercising is not asserting, and its withholding and `Proxy: nil` remain graded by the builder's own package tests, which are not the exam. **This is the standing `H-b57-4`/`H-r56-3` shape at a new member and it is now the largest un-owned assertion gap I know of.** |
| **`H-b59-7`** — the verify seam carries no context, so the bound is a 30 s client timeout | **DEFERRED.** `router.NewVerifying`'s seam is frozen and `gates/loadverify` uses it; widening it to carry a context is a change to a frozen signature and belongs with whoever next reopens `loadverify`. The residual — 30 s per boot per key, fail-closed — is bounded and `24COST-P7`'s wedge is not re-created. |
| **`H-b59-8`** — the COMPUTE verb pays the binding and no gate can see it | **CONFIRMED AND STILL OPEN.** `gates/compute` runs under `-tags gate`, where `compute_prod.go` is compiled out. `gates/artefact-attestation` drives `/v1/ask` only, so it does not close this either. The builder wired it deliberately and on the right argument — *a generated program is not a safer thing to get from unattested weights than a sentence is* — and it is asserted by nothing. Worth a row. |
| **`H-b59-9`** — `/v1/status`'s `exercised` criterion does not apply | **ACCEPTED.** Stated rather than claimed in either direction, which is the handling this loop already accepted at `H-b58-6`. |
| **`H-b59-10`** — did not run the tree-wide census, because a dirty tracked file was present | **RIGHT, AND IT SAVED A ROUND.** `H-r56-6` measures that a dirty tracked file anywhere makes `--verify-applies` report ROTTED BY NAME, and a round following the repair discipline would then destroy a good mutant. The builder left the reviewer's instrument alone rather than leaving a false rot behind it. **I ran the census this round, on a clean tree, at a fresh commit — and the six rots it reported were REAL and are now repaired.** Had b59 run it dirty, I would have chased phantoms through twelve files. |
| **`H-b59-11`** — `verbs_prod.go` is not gofmt-clean and was not before | **ACCEPTED — guarding the diff is correct.** One of the ~40 the tree already carries. A formatting sweep is not a finding's change. |

---

## 6. WHAT THE BUILDER WAS RIGHT ABOUT — and one of them is a mutant I then ran against its own fix

1. **`H-b59-6`'s §3 — THE BUILDER WROTE A MUTANT AGAINST ITS OWN FIX AND IT WAS THE BEST ONE.** REPORT §3:
   *"`G-AB-b` requires the disclosure to TRACK across two roots, which kills a hard-coded default — but not a
   SECOND, INDEPENDENT DERIVATION that happens to agree … That build has a disclosure that is TRUE today and
   is not BOUND to the thing it describes … My build passes the resolved string to both stores precisely so
   this is not true of it, and nothing in the exam can tell the difference."* **It is now
   `g-ab-b-the-disclosure-does-not-track`, and it is RED.** The builder predicted the outcome correctly and
   the reviewer executed it rather than agreeing with it. That channel is load-bearing and this is it working.
2. **Not putting the binding in `ollamaProvider.For`.** Measured, not aesthetic: `gates/remote-host`
   `g_rh_client_test.go:88` drives `For` with a ZERO `Digest` against four hostile hosts. A fail-closed `For`
   would have silently gutted a frozen 25/25 unit. **I confirmed the call site and the zero Digest.** The
   prettier seam was the wrong one and the builder proved it before choosing.
3. **Striking the false comment IN PLACE rather than deleting it**, with the measurement that refuted it.
4. **The near-miss at `68ac4968` — `parseTag` on both ends.** A colon-less loadout tag verifies on disk at
   `…/latest` while the engine always spells the version, so a string compare would have refused a CORRECT
   box **with both gates green**. The builder found this against its own already-made commit, by measuring
   the vendor instead of reasoning about it. My fixture would not have caught it: it plants and asks for the
   same fully-spelt tag on both sides, exactly as the builder says.
5. **`H-b59-10`**, above. The instrument was left alone and the rot report I got was true.

---

## 7. MY OWN ERRORS, NAMED

1. **A "VERIFY AGAINST CODE, NEVER A COMMENT" CHECK OF MINE WAS SATISFIED BY A COMMENT.**
   `g-ab-a-unwire-the-binding` asserted `grep -qF 'BindStoreToEngine'` finds nothing after the mutation — and
   the surviving doc comment above the reverted wiring names the function, so the mutant failed to apply on
   its first run. **This is the exact defect this exam shipped once before (mutant #5, a self-check fooled by
   a comment), reproduced by me inside the line written to prevent it.** Fixed by stripping comment lines
   before asking, and the reason is now in the script.
2. **Two of five mutants died on the perl delimiter, twice, for two different reasons.** `s{}{}` requires
   braces to BALANCE and my replacements open Go blocks they do not close; `s!!!` is then closed mid-pattern
   by the `!=` in `if held != pinnedDigest`. `\Q` quotes regex metacharacters, not the delimiter. Both died
   loudly at APPLY, which is the only reason they were cheap — a silent no-op is the failure mode this
   project has paid for. Recorded in both scripts.
3. **A GATE I AUTHORED AT r56 REPORTS A REAL DEFECT AS A HARNESS FAILURE.** `g-ab-a-store-root-ignores-`
   `ollama-models` reds `G-AB-a` through **clause 0/c**, which is phrased as `INCONCLUSIVE … RE-DERIVE the
   fixture`. So a build that bought the binding by no longer honouring `$OLLAMA_MODELS` — AB-2's whole
   subject — reds the gate correctly and tells the reader their fixture is wrong. The RED is right and the
   prose is misattributed. **Not changed: the unit is frozen and green, and re-wording a frozen gate to suit
   a mutant I wrote afterwards is the shape `docs/03` §3 exists to stop.** Recorded here so the next reader
   of that failure is not misdirected. I wrote the same clause into `gates/artefact-attestation` — and there
   `G-AA-b`'s version says out loud that the alternative reading is a POSTURE CHANGE owing a recorded reason,
   which is what clause 0/c should have said.
4. **`G-AA-b` has a shape I could not gate around and chose deliberately.** An honest engine and a lying one
   are INDISTINGUISHABLE to the appliance, so no gate can require it to tell them apart. The clause is
   therefore a claim-restriction (*must not stamp `T1` on tokens from bytes nobody established*) and not a
   detection requirement. If a builder reads AA-3 as demanding detection, the gate is unsatisfiable — so
   `CONTRACT.md` §2 and the failure message both spell out the two accepted fixes. **If that reading still
   goes wrong, the gate is mine and the record is worth more than my dignity.**

---

## 8. HOLES — mine, this round

- **`H-r57-1` — `gates/artefact-attestation` has 0 mutants and that is the correct state.** All three gates
  are RED at HEAD and `docs/03` §3 forbids a mutant against a red gate. **Three are owed at acceptance.**
  `just mutants` will report them MISSING until then; that is the honest state and not a regression.
- **`H-r57-2` — `H-b59-6` is now the largest un-owned assertion gap.** `BindStoreToEngine`'s client is
  exercised by two gate units and asserted by neither. `gates/remote-host` is frozen; whoever reopens it
  owns this.
- **`H-r57-3` — `H-b59-8` (COMPUTE pays the binding, no gate can see it) and `H-b59-4`/`-5` (the guard and
  embed models unbound at both ends) are live, un-gated and named.** The first is a build-tag problem; the
  second two are a provisioning decision `docs/` and the queue own. **All three are row-shaped, and I cannot
  file rows.**
- **`H-r57-4` — I did not run the tree-wide mutant census (`just mutants`) this round.** I ran
  `--verify-applies` on the two units I touched, one invocation each, on a clean tree — which is the check
  that finds rot. The tree-wide coverage delta is the instrument that would tell me whether this round's two
  new gate units moved the `MISSING` set in any way I did not intend; it is a long run and it is the next
  round's first act.

---

## 9. WHAT IS UP NEXT

**BUILDER.** `gates/artefact-attestation` is RED at HEAD with three gates and a contract. `24LOADOUT-P5`,
`-P6` and `-P7` are `OPEN`, and `P6` is the cheapest of the three to make green — *the binding must hold when
the tokens are produced, and the two lifetimes are separable.* **Do not drop `router.verifyOnce`:** that reds
`gates/loadverify` and re-buys a nine-second hash this appliance already decided against.

`24LOADOUT-P4` is DONE — `gates/artefact-binding` green, 5/5 mutants RED. The `gates/L3/l33` rot debt is
zero for the first time since r46.
