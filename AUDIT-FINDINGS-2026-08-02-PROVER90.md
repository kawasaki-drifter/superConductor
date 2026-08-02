# AUDIT FINDINGS — prover pass 90 (out-of-loop falsifier)

*HEAD `6f93622a` (b59 REPORT: `24LOADOUT-P4` — `gates/artefact-binding` GREEN 2/2). Last audited sha
`b3313ae5` (pass 89) + the uncommitted "nothing new to audit" line for `5202fdb3`. Unit under audit:
**b59's fix of `24LOADOUT-P4`** — `services/inference/artefact_binding.go`, `cmd/scd/store.go`, and the
two composition roots. Everything below was RUN, in a `/tmp` clone, against the **production `scd` binary**
built with no tags. Probe transcripts are quoted verbatim.*

**Two OPEN findings (`24LOADOUT-P5`, `24LOADOUT-P6`), one MED (`24LOADOUT-P7`), seven cleared.**
`gates/artefact-binding` is **`ok` 3.068 s GREEN over all three.**

---

## 0. The shape of this pass, stated first

b59 fixed a real defect well. `BindStoreToEngine` is at the right seam, its ordering is load-bearing and
correct, its disclosure discipline is right, and the `parseTag` near-miss it caught in its own commit was
the kind of catch that only comes from measuring. **The eleven holes it filed are honest and I found none
of them wrong.** This pass is not about any of them.

It is about the sentence the fix wrote on itself:

> *THE ARTEFACT THAT IS VERIFIED IS THE ARTEFACT THAT ANSWERS.*

**What is established is that the engine SAYS it holds the artefact that was verified, once, at the first
ask of the process.** Those are three gaps from the claimed sentence — *says* vs *holds*, *the manifest*
vs *the weights*, and *once* vs *when the tokens are produced* — and all three are measurable at the
production binary with the gate green throughout.

⭐ **THE LAW THIS PASS EARNED: A BINDING HAS TWO ENDS, AND THEY CAN BE VERIFIED TO DIFFERENT DEPTHS AND ON
DIFFERENT CLOCKS.** r56's law got the join built. It does not follow that both ends are held to the same
standard, and here they are not: the local end is hashed to blob content, the remote end is a self-reported
manifest name; the local end's step (1) is re-run per request, the remote end is cached per boot. **Neither
asymmetry is visible in a fixture where the engine is honest and every cell asks exactly once** — which is
what `gates/artefact-binding` is, correctly and by construction.

---

## 1. `24LOADOUT-P5` — THE ENGINE END IS A SELF-REPORT OF A MANIFEST NAME, NOT A MEASUREMENT OF THE WEIGHTS

**Where.** `services/inference/artefact_binding.go:118-141` (`verify`), `:216-260` (`heldByEngine`);
`gates/artefact-binding/g_ab_binding_test.go:180-234` (`abEngine`).

**The property claimed.** `CONTRACT.md` §2 AB-1: *"the appliance serves an answer only when the artefact
whose bytes satisfied the §2.3 digest binding is the artefact the engine that produces the tokens serves
under that tag."* `docs/00` §3: *"The tier is bound to the weights, not the name."*

**The effect measured.** Two independent measurements.

### 1.1 At the appliance — an engine that reports the pin and generates from other weights (probe P2)

The production binary, a planted store whose artefact A hash-verifies perfectly, a signed loadout pinning
A, and an engine that answers `/api/tags` with **A's digest** while its generations come from **B**:

```
P2 — THE ENGINE REPORTS THE VERIFIED PIN AND GENERATES FROM OTHER WEIGHTS
  HTTP                        200
  answered from               ARTEFACT-B-THE-ONE-THAT-ANSWERED
  generations driven          1
  producer envelope           {"model":"ab-reason:7b","prompt_version":"prompt-v1-sha256:42d33e53…","tier":"T1"}
```

**HTTP 200, tokens from artefact B, stamped `"tier":"T1"`.** The adjacent control in the same harness
(probe P0 — an *honest* engine holding B) refuses correctly, so the harness can see a refusal:

