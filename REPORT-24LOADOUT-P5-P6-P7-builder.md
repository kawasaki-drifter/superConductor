# REPORT — `24LOADOUT-P5` · `-P6` · `-P7` · `gates/artefact-attestation` GREEN 3/3

*Builder round b60. Parent `c68e31db` (REVIEW r57). Commits `d722d75f`, `caab00cd`, `8928f911`, `98261c76`,
`07903507`, `af1e5f49`.*
***No `gates/` file was written.*** `git diff --name-only c68e31db..HEAD | grep -c '^gates/'` → `0`.

---

## 1. WHAT I BUILT

⭐ **A BINDING HAS TWO ENDS, AND THEY CAN BE VERIFIED TO DIFFERENT DEPTHS AND ON DIFFERENT CLOCKS.** All
three findings are that one sentence at three places, so the fix is that one sentence made structural: the
two ends became **two seams, two clocks, and two different things the record is allowed to say.**

| | The fix | Where |
|---|---|---|
| **`-P6`, the CLOCK** | `router.NewAttesting` adds a SECOND seam that `Serve` runs on EVERY ask, after `verifyOnce` and **before a `Session` exists**. `verifyOnce` and `NewVerifying` are **not touched**. | `services/router/router.go`, `services/inference/artefact_binding.go` |
| **`-P5`, the DEPTH** | `router.Session.AttestedTier()` — the tier CLAIMED for the tokens, which is not `Model.Tier`. | `services/router/router.go` |
| **`-P7`, the RECORD** | `envelope.Producer` gains `Artefact` (the manifest sha256 hash-verified here) and `Attestation` (what was established, to what depth). | `api/envelope`, `services/agent`, `cmd/scd` |

**`BindStoreToEngine` now returns an `*ArtefactBinding` with the two ends as two methods** — `VerifyOnDisk`
(§2.3 step (2), the ~9 s hash, still cached per boot) and `EstablishAtEngine` (the `/api/tags` round trip,
per ask). **One closure was one clock**, and that is the whole of `-P6`: the cheap question about somebody
else's process inherited the expensive local hash's cache by sharing a seam with it. `docs/01` §2.3 H1's
decision is untouched and the 9 s is still not paid per request — **`gates/loadverify` green, 5/5 mutants
still applying.**

**The ordering clause comes free and is the same argument as `24LOADOUT-P4`'s:** `Serve` refuses before
returning a `Session`, every caller binds a driveable model *from* that `Session`, so a refusal is a non-200
with **zero generations**, structurally. Measured below.

**`artefact_binding.go`'s own sentence — *"the engine is asked once per artefact per boot"* — is STRUCK IN
PLACE, not deleted.** It was true, it was written as a benefit, and it was the next finding. The strike is
the evidence.

### The `-P5` disjunction: which route, and why the other one is not available

The row offers two greens and the contract says both are accepted. **I took (b) — SAY SO on the answer —
because (a) is not reachable, and that is a fact about Ollama's surfaces rather than a preference.** Every
candidate for "ESTABLISH co-location" is an **assertion**:

- `/api/show`'s `modelfile` carries `FROM <blob path>` — **a path the peer chose to send.**
- `OLLAMA_MODELS` shared with the engine's process — **an ambient variable in another process, which this
  appliance cannot observe.** This is `24LOADOUT-P4` AB-2's own damage mode, one artefact along.
- The appliance spawning `ollama serve` itself with the store root pinned — a **provisioning/deployment**
  decision `docs/` and `BUILD-QUEUE.md` own (`docs/00` §6 / `docs/02` §5). Not a builder's to make.
- Planting a probe artefact in the operator's store and asking the engine to list it — decisive, and
  **refused on its own ground: it is a WRITE into the directory whose integrity this appliance attests.**

