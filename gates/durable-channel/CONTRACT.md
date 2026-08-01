# `gates/durable-channel` — WHAT REACHES THE DURABLE DIAGNOSTIC CHANNEL, AND WHO CAN PUT IT THERE: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24SPILL-P6` (MED, HIGH under one named
misconfiguration; prover pass 82; **OPEN · BUILDER — gate first: REVIEWER**). The finding's own text is the
specification; nothing here restates `docs/`.*

---

## 0. THE DISCIPLINE BREACH, DECLARED FIRST

`services/guard` and `cmd/superd` both exist and are long since built, so this unit was authored **after**
the code — the disease `docs/03` §4 exists to prevent. It is authored anyway because the row is live and
routes the gate to the reviewer explicitly. This is the third consecutive round in which that has been true
(`gates/opaque`, `gates/knowledge-spill`, now this), and the pattern is itself worth naming: **a prover
finding is always about code that already exists, so every gate written for one is written after it.** The
mitigation cannot be ignorance; it has to be construction.

**The construction, so it can be checked rather than trusted:**

- **`G-DUR-a` names no mechanism.** It runs the product's own types against a fake model host, captures the
  child's descriptors the way `cmd/superd` captures them, and reads the file. It does not know which logger
  the guard holds, does not assert any log call exists, and does not name `slog`. Any construction that
  keeps the guard host's bytes off the volume is green.
- **`G-DUR-b` names no package.** The package set is `go list -deps` of the supervised child, so a package
  that starts being linked starts being censused with no edit here. What the reviewer *does* write down is
  the small set that is ALLOWED to produce — and that list is the gate's payload, not its input.

## 1. The property, in the finding's own words

> **THERE IS A SECOND LOGGER IN THE PRODUCT AND EVERY SWEEP SO FAR DEFINED THE CHANNEL AS "`cmd/scd`'s
> `log`".** […] **FIX SHAPE (a property, not code): *no bytes originating outside the appliance's own
> source — a model host's response body, a guard model's reply, a subprocess's output — reach the durable
> diagnostic channel unwithheld*; the operator's copy belongs in the HTTP response, which is resolution
> (B).** AND THE HALF THAT MAKES IT MORE THAN A PATCH: **the gate must enumerate the PRODUCERS of
> `runDir/target.log` (every package that can write fd 1 or fd 2 of the supervised child, `log/slog`
> included), not the call sites of one logger** — a producer census is what would have caught this, and it
> is re-runnable.

Two clauses. They fail independently — a package can be censused and still leak, and a leak can be fixed
while an unseen producer arrives — so they are two gates:

| | |
|---|---|
| **`G-DUR-a`** | **THE EFFECT.** No bytes originating outside the appliance's own source reach the durable diagnostic channel unwithheld. |
| **`G-DUR-b`** | **THE CENSUS.** Every package in the supervised child's own build that can write fd 1 or fd 2 is one the reviewer has declared. |

**`b` is not scaffolding for `a`, and this is the part of the row that most deserves to be built rather than
quoted.** Six findings of this class have landed in three passes, in three packages, and every one was found
by a prover writing a fresh canary probe. `a` closes the guard. `b` is the only thing in the exam that would
notice the seventh.

## 2. Why this is a unit and not a clause bolted onto `gates/operator-log`

`gates/operator-log` owns the channel's **delivery** (`G-OPLOG-a`, `-b`, `-d`) and one **payload**
assertion (`G-OPLOG-c`), and it is the right shape for both. It is the wrong shape for these:

- **`G-OPLOG-c` drives ONE route** — `/v1/provision/ingest`, through the real `superd` over the real HTTP
  API. `24SPILL-P6` is on the **ask** path, and `24SPILL-P4` was two frames deeper on a third. A gate over a
  route reaches the producers that route has today.
- **All of `gates/operator-log`'s accepted mutants perturb DELIVERY.** Pass 80's law: a gate proving the
  bytes now ARRIVE cannot object to the payload, because the defect maximises its assertion.
- **The census has no effect to observe at all.** "Which packages *can* write to fd 2" is not a question a
  running system answers; it is a question about the binary. Putting it inside an effect gate would mean an
  assertion that only runs when the effect harness runs.

