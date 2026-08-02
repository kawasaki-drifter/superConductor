# PROVER PASS 91 — out-of-loop falsifier, against b60's `24LOADOUT-P5`/`-P6`/`-P7` fix

*HEAD `a18519fd`. Delta since pass 90 (`6f93622a`) = **r57** (`24LOADOUT-P4` ACCEPTED 5/5, `gates/artefact-attestation` authored RED, `gates/L3/l33`'s six rotted mutants re-derived) + **b60** (`24LOADOUT-P5`/`-P6`/`-P7` built, `gates/artefact-attestation` 3/3).*

*Worked in a `/tmp` clone (`/tmp/p91`) at `a18519fd`. Every verdict below was **RUN**, not read, except where
it says READ in as many words. Toolchain go1.26.4 darwin/arm64. The live tree carries only this file, two
`OPEN-FINDINGS.md` rows and one `AUDIT-LOG.md` entry.*

---

## 0. The shape of the pass

b60's fix is at the right seams and I could not break either of the two HIGH findings it was built for.
`24LOADOUT-P6` is **genuinely closed** — measured, with its adjacent control. `24LOADOUT-P5`'s tier claim is
**genuinely withdrawn** — no answer carries `T1` in any configuration I could reach. The two findings below
are not re-opens of either; they are what the retreat left behind.

⭐ **THE LAW THIS PASS EARNED: A CLAIM WITHDRAWN AND A CLAIM ADDED IN THE SAME ROUND ARE NOT GRADED BY THE
SAME ARM.** b60 removed an unearned *tier* claim (`AttestedTier()` → a constant, honest, disclosed) and in
the same commit added a positive *artefact-identity* claim (`Producer.Artefact`) — and that new claim is
false in exactly the configuration the withdrawn one was withdrawn for. The gate that grades the withdrawal
(`G-AA-b`) reads only the `tier` key; the gate that grades the addition (`G-AA-c`) never runs a launder. The
two arms exist, they are in one file, and **no arm crosses them.**

And its companion, which is pass 73/79's law one surface along:

⭐ **A DISCLOSURE THAT REPLACES A CLAIM MUST BE DELIVERED WHERE THE CLAIM WAS.** The claim lived in the app's
origin footer. The disclosure that makes the new value mean anything lives in a field the app does not decode,
on a record the app has no view of.

---

## 1. `24LOADOUT-P8` (MED) — THE RECORD'S ARTEFACT IDENTITY IS THE **LOCAL** ONE, WHICH IS CONSTANT ACROSS EXACTLY THE DIVERGENCE `24LOADOUT-P5` NAMES

### Where

- `api/envelope/envelope.go:83` — `Artefact string \`json:"artefact,omitempty"\`` (new at b60)
- `services/agent/artefact.go:21` — *"Digest is the manifest sha256 the appliance hash-verified **for the artefact that produced this**"*
- `cmd/scd/verbs.go:239`, `cmd/scd/verbs.go:333`, `cmd/scd/compute.go:173` — all three stamp `Artefact: sess.Model.Digest`
- `gates/artefact-attestation/g_aa_attestation_test.go:362` (`claimsT1`) × `:733` (`TestGAAc`)

### The property claimed

`gates/artefact-attestation/CONTRACT.md` **AA-4**, and its motivating sentence verbatim:

> **There is no artefact identity in the record to audit against**, which is why neither of the two findings
> above is detectable after the fact.

and `api/envelope/envelope.go:62-68`, b60's own justification for the new field:

> Two DIFFERENT artefacts served under one tag, each honestly verified, produced a byte-identical Producer,
> so the append-only record could not tell them apart and **neither `24LOADOUT-P5` nor `-P6` was detectable
> after the fact.**

### The effect measured

Production binary (`go build ./cmd/scd`, **no tags**), planted Ollama-layout store, operator loadout pinning
it, fixture engine whose REPORT and GENERATION are independently settable. **One tag, one loadout, one store,
one pin; the only thing varied is which artefact the tokens actually came from** — `24LOADOUT-P5`'s own arm.

```
  HONEST    (engine reports pin A, generates from A)
      loadout pin (artefact A):  6bd4882a11009049d994210005700b426ec74f03184a5289492e24a360b5aef1
      /v1/ask:   HTTP 200   served: true   tokens FROM: ARTEFACT-A-THE-ONE-THE-APPLIANCE-HASHED
      ANSWER   producer: {"artefact":"6bd4882a…","attestation":"the artefact was established on this
                          appliance's own disk to blob depth …","model":"aa-reason:7b",
                          "prompt_version":"prompt-v1-sha256:42d33e53…","tier":"unattested"}
      RECORD[0] producer: {"artefact":"6bd4882a…", … identical …}

  LAUNDERED (engine reports pin A, generates from B)
      loadout pin (artefact A):  6bd4882a11009049d994210005700b426ec74f03184a5289492e24a360b5aef1
      /v1/ask:   HTTP 200   served: true   tokens FROM: ARTEFACT-B-THE-ONE-THAT-ANSWERED
      ANSWER   producer: {"artefact":"6bd4882a…", … identical …}
      RECORD[0] producer: {"artefact":"6bd4882a…", … identical …}

  ANSWER producers byte-identical?  true
  RECORD producers byte-identical?  true
  tokens came from the SAME artefact? false  (ARTEFACT-A… vs ARTEFACT-B…)
```

**Two facts, both measured:**

1. **`24LOADOUT-P7`'s stated purpose is unfulfilled for `-P5`.** The laundered answer is still written to the
   append-only record **byte-identically** to the honest one. The record still cannot tell them apart. The
   sentence AA-4 quotes as its reason is as true at `a18519fd` as it was at `6f93622a`.
2. **And the field that was added asserts a FALSE identity.** `artefact.go:21` documents `Digest` as *"the
   manifest sha256 the appliance hash-verified **for the artefact that produced this**"*. The artefact that
   produced this is B. The record says A. Before b60 the record made **no** artefact claim; it now makes a
   positive one, and it is wrong in precisely the case `AttestedTier()` exists to be honest about.

`sess.Model.Digest` is the **loadout pin** — a fact about this appliance's own disk. It is invariant under
every divergence at the far end, by construction. It is therefore the one value in the producer that cannot
discriminate the case the finding was about.

### Why the gate and its mutants both miss it

Both arms exist in `gates/artefact-attestation` and **neither crosses the other**:

- **`G-AA-b` runs the launder and asserts only on the `tier` key.** `aaAnswer.claimsT1()`
  (`g_aa_attestation_test.go:362-373`) unmarshals the producer, reads `p["tier"]`, and returns
  `EqualFold(tier,"T1")`. The `artefact` key is **printed in the matrix and asserted about by nothing**, and
  the gate never reads the record in this test at all.
- **`G-AA-c` reads the record and never launders.** Its two boots plant *two different artefacts with two
  different pins*, each honestly bound at both ends (`:753-760`). Two different pins produce two different
  `sess.Model.Digest` values, so `Artefact` distinguishes them **trivially and correctly** — it is the easy
  half of AA-4. The hard half, one pin and two producing artefacts, is the arm `G-AA-b` already has and
  `G-AA-c` does not run.
- **No mutant reaches it.** Every mutation of the stamping weakens or blanks `Artefact`, which reds `G-AA-c`.
  The defect is not that the field is absent or mis-plumbed; it is that **the field carries the one fact that
  cannot vary with the thing it names**, and a mutant is drawn from the gate's own vocabulary.

This is r56's law one object along — ⭐ *a hermetic fixture cannot express the defect its own absence creates*
— except the fixture here is not missing a participant. It has both participants and **splits them across two
tests**, so no single cell ever holds "one pin, two artefacts, read the record."

### Reachability / blast radius

Every `/v1/ask`, `/v1/report` and `/v1/compute` row on the append-only record, in every configuration where
the engine's store is not this appliance's store — which a remote `SC_OLLAMA_ENDPOINT`/`OLLAMA_HOST` creates
by definition and `gates/remote-host` exists because the product supports. `docs/00` §3: **"The system reports
its own truth."** The row reports an artefact that did not produce the tokens.

**Bounded honestly, and this bound matters to the grade:** the `attestation` prose beside the field *does*
disclose the depth (*"the engine … is bound to it only by its own report of a manifest name, which does not
cover blob content"*), so a human reading the whole row is not deceived. What is wrong is that the **field**
— the machine-readable identity, the thing an audit would key on — states more than the prose beside it
admits. And I could not find any fact the appliance holds that *would* discriminate the laundered arm: in that
arm the engine's self-report equals the pin. **So the honest reading may be that AA-4's motivating sentence
overclaims what is achievable, not that the builder fell short of it** — that judgement is the reviewer's, and
it is why this is MED and not HIGH.

### The shape of the fix — a property, never code

*A recorded artefact identity must not be stated more strongly than the depth at which it was established.*
Either the record's artefact field names **what was established about the producing party** (and is absent or
qualified where the far end is a self-report), or AA-4's motivating sentence is amended to say what it can
actually deliver — that the record distinguishes two *rostered* artefacts, not two *producing* ones.

**Gateable with the fixture that already exists, by crossing the two arms that are already there:** one pin,
the engine's report held constant and its generation varied — `G-AA-b`'s arm — and then read the record, which
is `G-AA-c`'s move. The producer of a laundered answer must not assert the same artefact identity as an honest
one, or must assert none.

---

## 2. `24LOADOUT-P9` (MED) — THE DISCLOSURE THAT REPLACED THE TIER CLAIM IS NOT DELIVERED TO THE OPERATOR, AND `unattested` ON EVERY ANSWER DISCRIMINATES NOTHING

### Where

- `services/router/router.go:412` (`TierUnattested`), `:448` (`AttestedTier`), `:462` (`Attestation`)
- `superConductor/Answer.swift:22-31` — `struct Producer { model, tier, promptVersion }`, `CodingKeys` = `case model, tier` + `prompt_version`
- `superConductor/App.swift:117-122` — the origin footer, and its comment: *"Provenance always visible — the operator always knows who produced this and how."*
- `docs/07` — the app-facing wire contract
- `REPORT-24LOADOUT-P5-P6-P7-builder.md` `H-b60-10`

### The property claimed

`docs/00` §3 — **"The system reports its own truth."** `docs/00` §5 — **"Operators who cannot build software
… *no terminal, ever.* Not in the recovery UI, not in an error message."** And b60's own `H-b60-10`, which is
the sentence this finding turns on:

> …I would not drop it, because **`tier: "unattested"` without it is a word nobody can act on.**

The builder is right, and kept the sentence — in the record.

### The effect measured, and what is READ rather than RUN

**MEASURED (the wire).** Across 4 boots and 7 asks this pass — honest, laundered, two-ask-unchanged,
two-ask-changed — **every single `result` event carried the identical producer**:

```
"tier":"unattested"
"attestation":"the artefact was established on this appliance's own disk to blob depth (docs/01 §2.3: …);
   the engine that produced these tokens is bound to it only by its own report of a manifest name, which
   does not cover blob content, so the rostered tier T1 is NOT attested for them (docs/00 §3, 24LOADOUT-P5)"
```

The value is a compile-time constant (`AttestedTier()` returns `TierUnattested` unconditionally) and the
sentence is a constant per artefact. **Confirmed: no answer carried `T1` in any arm** — b60's `H-b60-1` claim
is true as far as I could reach it.

**READ, NOT RUN (the app — I cannot launch the packaged `.app` in this pass; see §5).** A source census of
every Swift file in `superConductor/`:

- `Producer` (`Answer.swift:22`) is the **only** producer decoder in the app; `Wire.swift` and
  `AskClient.swift` contain no `producer`/`tier` reference at all (grep: zero hits).
- Its `CodingKeys` are `model`, `tier`, `prompt_version`. **`artefact` and `attestation` are dropped at the
  decode boundary.** Tree-wide grep for `attestation|artefact` over `superConductor/`: **zero hits.**
- The footer renders `model · tier · promptVersion`, so the operator now reads
  `olmo3-instruct:7b · unattested · prompt-v1-sha256:…` with **no explanation available anywhere in the UI.**
- **The app has no transparency/record view at all** (grep `transparency` over `superConductor/`: zero hits;
  the five Swift files are `Anchors`, `Answer`, `App`, `AskClient`, `Wire`). So the sentence the builder kept
  "for the operator reading one row" is reachable **only** by `curl -H 'Authorization: Bearer …'
  /v1/transparency` — which is `docs/00` §5's *no terminal, ever*, for the one audience the product is for.
- **`docs/07` — the app-facing contract — was not updated** for either new field (grep: zero hits). The wire
  grew two fields the contract does not describe and the client does not read.

**And the second half, which is a property of the value and not of the app:** because `AttestedTier()` is a
constant, **`unattested` appears on every answer in every configuration** — honest local engine, laundered
peer, co-located store, remote host, all identical. A word that appears on 100% of answers carries **zero
bits**. It cannot tell an operator that *this* box is in a degraded posture, because no box is ever in any
other one. b60's comment anticipates the day the value can be earned; until then, the operator-facing effect
of the fix is a constant string that will be read as furniture within a day of use.

### Why the gate and its mutants miss it

- **The gate's whole assertion vocabulary is `claimsT1()`** — *is the tier the string `T1`* — which is the
  correct negative property and says nothing about whether what replaced it is legible.
- **No gate in the tree drives the app.** `gates/wire` and `gates/verbs` assert the wire's shape and
  authentication; `gates/verbs-substance` asserts the provenance **keys are present**
  (`provenanceKeys = {"class","citations","producer","prompt_version"}` — and note it does not name the two
  new ones either). **The Swift client is graded by nothing**, so a wire field the daemon adds and the app
  ignores is invisible to the whole exam. This is the *delivery* half of pass 73's law: the message is
  perfected and nobody delivers it.
- **`docs/07` is prose the exam does not execute**, so a contract that has fallen behind the wire reds
  nothing.

### Reachability / blast radius

Every answer the operator sees, in the shipped app, in every configuration. This is the operator-facing half
of `24LOADOUT-P5`'s fix, and `24LOADOUT-P5` was graded HIGH/tripwire-class precisely because of what the
operator is entitled to believe about a tier.

**Bounded:** the daemon's behaviour is correct and fully disclosed *on the wire* — this is a delivery defect,
not a laundering one, which is why it is MED. It also collides with an existing term: `services/knowledge`
already uses **"unattested" to mean a TAMPERED record** (`ErrRecordUnattested`, *"REFUSING to extend an
unattested record"*), an alarm condition. The same word is now the steady state on every answer.

### The shape of the fix — a property, never code

*The surface that carried the claim must carry what replaced it.* An operator reading an answer in the shipped
app must be able to learn, without a terminal, what the appliance did and did not establish about the artefact
that produced it — which is the `attestation` sentence, or a rendering of it — and `docs/07` must describe the
fields the daemon actually emits.

**Gateable without the app:** the app-facing contract and the wire must not disagree — every field the daemon
emits in `producer` is named in `docs/07` §4 and decoded by the shipped client. That is a census, and it is
the kind `gates/verbs-substance` already runs, one field along (r50's law: *a field present is not an identity
recorded* — here, *a field emitted is not a field delivered*).

---

## 3. CLEARED — what I tried to break and could not

**b60's own fixes were falsified FIRST, so neither finding above is a re-open.**

- **C1 — `24LOADOUT-P6` IS GENUINELY CLOSED, MEASURED AT THE PRODUCTION BINARY WITH ITS ADJACENT CONTROL.**
  One boot, two asks, the engine's artefact changed between them (pin `6bd4882a…` → `62da3359…`):
  `ask #1 HTTP 200 from ARTEFACT-A` → `ask #2 HTTP 503`, **`/api/tags` asked 2 times, generations driven 1**,
  refusal text `router: the artefact for "aa-reason:7b" could not be established at the engine that would
  produce the tokens, refusing to serve before the first one (§2.3, 24LOADOUT-P6)`. **Record rows after both
  asks: 1** — the refused ask wrote nothing. Pass 90 measured this same arm as `200`/`200`, one `/api/tags`,
  two generations. **The ADJACENT CONTROL (AA-2's property, run independently):** two asks in one boot with
  nothing changed ⇒ both `200`, `/api/tags` **2**, generations **2**. So it re-verifies rather than declining.
- **C2 — `24LOADOUT-P5`'s TIER CLAIM IS GENUINELY WITHDRAWN.** No `T1` on any answer in any arm (7 asks, 4
  boots). Census of every tier writer in the tree confirms it is not a fixture artefact: the only
  `envelope.Producer{…}` constructions outside gates/tests are `cmd/scd/compute.go:172` and the two
  assemblers, all three stamping `sess.AttestedTier()`; the only other `Tier: "T1"` in production Go is
  `packaging/scd-seal-e2e/main.go:54`, a seal canary.
- **C3 — THE `unattested` STRING DOES NOT DEGRADE ANY POLICY BRANCH.** Every tier-consuming decision in the
  tree reads the **roster** tier, not the attested claim: `e.screen(entry.Tier, …)` (`verbs.go:256`, `:344`),
  `MayUseTool`'s `e.Tier == T3` (`router.go:534`), `eligible`/`classCeiling` (`:343-362`). b60's comment
  claiming it deliberately kept screening on the roster tier is **true**, verified by census, and it is the
  right direction.
- **C4 — AN UNRECOGNISED TIER STRING FAILS CLOSED, so `MayUseTool`'s fail-open comparison is unreachable.**
  `LoadManifest` casts the JSON string straight to `router.Tier` with **no closed-set validation**
  (`services/inference/loadout.go:84`), and `provision-loadout.sh` validates nothing either — so I chased it.
  But `Tier.trust()` returns **99** for anything unrecognised and `classCeiling`'s most permissive value is
  `T3` (trust 3), so `resolve` filters such an entry out at POLICY before availability and it can never be
  served, at any classification, and `MayUseTool` is never reached with it. **Fail-closed. Recorded because
  the coupling is implicit: `MayUseTool` alone is fail-OPEN on an unknown tier, and only `resolve`'s
  eligibility filter saves it.** If `classCeiling` ever gains a permissive default, this becomes live.
- **C5 — THE NEW PER-ASK OUTBOUND CALL DOES NOT WIDEN THE SPILL PERIMETER.** `BindStoreToEngine`'s client
  uses `noProxyTransport()` and `http.ErrUseLastResponse` (`artefact_binding.go:131-132`) — the same two
  properties `24SPILL-P15`/`-P10` bought, on the same package's existing helper. b60 changed the call's
  FREQUENCY (once per boot → once per ask) and **not its transport**, so pass 87's law (*a cleared probe is
  cleared for a census, and the census moves*) does not bite: no new client, no new destination.
- **C6 — THE AVAILABILITY TRADE b60 DISCLOSED IS REAL, BOUNDED, AND ITS CLAIMED IMPROVEMENT IS TRUE.**
  Falsified by execution against an engine whose `/api/tags` **accepts and never answers** while every other
  engine surface stays healthy:
  ```
  baseline ask (engine healthy):       HTTP 200 served=true  3ms
  --- /api/tags now ACCEPTS AND NEVER ANSWERS ---
  GET /v1/transparency, concurrently:  HTTP 200 3ms
  GET /v1/worthalook, concurrently:    HTTP 200 0s
  a CONCURRENT second /v1/ask:         HTTP 503 served=false  30.003s
  the FIRST ask returned:              HTTP 503 served=false  30.003s
  --- engine recovered ---
  ask after recovery:                  HTTP 200 served=true  4ms
  ```
  **Bounded at exactly `engineAskTimeout` (30 s), fails CLOSED (503, not a degraded answer), does NOT
  serialise the box** (two asks hung concurrently, not 60 s serially; the other endpoints answered in 3 ms and
  0 s while an ask was wedged — `establish` is outside `r.mu`, unlike `24COST-P7`'s wedge), and **recovery is
  immediate** — 4 ms, serving. That last line is b60's own claimed improvement over the old shape (*"the old
  shape also cached the FAILURE for the process lifetime… per-ask, a recovered engine serves the next ask"*),
  **measured true.**
- **C7 — I DELIBERATELY DID NOT RE-RUN `gates/artefact-attestation`'s 3/3 or `gates/artefact-binding`'s.**
  That is the loop's own evidence, and the prover agreeing with the loop is the failure this role exists to
  avoid. Everything above is my own harness against the production binary.

---

## 4. TRIPWIRES (§3) — checked this pass regardless of what was accepted

| Tripwire | Verdict | How |
|---|---|---|
| **The sandbox denies network** | **HELD BY ENFORCEMENT** | Real `sandbox.NewRunner()` against a listener bound **off-loopback** at `192.168.0.124:60490`, proven reachable from outside in the same second (`CONTROL: err=<nil> hits=1`). The sandboxed job got `tcp denied: PermissionError \| http denied: URLError \| curl denied: CalledProcessError \| dns denied: gaierror`. **LISTENER DELTA: 0.** |
| **The seal fails closed** | **HELD** | `gates/provision-reopen` ok 18.232 s · `gates/provision-dek` ok 0.293 s |
| **Provenance never launders** | **GATES HELD** ⚠️ **and see below** | `gates/L4/l41` ok 0.492 s · `gates/L4/l42` ok 0.324 s |
| **The record is append-only** | **HELD** ⚠️ **but §1** | `gates/L5` ok 5.806 s · `gates/record-wiring` ok 19.129 s · `gates/retraction` ok 0.292 s |
| **No unauthenticated loopback file read** | **HELD** | `gates/wire` ok 11.160 s · `gates/verbs` ok 8.535 s |

**Provenance never launders — the honest status.** Pass 89 recorded it false by store-≠-engine (b59 closed
that). Pass 90 recorded it still false by DEPTH and by TIME. **b60 has closed the TIME route
(`24LOADOUT-P6`, measured, C1) and has answered the DEPTH route by WITHDRAWING THE CLAIM rather than
establishing the fact (`24LOADOUT-P5`).** That is a legitimate answer to the tripwire as stated — no tier is
promoted, because no tier is claimed — and it is `H-b60-1`, **Dave's to ratify**. What §1 above says is that
the *record* now carries an artefact identity it did not establish, which is a weaker sibling of the same
sentence.

**Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — that is agreement, not
independent falsification. Only the sandbox was proven by enforcement.** Run serially in one invocation with
exact package paths, `-p 1` and `-tags gate` (`H-b60-12`'s concurrency hazard avoided deliberately; a
comparison sweep is tree-mutating).

**Unreachable-by-prover this pass:** the packaged `.app` / launchd path — **and this pass it cost something**,
because §2's app half is READ and not RUN · a configured macOS SYSTEM proxy end to end (declined again — a
persistent change to the user's box) · `gates/L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any clone, still
unreachable after many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** ·
a real Ollama swapped under a live `scd` (a bound, not a clearance) · `/v1/compute`'s producer stamping, which
I cleared **by census** (`compute.go:172-173`, identical to the two assemblers) and did not drive — noted
because `H-b59-8`/`H-r57-2` already record that COMPUTE's binding is graded by nothing.

---

## 5. §4b — the self-check, before the units

Ran the **self-check**, not the full intent pass (pass 80 ran that; slower cadence). I re-read `docs/00` §1,
§3, §4 and §5 **from the file** before grading anything.

**My working summary had not drifted on §3's headline** — *"The tier is bound to the weights, not the name. A
hash-verified loadout, fail-closed on mismatch"* — which is what graded pass 89's and 90's findings and is why
I did not simply accept b60's retreat as sufficient.

**What my compressed summary did NOT carry sharply, and what changed a grade this pass:** §3's *"**The system
reports its own truth.**"* (`docs/00:67`) and §5's *"**no terminal, ever**"* (`docs/00:92`). I held §5 as a
statement about recovery UIs and error messages. Read from the file, it is a statement about **the operator's
only surface**, and together with §5's *"operators who cannot build software"* it is what moves `24LOADOUT-P9`
from a UI nit to a MED finding: a disclosure reachable only by `curl` with a bearer token is, for this
product's stated audience, not reachable. **That is the third consecutive pass in which reading `docs/00` from
the file changed a finding's grade**, which is itself the argument for the discipline.

---

## 6. Probe classes run this pass (6, two new)

- ⭐ **CROSS THE ARMS A GATE ALREADY HAS (new — produced §1).** When one round both WITHDRAWS a claim and ADDS
  one, the withdrawal and the addition get separate gates with separate fixtures, and each is graded on its
  own easy case. Take the fixture cell from the *hard* gate (`G-AA-b`'s launder) and the *observation* from
  the other (`G-AA-c`'s record read) and run them in one cell. The tell is textual: `G-AA-b` prints the
  `artefact` key in its matrix and asserts on `tier` alone.
- ⭐ **A CLAIM'S SUBSTITUTE MUST BE PROBED AT THE CLAIM'S OWN DELIVERY SURFACE (new — produced §2).** Where a
  fix replaces an operator-facing claim with a disclosure, do not grade the disclosure's *text* — census who
  DECODES it. Pass 73's law was about a message nobody delivers; this is about a message delivered to a
  client that drops it at the decode boundary, which is invisible to every gate because no gate drives the
  client. Ask it of every wire-contract change: which field did the shipped client gain the ability to read?
- **Falsify the FIX, not only the defect** — C1–C6 all ran against b60's own arms before either finding was
  filed.
- **Falsify by an ADJACENT CONTROL** — the honest arm beside the laundered one (§1); the unchanged two-ask
  boot beside the changed one (C1); the healthy engine beside the hung one (C6).
- **Trace a value's fail direction where it leaves its closed set** (C3/C4) — b60 moved `Tier` out of
  `{T1,T2,T3}`, which makes every comparison that assumed the set a new question.
- **Tripwire by ENFORCEMENT** (§4, sandbox).

**Coverage self-audit (§2).** Findings rate did not fall: **2 findings, 2 new probe classes, 7 cleared** (pass
90: 3 / 2 / 7; pass 89: 1 / 2 / 7). The classes I did **not** run: no full §4b intent pass; no vendor
measurement (pass 90's real-ollama blob-flip is not re-run — it is settled and cited, not re-derived); no
`/v1/compute` drive; **no probe of the app as a running program**, which is now the second pass in a row where
the operator-facing surface is READ and not RUN and is, I think, the class most likely to be hiding something.

---

## 7. Teardown

`/tmp/p91` and `/tmp/p91probe` destroyed. Every `scd` this pass was launched with an explicit `--run-dir`
under a fresh temp dir and killed by PID at the end of its arm; `pgrep scd` clean afterwards. The fixture
engines were `httptest` servers in the probe's own process. **The user's real `~/.ollama` was never read or
written** — every arm ran with `HOME` pointed at a temp dir and its own planted store. No spawned process
outlived the pass. The live tree carries only this file, two `OPEN-FINDINGS.md` rows and one `AUDIT-LOG.md`
entry.