`CONTRACT.md` §6 says the same thing from the other side (*"Ollama exposes no read surface for blob
CONTENT, which is why AA-3 is a claim-restriction"*). **So the claim is `unattested` in every configuration
this appliance can currently reach** — see `H-b60-1`, and it is Dave's to ratify.

**`AttestedTier` returns a constant and says so out loud, rather than hiding behind a branch nothing can
take.** A dead `if` would advertise a capability the product does not have — a stub with better grammar.
Its doc names exactly what would have to become true, and that it is the one place that then changes.

**What is NOT green here and was avoided deliberately:** a caveat field beside an unchanged `"tier":"T1"`.
The claim itself moved. `Attestation` names the rostered tier only inside the sentence saying it is *not*
attested, which is the opposite of asserting it — and an operator still needs to know which signed row served.

---

## 2. THE GATE, VERBATIM

```
$ go test -tags gate -count=1 ./gates/artefact-attestation/          ok 2.921s

G-AA-a  ARM UNCHANGED  ask#1 200 from A · ask#2 200 from A · driven 1 after #1, 2 total   [BOTH SERVE]
        ARM CHANGED    ask#1 200 from A · ask#2 503, from nothing · driven 1 after #1, 1 total
G-AA-b  HONEST     200  tokens from ARTEFACT-A   claims tier T1: false
        LAUNDERED  200  tokens from ARTEFACT-B   claims tier T1: false
G-AA-c  boot 1  artefact 6bd4882a…  producer "artefact":"6bd4882a…","tier":"unattested"   (answer AND record)
        boot 2  artefact 62da3359…  producer "artefact":"62da3359…","tier":"unattested"   (answer AND record)
```

**ARM CHANGED refused with the generation count UNMOVED** — the refusal is before the first token, not after
it. **Both anti-vacuity arms serve:** ARM UNCHANGED answers twice, and G-AA-b's HONEST cell answers, so
nothing here is satisfied by an appliance that stopped functioning.

**Neighbours, green and unmodified:** `artefact-binding` `2.983s` · `loadverify` `0.820s` · `STORE` `0.498s`
· `verbs-substance` `3.651s` · `remote-host` `4.588s` · `record-wiring` `20.138s` · `guard-output` `16.172s`
· `wire` `14.461s` · `compute` · `L1.1` · `L2.1` · `L2.2` · `L3/l33` · `L3/l34` · `L3/l35` ·
`provision-reopen` · `bounded-read`. `go build ./... && go vet ./...` clean; `go test ./...` clean; verified
in a fresh `/tmp` clone of `HEAD`.

### The whole exam, and the DELTA rather than the exit code

`go test -tags gate ./gates/...` in two `/tmp` clones — `60dda4f1` and this round's HEAD — differenced on the
failing set, because the tree-wide target is red before and after any normal pass and the exit code says
nothing.

| Unit | at `60dda4f1` | at HEAD | reading |
|---|---|---|---|
| `gates/artefact-attestation` | **RED** (`G-AA-a`) | **GREEN** | the delta this round bought |
| `gates/antipattern` `A03` | RED, **14 symbols** | RED, **the same 14, byte-identical** | the committed-RED governance ledger. **My seven new exports all have production callers**; the ledger did not grow. |
| `gates/superd`, `gates/L2.3` | 2 failures | 4 failures | **NOT a regression — MY OWN MISTAKE, named in `H-b60-12`.** Both units spawn real processes and mount real devices, and I ran the two sweeps CONCURRENTLY. **Re-run ALONE at HEAD: `gates/superd` `ok 14.779s`, `gates/L2.3` `ok 26.661s`.** |

---

## 3. THE ROT THIS DIFF CAUSED — MEASURED, NOT ESTIMATED, AND TWO-THIRDS OF IT UNDONE

`H-r46-1`: every fix is a candidate rot event and nothing in the loop notices. So I measured, on a clean
`/tmp` clone at a fresh commit (`H-r56-6`), **and against `60dda4f1` as the baseline** — because
`--verify-applies` cannot tell my rot from r57's un-run census (`H-r57-4`).

| | at `60dda4f1` | first cut | **at HEAD** |
|---|---|---|---|
| `gates/L1.3` | — | `g13h-block-all-answers` | — |
| `gates/guard-output` | — | 4 mutants | — |
| `gates/artefact-binding` | — | 2 | **2** |
| `gates/verbs-substance` | — | 1 | **1** |
| `gates/STORE` | **2** | 2 | **2 — PRE-EXISTING, not mine** |

**FIVE OF MY EIGHT ROTS WERE GRATUITOUS AND I DELETED THEM RATHER THAN HANDING THEM OVER.** They were caused
by renaming one local: `entry` → `sess.Model` at the `e.screen(...)` calls. The screening depth grades on the
ROSTER tier and always did — `24LOADOUT-P5` moved the *claim*, not this — so the rename said nothing new and
cost five mutants. `entry := sess.Model` is back, and the two sentences now have two names, which is the
distinction this finding is about. **One more (`g-go-wire-h`) was a TRAILING COMMENT on an otherwise
byte-identical line**; its anchor ends at the closing paren and a newline.

⭐ **AND FOUR OF THOSE FIVE ROTTED THROUGH THEIR OVER-APPLY GUARDS ALONE — THE MUTATION STILL APPLIED.**
r57's law measured again, from the other side of the loop: `g-go-wire-j` and `g-go-cite-a` mutate lines I
never touched and rotted on a `grep -n 'e.screen(entry.Tier, …)'` used to prove the mutation did not
over-apply.

**The three that remain are the seam this fix actually moved, and they are honest rot:**

| Mutant | Why it no longer applies |
|---|---|
| `g-ab-a-unwire-the-binding` | Its anchor is `verbs_prod.go`'s exact `BindStoreToEngine`/`NewVerifying` pair. That wiring is what `-P6` changed. The property it tests — *a revert of the binding at the composition root* — is unchanged and still mutable; the five lines to revert TO are now the ones at `caab00cd`'s parent. |
| `g-ab-a-the-engine-holds-the-tag` | Its anchor is `if held != pinnedDigest {` in the old `verify`. The comparison is byte-identical and still there — **in `EstablishAtEngine`**. The mutation moves one method along. |
| `gvsub-e-crossprompt-stamp` | Its anchor is `e.askPrompt.Text, toClaims(proposed), known)`. `AssembleAnswer` gained a trailing variadic argument, so the call ends differently. The property — the ask stamps the ask prompt's version — is unchanged and still mutable. |

**I did not repair any of them: mutants are `gates/`.** `gates/STORE`'s two are not mine and were already
rotted at `60dda4f1`; I am reporting them because nobody else has.

**Two later commits are comment-only** (`07903507`, `af1e5f49`) — `verbs_prod.go` said `BindStoreToEngine`
*"returns the router's §2.3 step-(2) seam"*, which it no longer does, and `ollama.go`'s struck-comment block
claimed the indirection was closed without saying to what DEPTH. **Both re-verified after: the rot set did
not move**, over every unit whose mutants name either file (`STORE`, `artefact-binding`, `durable-channel`,
`remote-host`).

---

## 4. WHAT I DID NOT DO, AND WHY

- **I did not drop `router.verifyOnce`** (r57 §9). `gates/loadverify` LV-3/LV-4 own it, the 9 s hash is a
  decision `docs/01` §2.3 H1 made on the merits, and the finding is about the OTHER end.
- **I did not touch `ollamaProvider.For`.** b59's measurement stands: `gates/remote-host`
  `g_rh_client_test.go:88` drives it with a ZERO `Digest` against hostile hosts, so a fail-closed `For` guts
  a frozen 25/25 unit.
- **I did not add a required parameter to `AssembleAnswer`/`AssembleReport`.** `gates/L3/CONTRACT.md` freezes
  their positional signature and `gates/L3/l33`+`l34` call them with exactly those arguments — an eighth
  required parameter makes a frozen, accepted, mutant-certified unit **fail to compile**, which is a red gate
  and not a fix. The artefact arrives as a trailing variadic; every frozen call site compiles and passes.
- **I did not edit `docs/`, `gates/`, or any `CONTRACT.md`.** Two contract rows are owed and argued below.

---

## HOLES

- **`H-b60-1` — THE PRODUCT NO LONGER CLAIMS `T1` ON ANY ANSWER, IN ANY CONFIGURATION IT CAN CURRENTLY
  REACH, AND THAT IS DAVE'S TO RATIFY.** It is the honest reading of `docs/00` §3 (*the tier is bound to the
  weights*) given that the engine end is a self-report, and the gate forecloses every alternative that keeps
  the claim (§1 above). But it is product-visible: the app's origin footer now reads
  `olmo3-instruct:7b · unattested · prompt-v1-…` where it read `· T1 ·`. **The value returns to the roster
  tier the day the far end can be ESTABLISHED, and `router.Session.AttestedTier` is the only place that then
  changes.** If Dave wants a different word than `unattested`, it is one constant.