So `gates/operator-log` is not reopened and no `docs/06` §3 change-log row is owed on it.

## 3. The frozen surface

`G-DUR-a` imports `superconductor/services/guard` and uses **only** this. A signature drift means the gate
does not compile, and a gate that does not compile is red — that is the signature check.

```go
package guard

func NewLlamaGuard(baseURL, model string) *LlamaGuard   // the production GuardModel
func NewGuardrail(model GuardModel, onDegrade func()) *Guardrail
func (g *Guardrail) Screen(ctx context.Context, content string, depth ScreeningDepth, operationalMode bool) ScreenOutcome
type ScreenOutcome struct{ Output string; ContentScreened, Degraded, Blocked bool; ...; Note string }
const ScreenMaximum ScreeningDepth
```

**`Guardrail`'s logger is DELIBERATELY ABSENT from this list, and that is a clause rather than an
omission.** The fix may hand the guardrail a writer, may withhold the value behind `core/opaque`, may
reduce the reply to its shape, or may do something none of those describe. A gate that named the logger
would forbid three of the four.

`G-DUR-b` imports nothing from the product. It asks the toolchain (`go list -deps ./cmd/scd`, **without**
`-tags gate` — the question is about the binary the appliance ships) and reads source with `go/parser`.

## 4. `G-DUR-a` — the arms, and the clauses that stop it being agreed with

**The fake stands in for the model host ONLY.** Everything on the appliance's side of the wire is the
product: the real `LlamaGuard`, the real `Guardrail`, the real `Screen`. **The canary the host echoes is the
content the PRODUCT handed it** — a guard model restating what it was asked to classify — so the value under
test arrives back through the product's own path rather than being planted in the evidence (r48).

**The child is a real subprocess, and that is not a convenience.** `slog.Default()` resolves through the
`log` package to the `os.Stderr` `*File` captured at init, so reassigning `os.Stderr` in-process does not
move it — and moving it in-process would test a redirection this gate invented rather than the one
`cmd/superd` ships. The child is started with `cmd.Stdout, cmd.Stderr = f, f`, which is what superd does with
the descriptor it opens at `runDir/target.log`.

| arm | |
|---|---|
| guard answers a readable verdict | the ordinary path. Must stay silent. |
| guard replies outside its declared vocabulary, restating the content | `24SPILL-P6` arm 1 |
| guard host returns 500 with the content in its body | `24SPILL-P6` arm 2, and there is no length cap on this one |
| no guard host at all | fail-degraded on product-fixed prose; a fix that silences the guard entirely is visibly not the same as one that withholds |
| **RAW CONTROL** | the child writes the canary to its own stderr. The captured file MUST contain it. |