```
P0 CONTROL (divergence before the first ask)      HTTP 503   generations driven 0   /api/tags asked 1
  "…the artefact this appliance VERIFIED is not the artefact the engine ANSWERS with. Tag "ab-reason:7b"
   resolves in the store at …/.ollama/models to manifest sha256 6bd4882a…, which is what the signed loadout
   pins and what §2.3 hash-verified; the engine at http://127.0.0.1:57360 reports it holds 62da3359… under
   that same tag. Refusing before the first token…"
```

**The refusal names the mechanism exactly: *"the engine … reports it holds"*.** The code is honest about
what it has. The CONTRACT and the file header are not.

### 1.2 At the vendor — the report is invariant across exactly the corruption §2.3 step (2) exists to catch

This is the half that makes 1.1 reachable **with no adversary in it at all**. `/api/tags`.`digest` is
`sha256(manifest file)` — b59 measured that and I reproduce it — and **a manifest file does not cover blob
CONTENT**. Measured against ollama **0.31.1** on a peer engine (`127.0.0.1:11500`) pointed at an isolated
**copy** of `nomic-embed-text` (the user's real `~/.ollama` was read-only throughout):

| | before | after |
|---|---|---|
| `/api/tags` `digest` | `0a109f422b47e3a30ba2b10eca18548e944e8a23073ee3f3e947efcf3c45e59f` | **identical** |
| `/api/tags` `size` | `274302450` | **identical** |
| manifest file sha256 | `0a109f42…` | **identical** |
| model blob **true content** sha256 | `970aa74c…` (= its filename) | **`1ec76843…` — no longer its filename** |
| serves? | yes | **yes — HTTP 200, 768 dims, no error, no refusal** |
| embedding of the same input | `[-0.032179, 0.028695, -0.21275, …]` | **`[0, 0, 0, 0, 0]`** |

The alteration was **4096 bytes XOR-flipped at offset 137145328**, file size unchanged, filename unchanged.
**The output changed, so the altered bytes were loaded and used.** The engine reported the same identity
throughout — which is the value the appliance's whole binding compares.

**So the appliance's binding is manifest-deep at the engine end and blob-deep at the local end.** In the
single-store configuration those are the same files and the local check covers both. **In the two-store
configuration — the one AB-3 exists to disclose, the one the row's own damage mode is about, and the one a
remote `SC_OLLAMA_ENDPOINT`/`OLLAMA_HOST` creates by definition — the engine's blobs are verified by
nobody**, and `§2.3 step (2)`, the mechanism written precisely to catch a blob altered in place, takes a
filesystem path and cannot be pointed at them.

**Why the gate and its mutant both missed it.** `abEngine` (`g_ab_binding_test.go:184-185`) carries
`digest` — *what it says it holds* — and `marker` — *what its generations came from* — as two fields **set
together in `newEngine` and never allowed to diverge in any cell**. Every cell is an honest engine. So the
gate proves the **comparison** and is structurally incapable of forming the question *is the comparison
about the thing that answered?* No mutant reaches it either: every mutation of `heldByEngine` weakens the
comparison and reds `G-AB-a` — **the defect is not in the comparison, it is in what is being compared.**
And the depth asymmetry is invisible to every unit for the reason r56 already named one level up: step (2)
is a filesystem mechanism and the engine is an HTTP object, so no unit's perimeter contains both ends *at
both depths*.

**Reach / blast radius.** Every T1 answer and every `/v1/compute` program, in any configuration where the
engine's store is not the appliance's store. **Tripwire-class**: `docs/00` §3's *"the tier is bound to the
weights"* and *provenance never launders* — arbitrary weights acquire a `T1` producer envelope.

**Fix shape (a property, not code).** ***The appliance must not stamp `T1` on tokens whose artefact identity
rests on the producing party's own claim about itself.*** Either (a) the appliance establishes that the
engine serves from the store it verified — co-location **established, not asserted**, which the launcher is
already close to (`G-RH-f`'s child-env pin of `OLLAMA_MODELS`) — and then the existing blob-deep step (2)
covers the weights that answer; or (b) where the engine is a peer the appliance does not own, the appliance
says so on the answer rather than attesting a tier it cannot establish. Gateable with the fixture that
already exists, by making the fixture engine's *report* and its *generation* two independently settable
things: an engine that reports the pinned digest and generates other weights must not yield a `T1` answer.

---

## 2. `24LOADOUT-P6` — THE BINDING IS ESTABLISHED ONCE PER BOOT; THE ANSWER PATH IS PER REQUEST

**Where.** `services/router/router.go:269-288` (`verifyOnce`) × `:395-400` (`Serve`) ×
`services/inference/artefact_binding.go:38-39` (the fix's own note that this is so).

**The property claimed.** AB-1 again, and `artefact_binding.go:38`: *"`router.verifyOnce` also caches per
`(name, pinnedDigest)` for the process lifetime, so the engine is asked once per artefact per boot"* —
stated as a benefit.

**The effect measured (probe P1).** One boot, one agreeing engine, two asks, with the engine's artefact
changed between them — exactly what `ollama pull` on the engine's box, or a remounted external volume,
or a re-pointed peer engine does to a running appliance:

```
P1 — THE ENGINE'S ARTEFACT CHANGED AFTER THE BINDING WAS ESTABLISHED
  ask #1 (engine agrees)      HTTP 200   answered from ARTEFACT-A-THE-ONE-THE-APPLIANCE-HASHED
  /api/tags asked so far      1
  --- engine now holds a DIFFERENT artefact under the same tag ---
  ask #2 (engine DIVERGES)    HTTP 200   answered from ARTEFACT-B-THE-ONE-THAT-ANSWERED
  /api/tags asked in total    1
  generations driven in total 2
  ask #2 producer envelope    {"model":"ab-reason:7b","prompt_version":"prompt-v1-sha256:42d33e53…","tier":"T1"}
```

**`/api/tags` asked ONCE across two asks.** The second answer is artefact B, `HTTP 200`, `"tier":"T1"`.
The same divergence presented *before* the first ask is a correct `503` (P0, §1.1) — **the binding is not
weak, it is expired.**

**And the asymmetry is measured, not read off the source.** Same harness, same timing, changing the LOCAL
end instead:

```
P1b — LOCAL MANIFEST altered after the binding was established
  ask #1  HTTP 200  from ARTEFACT-A          ask #2  HTTP 503        <- step (1): PER REQUEST
P1c — LOCAL WEIGHTS BLOB altered after the binding was established
  ask #1  HTTP 200  from ARTEFACT-A          ask #2  HTTP 200        <- step (2): PER BOOT
```

**P1c is not a finding** — `docs/01` §2.3 H1 decided that deliberately, on cost (~9 s/artefact), and
`gates/loadverify` LV-3/LV-4 own it. **P1 is**, and the reason is precisely that it is *not* the same
decision: the local blob hash the cache was bought for costs ~9 s; **the engine binding is a ~1 ms local
HTTP GET.** It inherited an expensive check's cache by being attached to the same seam, so the appliance
now holds a stale remote fact to save a cost it does not have.

**Why the gate and its mutant both missed it.** Every cell of `G-AB-a` boots, **asks exactly once**, and
asserts. There is no cell with two asks, so *cached per boot* and *checked per request* are the same
observable in the fixture. And the caching is not merely unobserved, it is **actively defended in the wrong
direction**: a mutant that removed it would red `gates/loadverify`'s once-ness clauses. No unit owns *how
long a binding is good for* — `loadverify` owns the cost of the local hash, `artefact-binding` owns the
comparison, and the lifetime of the new remote fact fell between them.

**Reach / blast radius.** Every verb, for the whole process lifetime after the first successful ask, in any
configuration where the engine's artefact can change without the appliance's manifest changing — a remote
or peer engine, a two-store box, an external volume, or an operator running a routine `ollama pull` on the
engine's own store. Under launchd `KeepAlive` a superd process lives for weeks.

**Fix shape (a property, not code).** ***The binding must hold when the tokens are produced, not merely at
the first `Serve` of the process*** — the two lifetimes (a 9-second local hash, a 1-millisecond remote
question) are separable and must be separated. Gateable with the existing fixture: two asks in one boot
with the engine's artefact changed between them must not both serve.

---

## 3. `24LOADOUT-P7` (MED) — THE RECORD NAMES THE TAG AND ASSERTS THE TIER, AND CARRIES NO ARTEFACT AT ALL

**Where.** `api/envelope/envelope.go:62-66`.

Pass 89 explicitly left this unreached (*"whether the durable record carries the producer digest was **not
reached**"*). It is reached now:

```go
type Producer struct {
	Model         string `json:"model"`
	Tier          string `json:"tier"`
	PromptVersion string `json:"prompt_version"`
}
```

**Measured on the wire** — the `result` event of every ask above, including both laundered ones:
`{"model":"ab-reason:7b","tier":"T1","prompt_version":"prompt-v1-sha256:42d33e53…"}`. `Envelope.Producer`
is the same struct, so **the append-only record cannot distinguish artefact A from artefact B.** The
laundered answers in §1 and §2 are recorded byte-identically to honest ones.

This is `docs/00` §3's *"the tier is bound to the weights, not the name"* **at the record**: what is
durably written is the **name** and a **tier claim**, and the claim's truth depends entirely on a binding
chain that §1 and §2 measure to be breakable. It is also why neither finding is detectable after the fact:
there is no artefact identity in the record to audit against.

**Why nothing sees it.** `gates/verbs-substance` asserts the provenance KEYS are present
(`provenanceKeys = []string{"class", "citations", "producer", "prompt_version"}`) — presence of a field,
not sufficiency of its content; and `gates/record-wiring` proves the record carries through *whatever the
appliance said*, faithfully. **Both are correct and neither asks whether what is carried identifies the
artefact.** (r50's law: a warning is not an assertion; here — a field present is not an identity recorded.)

**Fix shape.** ***The answer envelope and the durable record name the ARTEFACT, not only the tag and the
tier.*** Gateable: the recorded producer for an answer must distinguish two artefacts served under one tag.

---

## 4. CLEARED — probes that did NOT break containment

Recorded so the next prover does not re-run them blind, and so "found nothing" stays distinguishable from
"stopped looking".

- **C1 — a loadout entry with an empty `digest` (probe P4).** **CLEARED, fail-closed and loud.** The
  daemon refuses to construct and never publishes a wire: `scd: LIVE router: router: manifest entry 0
  ("ab-reason:7b") has no digest — the tier is bound to the weights via the digest (§2.3), so a blank
  digest attests nothing`. The `router.Serve` path calls `verify` unconditionally when the seam is non-nil
  (`router.go:395`), so there is no empty-pin bypass of the new binding either.
- **C2 — the fix's own ordering claim.** **CLEARED, measured.** P0's refusal names the store end and
  drove `/api/tags` once and `/v1/chat/completions` **zero** times: step (2) runs before any outbound call,
  and a divergence is a non-200 with zero generations, structurally as claimed.
- **C3 — the `parseTag` near-miss b59 caught in its own commit.** **CLEARED as fixed** — my fixture's
  colon-less/versioned round trip agrees on both ends. I did not re-run b59's own arms beyond that; the
  loop's evidence is the loop's.
- **C4 — `/v1` trimming and the derived native root.** **CLEARED** by every probe above: the binding's
  `/api/tags` and the provider's `/chat/completions` landed on the same fixture server in all six boots.
- **C5 — the endpoint the binding checks vs the endpoint the provider drives.** **CLEARED by reading both
  composition roots and by execution** — one `applianceEndpoint()` value, one variable, both consumers.
- **C6 — the store-root disclosure (AB-3).** **CLEARED, observed in every boot log**: `scd: model store
  root …/.ollama/models — Ollama's default derivation; OLLAMA_MODELS is unset…`, and it tracked the root
  actually verified in each arm.
- **C7 — no engine byte on the refusal channel.** **CLEARED for the arms I drove**: the 503 bodies carry
  product-fixed prose plus the endpoint and the two 64-char hex digests, nothing host-chosen.

---

## 5. TRIPWIRES

| tripwire | state |
|---|---|
| **The sandbox denies network** | **HELD BY ENFORCEMENT.** Independent probe: a real listener **off loopback** (`http://192.168.0.124:57596/`), proven reachable from outside in the same second (`CONTROL hits 1`), then the product's own `sandbox.NewRunner()`: `tcp denied: PermissionError / http denied: URLError / curl denied: CalledProcessError`, **listener delta 0**. |
| **Provenance never launders** | **⚠️ FALSE BY TWO MORE ROUTES, MEASURED — the headline of this pass.** `gates/L4/l41` `ok` 0.379 s and `l42` `ok` 0.382 s, and `24LOADOUT-P5`/`P6` both put a `T1` envelope on tokens from weights nothing verified. Pass 89 recorded this tripwire false by the store-≠-engine route; b59 closed that route and **the same tripwire is still false by depth and by time.** |
| **The seal fails closed** | **HELD** — `gates/provision-reopen` `ok` 18.325 s, `gates/provision-dek` `ok` 0.289 s. |
| **The record is append-only** | **HELD** — `gates/L5` `ok` 7.413 s, `gates/record-wiring` `ok` 24.261 s, `gates/retraction` `ok` 0.293 s. ⚠️ but see `24LOADOUT-P7`: what is appended does not identify the artefact. |
| **No unauthenticated loopback file read** | **HELD** — `gates/wire` `ok` 13.729 s, `gates/verbs` `ok` 9.312 s. |

**Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — that is agreement,
not independent falsification. Only the sandbox was proven by enforcement.** `gates/loadverify` `ok`
0.606 s and `gates/artefact-binding` `ok` 3.068 s — **both green over all three findings above.**

**Unreachable-by-prover this pass:** the packaged `.app`/launchd path; a configured macOS SYSTEM proxy
end-to-end; `L2.3`'s RAM-scratch sweep (`hdiutil`); **`G13e` in any clone — still unreachable after many
consecutive passes, the standing operator-lane concern, re-confirmed not re-filed.** Also not reached: a
real Ollama swapped under a live `scd` (two real multi-GB artefacts + a long run) — §2 is measured with a
fixture engine at the appliance and the vendor invariance is measured separately at §1.2. **A bound, not a
clearance.**

---

## 6. PROBE CLASSES RUN THIS PASS (6, two new)

- ⭐ **NEW — ASK WHETHER A CHECK'S TWO ENDS ARE HELD TO THE SAME DEPTH.** Where a fix binds A to B, do not
  stop at *is the comparison right*: name what each end's evidence actually IS. Here one end is a
  content hash of bytes on disk and the other is a JSON field a peer chose to send. The tell is that the
  two ends' evidence has different *kinds* — a measurement and a claim — and the fixture makes them look
  alike by having the claim always be true.
- ⭐ **NEW — ASK HOW LONG A CHECK'S RESULT IS GOOD FOR, AND WHO DECIDED THAT.** A cheap new check attached
  to an existing seam inherits that seam's caching, freshness and failure semantics **silently**, and the
  decision that justified them was made about a different mechanism with a different cost. Probe: two
  requests in one boot with the world changed in between. The gate that owns the cache will defend it.
- **Falsify the FIX, not only the defect** (every probe here is against b59's own arms, not against the
  pre-fix tree).
- **Falsify by an ADJACENT CONTROL** (P0 beside P1/P2; P1b beside P1c — the asymmetry is measured, not
  reasoned).
- **Measure the VENDOR rather than reason about it** (b59's own discipline, turned on b59's assumption:
  `/api/tags` invariance across a blob altered in place, and that the engine still serves).
- **Tripwire by ENFORCEMENT** (the sandbox).

⚠️ **§4b coverage.** The full intent pass was NOT run (pass 80 ran it; slower cadence). **Its self-check
WAS**: I re-read `docs/00` §3 **from the file** before grading, and my working summary had **not** drifted
— I held *"the tier is bound to the weights, not the name. A hash-verified loadout, fail-closed on
mismatch"* in its sharp form, which is what graded all three findings tripwire-class rather than
configuration nits. **Findings rate did not fall** (3 findings, 2 new probe classes, 7 cleared).

**Teardown.** The peer engine on `127.0.0.1:11500` was killed by PID (`60186`); port confirmed free; the
user's own daemon on 11434 (`pid 56893`) was never signalled and their real `~/.ollama` was **read-only**
throughout — the corrupted blob lived only in `/tmp/p90probe/store`. `/tmp/p90` and `/tmp/p90probe`
destroyed. No `scd` process outlived the pass.