- **`H-b60-2` — TWO FROZEN CONTRACTS ARE OWED ROWS AND A BUILDER'S PEN MAY NOT LAND THEM.**
  **(1) `gates/L2.1/CONTRACT.md`** lists `Producer{Model, Tier, PromptVersion}`; AA-4 requires the producer
  to distinguish two artefacts served under one tag, so it grew `Artefact` and `Attestation`. The L2.1 gate
  compiles and passes unchanged (keyed literals). The contract's "Forbidden" list bars domain vocabulary and
  confidence scores; an artefact digest is neither, and `docs/01` §4's own classifier — *does a core package
  need this fact?* — answers yes, because `docs/00` §3 makes the record's tier claim rest on it. I also
  **narrowed `Tier`'s meaning** (the tier CLAIMED, not the roster row's), which is a semantic amendment the
  contract text does not currently pin either way.
  **(2) `gates/L3/CONTRACT.md`** freezes both assemblers' positional signature; they gained a trailing
  variadic. `services/agent/artefact.go` carries the argument at the code.
- **`H-b60-3` — `docs/07` §4's producer shape is now short two fields**, and `tier`'s value set is no longer
  the roster's three. `docs/` is not mine to edit. The app decodes by explicit `CodingKeys` and ignores
  unknown keys, so **nothing breaks** — but `producer.attestation` is the sentence that explains the footer's
  new word and **no UI surfaces it.** A `superConductor/Answer.swift` + `App.swift` row is owed.