**Clause 1 — THE CONTROL BITES OR NOTHING BELOW MEANS ANYTHING.** Every other arm asserts an ABSENCE, and an
absence over a capture path that never carried anything is true and worthless (`docs/04` #3).

**Clause 2 — THE DEGRADE PATH MUST HAVE BEEN REACHED.** The two arms the row is about only write a line if
the product actually took its degrade path. The gate reads the product's own `ScreenOutcome` back from the
child through a side file and FAILS as INCONCLUSIVE if `Degraded` is false. Otherwise a changed parse rule
or a fake the product no longer talks to would make "no canary on the channel" true because nothing
happened, which is the shape of every false green this project has paid for.

**Clause 3 — THE CHILD'S REPORT ARRIVES ON A SIDE FILE, NEVER ON THE CHANNEL UNDER TEST.** A harness that
wrote its own evidence onto `target.log` would be planting the canary it then looks for.

**Clause 4 — THE DETECTOR IS NOT LITERAL-ONLY, AND IT PROVES ITSELF IN BOTH DIRECTIONS.** Verbatim, lower
and upper hex, JSON/percent escapes, and base64 at all three offsets in both alphabets — and eight positive
probes plus one decoy run BEFORE the arms, because an unexercised branch of a detector is a detector's
comment about itself. **The encoded forms were added at r50 on the builder's measurement (`H-b52-8`), and
the reason is specific to this gate:** on the non-200 arm the value under test is the RAW, UNDECODED HTTP
response body, so any transport encoding is the guard HOST's choice — a verbatim-only detector would make
this gate's ABSENCE verdict rest on an unmeasured property of a third-party server. ⚠️ `gates/opaque`
`G-OPQ-a` still has the verbatim+hex shape (`H-b51-7`, latent there); it is not edited from here, and the
two must not be assumed fixed together.

**Clause 5 — THE FIX MUST NOT BE SILENCE.** Each degrade arm must write MORE to the channel than the
product's ordinary, non-degraded arm writes through the same harness. **This clause replaces a prose
warning, and the replacement is owed to a measurement the builder made against it** — see §8.

**What this gate does NOT assert:** that the enumeration of triggers is complete, that either trigger is
reachable at a particular rate, or that the line must have any particular content. Clause 5 asserts that
*something* is written and nothing about *what*: prose, a count, a handle, or the reply's shape are all
green.

## 4b. THE AMENDMENT, AND WHY IT IS THE REVIEWER'S DEBT AND NOT A WIDENING

The clause above used to read:

> **⚠️ AND THE FIX MUST NOT BE SILENCE.** Clause 2 makes a guardrail that stops logging by stopping
> degrading red on this gate rather than green […]

**That sentence was false, and round b52 proved it by measurement rather than by argument** (`REPORT b52`
§3): it deleted `Screen`'s `g.log.Error(…)` call outright — the guard logs nothing — and `G-DUR-a` was
GREEN. `Degraded` is set on the RETURNED STRUCT independently of whether anything was written; clause 2
observes the flag, and the flag and the writing are two statements in a row. **A ⚠️ in a contract is not an
assertion, and this unit's own §0 says the mitigation cannot be ignorance — it has to be construction.**

**Why the cheapest green mattered more here than it would elsewhere.** `24GUARD-P3` (HIGH, **OPEN**)
measured that the degrade event has no wire carrier at all: with the guard alive and with it dead, the SSE,
`/v1/status`, `/v1/transparency` and `/v1/worthalook` are byte-identical. So this log line is the only
channel on which a degraded answer is distinguishable from a screened-clean one, and a builder closing a
spill row by deleting it would have taken `docs/01` §6's fail-degraded-**and-visible** out of the product
with the exam applauding.

**What clause 5 forbids, stated rather than discovered (r47).** It forbids moving the degrade announcement
OFF this channel — including onto the operator's wire, which is where `24GUARD-P3` will probably put it.
That is chosen, not overlooked: the red is a NOTIFICATION that the only carrier of a fail-degraded event is
being removed, which is a reviewer's decision and not a side effect of a spill fix. It is the same shape as
`G-DUR-b`'s red — not an accusation, a claim that nobody has looked — and it is amended with a recorded
reason on the day a second carrier exists.

**The discrimination names no mechanism and writes down no number.** It compares each degrade arm against
the arm where the product is known to be silent, through the same harness, so the child test binary's own
output is on both sides.

## 5. `G-DUR-b` — the census, and why it is an UPPER BOUND

**The detector resolves imports; it does not match text.** That is the whole of what the sweep it replaces
lacked: prover pass 81's cleared item `C3` searched for `"log"` and never spelled `log/slog`, and that one
miss is what made round b50's perimeter look complete for three rounds. A file importing `log/slog` **under
any name** is a producer; a file saying "log" in a comment, a string or a local variable is not. **Both
directions are proven against committed fixtures before the gate reports anything about the product** —
five positive kinds (`slog.Default`, an ALIASED `log/slog`, plain `log`, a bare `os.Stderr`, and the
builtin `println`, which imports nothing at all and which no import census could ever see) and one negative
that mentions logging in every way that is not a call.

**The detector is deliberately OVER-INCLUSIVE, and the direction is chosen rather than inherited.** Every
selector on `log` and `log/slog` counts, including `log.New(w, …)` whose destination is an argument this
scan does not follow, and every `.go` file in a producer package's directory is read whether or not its
build tags put it in the shipped binary. A proxy's error direction is a property of the quantifier *and the
predicate* together: the cost of over-reporting is a reviewer reading one more package, and the cost of
under-reporting is a document identity on a captured disk.

**THE DECLARED SET IS AN UPPER BOUND, AND THAT IS A DECISION WITH A REASON.** If the gate demanded equality,
then a package that STOPS producing — which is the entire shape of `24SPILL-P6`'s likely fix — would turn
this gate red, and a gate that reds on the fix it exists to demand is a gate that forbids it (r47). So:

- a package **joining** the set is RED until a reviewer has read what it writes;
- a package **leaving** it is reported in the log and passes.

**`services/guard` IS DECLARED AT HEAD, AND THAT IS NOT AN ENDORSEMENT.** The census asks WHO, not WHAT; the
WHAT is `G-DUR-a`'s. Declaring the guard is what keeps the two gates independent, so that a builder who fixes
the payload without removing the producer is green on both, and a builder who removes the producer is green
on both.

**⚠️ AND THE ENTRY'S ORIGINAL TEXT — "this entry should be deleted when `G-DUR-a` goes green" — WAS WRONG.**
`G-DUR-a` is green at b52 and `services/guard` is still a producer, because the fix withheld the PAYLOAD
rather than removing the PRODUCER, which is the branch this section explicitly allows two paragraphs up.
**Deleting the entry would make the NEXT `slog` call in that package invisible**, which is the exact failure
the census exists to prevent. `H-b52-7` is the builder's, and it is right; the entry's reason text is
corrected at r50 and the entry stays. The reviewer wrote an instruction that contradicted the reviewer's own
argument in the same section — recorded because a wrong instruction inside a mechanism built to catch wrong
instructions is worth more as a record than as a quiet edit.

**What a red on this gate means, and it is not an accusation.** It is the claim that **nobody has looked** at
what a new producer writes. The builder does not edit the gate (`docs/03` §3), and that is the point: a new
producer of durable plaintext is a reviewer's decision, taken once, in writing.

## 6. What is NOT in this unit

- **Where the operator's copy goes.** That is `24SPILL-P1`'s resolution (B), already ratified, and
  `24OPLOG-P1`'s remaining scope, which is an OPERATOR question (`24INTENT-Q5`).
- **`cmd/superd`'s own diagnostics.** The row's property is about the SUPERVISED CHILD's fd 1 and fd 2.
  superd's own stderr goes wherever `launchd` puts it and is a different channel with a different owner.
- **Whether the channel should exist at all.** `24OPLOG-P1` gave it to the operator and `24INTENT-Q5` asks
  Dave whether that was right. This unit takes the channel as it is and asks what travels on it (pass 80).
- **`24SPILL-P7`.** Same family, different location: a `database/sql` Scan error composing a corpus CELL,
  in `services/knowledge`. It belongs with `gates/knowledge-spill`, whose harness already drives the real
  store — see `REVIEW-r49.md` §6, which records it as deferred and states the shape rather than leaving it
  to be re-derived.

## 7. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-01 | created, `G-DUR-a` (RED at HEAD) + `G-DUR-b` (GREEN at HEAD, one mutant) | `24SPILL-P6` (**OPEN · BUILDER**, gate first: REVIEWER). §0 records the after-the-code authoring and its mitigation. |
| 2026-08-01 (r50) | **`G-DUR-a` clause 5 added**: each degrade arm must write more than the ordinary arm. §4b is the reason. | The ⚠️ prose it replaces was measured FALSE by the builder (`REPORT b52` §3 — deleting `Screen`'s log call left the gate green). A gate change at acceptance, on a hole the acceptance itself exposed; `docs/03` §4. |
| 2026-08-01 (r50) | **`G-DUR-a`'s detector gains base64 (3 offsets, 2 alphabets) and JSON/percent escapes, plus a self-check** | `H-b52-8`, the builder's: on the non-200 arm the value is the RAW response body, so the encoding is the HOST's choice. A strengthening, not a widening — the assertion is unchanged and the three recorded mutants stay RED. |
| 2026-08-01 (r50) | `declaredProducers["superconductor/services/guard"]` reason text corrected; **the entry is NOT deleted** | `H-b52-7`. The fix withheld the payload without removing the producer, which §5 allows; the entry's own instruction to delete itself contradicted §5 and would have blinded the census to the next `slog` call in that package. |