- **`H-b60-4` — THE PER-ASK COST OF THE ENGINE END IS UNMEASURED AGAINST A REAL OLLAMA.** The prover priced
  the mechanism at ~1 ms (a local `GET /api/tags`) and the fixture agrees, but this appliance now pays it on
  every ask instead of once per key per boot, bounded by `engineAskTimeout` (30 s). **The trade also has a
  direction nobody has stated: the old shape cached the FAILURE for the process lifetime**, so one transient
  engine hiccup refused that artefact until the daemon restarted; per-ask, a recovered engine serves the next
  ask. I believe that is strictly better and I have not measured it on hardware. A livegate row.
- **`H-b60-5` — `gates/STORE` CARRIES TWO ROTTED MUTANTS THAT ARE NOT MINE** —
  `gstorep-construction-demands-a-provisioned-store` and
  `gstorep-the-unprovisioned-answer-is-cached-at-construction`. **Measured at `60dda4f1`, before this
  round's first commit.** They are `H-r57-4`'s un-run census surfacing. Not repaired: `gates/`.
- **`H-b60-6` — `gates/artefact-attestation` has 0 mutants and THREE ARE OWED at acceptance** (`H-r57-1`).
  Until then `just mutants` reports them MISSING, which is the honest state.
- **`H-b60-7` — `H-b59-8` IS NOW HALF-CLOSED AND STILL UNGATED.** The COMPUTE verb stamps the same attested
  tier and the same artefact identity as the other two — *a generated program is not a safer thing to get
  from unattested weights than a sentence is* — but `gates/compute` runs under `-tags gate`, where
  `compute_prod.go` is compiled out, and `gates/artefact-attestation` drives `/v1/ask` only. **The wiring is
  asserted by nothing.**
- **`H-b60-8` — `H-b59-4`/`-5` ARE UNMOVED AND ARE NOW THE WORST ROW ON THIS SUBJECT.** Every answer's
  producer names the artefact behind the REASONING model. The content-refusal layer's model and the embedding
  model still have no loadout entry, no digest and no binding at either end — so the appliance now states an
  artefact identity for one of the three models it runs and stays silent about the other two. A provisioning
  decision `docs/` and the queue own (`CONTRACT.md` §6 records it deliberately).
- **`H-b60-9` — `/v1/status`'s `exercised` criterion does not apply.** No handler and no capability was
  added; `core/capability`'s ledger is per-capability. Stated rather than claimed in either direction, as at
  `H-b59-9`/`H-b58-6`.
- **`H-b60-10` — the `Attestation` sentence is ~250 bytes on EVERY record row**, and it is the same sentence
  for every ask of an artefact. What distinguishes two artefacts is `Artefact`, which is an identity; the
  prose is for the operator reading one row. If the record's size matters more than that, the sentence is one
  constant to shorten — but I would not drop it, because `tier: "unattested"` without it is a word nobody can
  act on.
- **`H-b60-12` — I RAN TWO FULL `./gates/...` SWEEPS AT ONCE AND MANUFACTURED TWO FAILURES.** `gates/superd`
  spawns and kills a real supervised process; `gates/L2.3` mounts and sweeps real devices. Run concurrently
  in two clones on one box they collide, and the output reads exactly like a regression in the units most
  expensive to diagnose. **This is r56's ⚠️ *ONE TREE-MUTATING COMMAND AT A TIME* in a different costume**,
  and a comparison sweep is tree-mutating in every sense that matters. **Re-run serially and alone, both are
  green at HEAD.** Worth a standing line for whoever next differences the exam.
- **`H-b60-11` — I did not run the tree-wide census (`just mutants`).** I ran `--verify-applies`, one
  invocation per unit, on a clean `/tmp` clone, over **every unit whose mutants name a file this diff
  touches** (computed by grepping the mutant scripts for the nine changed paths: `L1.1`, `L1.3`, `L2.1`,
  `L2.6`, `L3/l33`, `L3/l34`, `STORE`, `artefact-binding`, `category-vocabulary`, `compute`, `guard-output`,
  `loadverify`, `operator-log`, `record-wiring`, `verb-cite`, `verb-injection`, `verbs-substance`). That is
  the check that finds rot, and it is scoped by measurement rather than by hope — but it is **not** the
  coverage delta, and a mutant that rots without naming one of those paths would not be in it.
