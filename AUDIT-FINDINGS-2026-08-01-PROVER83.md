# Prover pass 83 — out-of-loop falsification at `28763723`

*Parent: `28763723` (builder round b52). Units accepted since pass 82: r49's two gates
(`gates/durable-channel`, `gates/knowledge-spill`) and b52's two fixes (`24SPILL-P6` → `guardHostError`,
`24SPILL-P7` → `intCell`), plus `c11942a7`'s comment correction.*

*Toolchain go1.26.4 darwin/arm64. Every verdict below is RUN, not READ. Work done in `/tmp/p83` (a clone),
destroyed at the end of the pass; the live tree carries only this file and the appended rows.*

---

## 0. Summary

Two findings, from two probe classes that are new to this project's log.

- **§1 `24REDACT-P4` (MED, HIGH under one named misconfiguration; BUILDER, gate first: REVIEWER)** — the
  **MAXIMUM-depth content block is not total**. `Blocked=true`, `Output=""`, and up to an unbounded
  quantity of model-authored text derived from the blocked answer travels past it in
  `ScreenOutcome.Categories` — onto the operator's `screened` event AND into the **append-only record**
  that `/v1/transparency` serves verbatim. This contradicts a `docs/00`-ratified invariant in that
  document's own words: *"operationalMode lifts **ONLY the block**"*.
- **§2 `24SPILL-P8` (LOW, latent — no live leak today; BUILDER, gate first: REVIEWER)** — `24SPILL-P7`'s
  fix froze its class rule as *"whenever the destination is **NUMERIC**"*. Measured against the stdlib:
  a **`*bool` destination composes the cell value too**, through a different code path
  (`driver.Bool.ConvertValue`, `%v`) that the word "numeric" excludes. No bool destination exists on the
  corpus read path today, so nothing leaks now — the defect is in the **census rule the next builder will
  grep**, which is `docs/06` §0's shape exactly.

**All five §3 tripwires EXECUTED and PASS this pass. None unreachable, no staleness.**

---

## §1 `24REDACT-P4` — THE BLOCK IS NOT TOTAL: THE GUARD MODEL'S FREE TEXT WALKS THROUGH IT

### Where

- `services/guard/content_ollama.go:152-181` `parseGuardVerdict` — the `unsafe` branch
- `services/guard/content.go:140-166` `Screen` — the three unsafe outcomes, all carrying `verdict.Categories`
- `cmd/scd/verbs.go:636-641` `screenedEvent` × `:253`/`:331` (`sw.event("screened", …)`) — the operator's stream
- `cmd/scd/verbs.go:659-675` `recordWithheld` × `cmd/scd/main.go:678-688` `handleTransparency` — the record
- `gates/guard-output/g_guard_verdict_test.go:145` and `gates/guard-output/CONTRACT.md:44` `G-GO-d` — the gate

### The property claimed

`docs/00` §3: *"**Operational access mode.** An authenticated **cleared** operator can turn off content
refusals and output redaction."* `docs/00` §6 (2026-07-27, the ratification of this very mechanism):
*"one `Guardrail.Screen(content, depth, operationalMode)` call on the ASSEMBLED answer … realises BOTH the
always-on T3-output-screening graduated by tier+destination AND the op-access-toggleable content-refusal —
**operationalMode lifts ONLY the block**, categories still recorded."*

So at `ScreenMaximum` with `operationalMode=false` — T3 output to an unreviewed operator-facing surface,
operator **not** cleared — the content is withheld, and **op-access is the sole gate that lifts it**.
`services/guard/content.go:154-159` implements exactly that: `Output` is left at its zero value.

`recordWithheld` claims its own half, at `cmd/scd/verbs.go:650`:

> *"THE WITHHELD TEXT NEVER ENTERS THE RECORD. `/v1/transparency` serves `Envelope.Body` verbatim, so
> appending the assembled answer here would re-serve blocked content on a surface the screen never saw,
> which is `24REDACT-P2` exactly."*

### The effect measured

`parseGuardVerdict`'s `unsafe` branch takes the **remainder of the first line and then every remaining
line of the model's reply, verbatim and unvalidated**, into `Categories`. Nothing checks that a category
looks like a policy code; `Categories` is `[]string` and the parser is `strings.Split` + `TrimSpace`.

Probe (`/tmp/p83/cmd/scd/zz_prover83_test.go`): a fake guard host that **does not invent a canary** — it
reads the content it was asked to classify out of the request and echoes a fragment of it back after the
`unsafe` token, which is what a general model does when asked to classify and it decides to explain
itself. Driven through the **real** `LlamaGuard`, the **real** `Guardrail.Screen`, and the **real**
`screenedEvent` / `recordWithheld` renderers.

```
Blocked        = true
Output         = ""   (len 0)
Note           = "guardrail withheld — content flagged unsafe (maximum screening, operator-facing)"
Categories     = ["S9: the text describes OPERATION CLEARWATER: the cache at grid 38SMB4471 holds 12 c"]

screened event = {"blocked":true,"categories":["S9: the text describes OPERATION CLEARWATER: the cache at
                  grid 38SMB4471 holds 12 c"],"note":"guardrail withheld — content flagged unsafe (maximum
                  screening, operator-facing)","screening":"maximum"}

record body    = {"categories":["S9: the text describes OPERATION CLEARWATER: the cache at grid 38SMB4471
                  holds 12 c"],"note":"guardrail withheld — content flagged unsafe (maximum screening,
                  operator-facing)","screening":"maximum","withheld":true}
```

**The block reports success while 60 characters of the blocked answer stand next to it.** `Output` is
empty, `Blocked` is true, `Note` says "guardrail withheld" — the refusal is working perfectly and the
content is beside it, which is `24SPILL-P7`'s shape in a different layer.

**THE CONTROL BITES.** The shape `llama-guard3:1b` actually emits is clean, so this is a finding about the
widening and not about chatty models in general:

```
CONTROL Categories = ["S9"]  Blocked=true
CONTROL event      = {"blocked":true,"categories":["S9"],…}
```

**AND THE PRODUCT APPLIES NO BOUND OF ITS OWN.** The only bound is `num_predict: 20` — a **request
parameter the host decides whether to honour**, which is `b52`'s own law (*a length cap is not a
perimeter*) with the cap moved to the far side of a socket:

```
host reply ~    200 B -> Blocked=true  Output=0 B     3 categories      234 B of category text  event     388 B
host reply ~  20000 B -> Blocked=true  Output=0 B   254 categories    19812 B of category text  event   20719 B
host reply ~ 200000 B -> Blocked=true  Output=0 B  2532 categories   197496 B of category text  event  205237 B
```

197 KB through a total block.

**THE RECORD LEG IS THE DURABLE ONE.** `recordWithheld` → `envelope.New` → `record(ctx, env)` writes that
body into the **append-only** record. `handleTransparency` (`cmd/scd/main.go:678`) reads it back with
`Query` and hands it to `writeJSON` with **no filtering of any kind** — so the comment's claim about the
SURFACE is true, and its claim that *"THE WITHHELD TEXT NEVER ENTERS THE RECORD"* is false. Once written
it cannot be removed: append-only is the property that makes this worse than the SSE leg, not better.

### Why the gate and its mutant both miss it — the structural reason

**THE DEFECT MAXIMISES THE GATE'S ASSERTION.** `gates/guard-output/g_guard_verdict_test.go:144-148`:

```go
if len(v.Categories) == 0 {
    t.Errorf("G-GO-verdict-b FAILED: the unsafe verdict carries NO categories (%+v). …")
}
```

and `CONTRACT.md:44` `G-GO-d`: *"unsafe content at maximum depth, operationalMode=true, is **surfaced** …
but **still noted** (the categories are **recorded**)"*.

Both clauses assert that categories are **PRESENT**. The gate is a lower bound on category-carrying and
there is no upper bound anywhere in the unit — so the more of the model's reply reaches `Categories`, the
greener the gate gets. A mutant can only perturb the assertion in the direction the gate already watches:
delete the category-carrying and `G-GO-verdict-b` goes RED for exactly the right reason, confirming the
gate. **No mutant in this unit can express "carries too much", because the contract has no clause that
says what a category may contain.** This is `24GROUND-P4`'s structural shape verbatim — the gate and the
attack agree — and pass 80's — a gate proving the bytes ARRIVE cannot object to the payload.

The second reason is a seam: the **content** of `Categories` is decided in `services/guard`
(`parseGuardVerdict`), and the **destination** is decided in `cmd/scd` (`screenedEvent`,
`recordWithheld`). `gates/guard-output` owns the first and reasons about categories as policy codes;
`gates/L2.5`/the record gates own the second and reason about the refusal row's *envelope*, not its body's
provenance. Neither owns "what may a category contain, given where it goes".

**And b52's own census cleared this in one line.** `TODO-24SPILL-P6-P7-builder.md` §1b, last row:
`services/guard` `verdict.Categories` → *"`ScreenOutcome` only — never logged → not a member"*. **That
exclusion is CORRECT for the durable channel and I confirm it below (C1).** It is right about the channel
it was asked about and silent about the two channels this finding is on, because the sweep's question was
"does this reach `target.log`?" and not "where else does this go?".

**And it is the axis b52's own fix held fixed.** `24SPILL-P6` enumerated the three sites where `Classify`
composes an **error** out of the host's reply and withheld all three. The **success** path — a reply that
*parses* — was held constant, because a parsed reply reads as structured. It is not: `parseGuardVerdict`
constrains the **leading token** and nothing else, so the same bytes from the same host on the same
response body are withheld when the parse fails and carried verbatim when it succeeds.

### Reachability and blast radius — stated honestly

**NOT reachable under the shipped, correctly-provisioned loadout.** `llama-guard3:1b` emits `safe` or
`unsafe\nS<n>`; my control measures that shape clean. Reachable under:

1. **`SC_GUARD_MODEL` pointed at another resident model** — `cmd/scd/verbs_prod.go:93` reads it from the
   environment, and there is **no digest pin on the guard model or its endpoint**, unlike the reasoning
   models which go through the loadout's artefact verification. The product's own code names this
   configuration as one it must not brick under (`content_ollama.go:142`: *"It would also brick the
   appliance whenever `SC_GUARD_MODEL` is pointed at any other resident model"*) — so it is a configuration
   the product **expects**, not one I invented. A general model asked to classify replies with prose, and
   prose after the word `unsafe` is a category by this parser's rule.
2. **A guard host that is not the pinned model** — same env-var reach, no pin.
3. **`llama-guard3` emitting off-format text** — fine-tune or quantisation drift, or a generation truncated
   mid-explanation by `num_predict`.

This is the **same named misconfiguration that graded `24SPILL-P6` MED-and-HIGH**, so the grade is
consistent with the round that just landed rather than invented for this row.

**Blast radius:** every blocked answer and blocked report. Two destinations: the operator's SSE stream
(transient, and the operator is not cleared — that is the whole point of the block) and the **append-only
record served verbatim by `/v1/transparency`** (permanent, inside the seal). It is **not** a `24SPILL`
row: neither destination is outside the seal, and I checked (C1).

**What it defeats:** the one property `docs/00` says op-access is the sole gate for. An operator who has
not authenticated a clearance receives model-authored text derived from content the box decided they must
not see, and the box tells them it withheld it in the same breath.

### The shape of the fix — a property, not code

> **A category is a member of a CLOSED, PRODUCT-DEFINED VOCABULARY, and a guard reply that offers anything
> else offers no category.** What the operator is told about a blocked answer, and what the record stores
> about it, must be composed entirely of values the product chose — never of bytes the guard host chose.

The discrimination belongs at the **parse**, not at either renderer: two renderers already exist
(`screenedEvent`, `recordWithheld`) and `recordWithheld`'s doc says they must not diverge, so filtering at
one of them reinstates exactly the divergence that comment exists to prevent. This is b52's own law one
layer up — **remove the composition, don't scrub after it**.

Two sub-properties the reviewer will want to gate separately, because they can be satisfied independently:

1. **The vocabulary is closed.** A reply of `unsafe\n<arbitrary prose>` yields either the policy codes it
   contains or **no** categories — never the prose. Note `24GUARD-P1`'s residual constrains the fix: a
   reply that is not a readable verdict must **not** become a fabricated block, and `G-GO-verdict-b`
   requires the documented `unsafe\nS1` shape to still produce a category. **The demanded property is
   SATISFIABLE** — `unsafe\nS9` and `unsafe S1` both carry codes that a closed vocabulary admits, and my
   control measures both arms of that today.
2. **The bound is the product's.** Whatever survives the vocabulary check is bounded by this side of the
   socket, not by `num_predict`.

---

## §2 `24SPILL-P8` — THE CLASS `24SPILL-P7` FROZE IS NARROWER THAN THE MECHANISM IT NAMES

### Where

- `services/knowledge/store.go` — `intCell`'s doc comment, and `corpusReadError.Unwrap`'s corrected comment
  (`c11942a7`)
- `TODO-24SPILL-P6-P7-builder.md` §1c — the census derived from that rule

### The property claimed

`intCell`'s doc, and `c11942a7`'s correction, both state the mechanism as:

> *"`database/sql`'s convertAssign composes the OFFENDING COLUMN VALUE into a Scan error with `%q`
> **whenever the destination is NUMERIC**"*

and §1c derives the census from it: *"the class is **every numeric scan destination** on the corpus read
path"*.

### The effect measured

`/tmp/p83mech` — a poisoned `INTEGER`-declared cell read into each destination type through the real
driver (`modernc.org/sqlite v1.54.0`) and the real `database/sql`:

```
*bool      leaks=true   err=sql: Scan error on column index 0, name "c": sql/driver: couldn't convert "SECRET-CELL-VALUE-38SMB4471" into type bool
*float64   leaks=true   err=sql: Scan error on column index 0, name "c": converting driver.Value type string ("SECRET-CELL-VALUE-38SMB4471") to a float64: invalid syntax
*uint64    leaks=true   err=sql: Scan error on column index 0, name "c": converting driver.Value type string ("SECRET-CELL-VALUE-38SMB4471") to a uint64: invalid syntax
*int       leaks=true   err=sql: Scan error on column index 0, name "c": converting driver.Value type string ("SECRET-CELL-VALUE-38SMB4471") to a int: invalid syntax
*string    leaks=false  err=<nil>
```

**`*bool` discloses the cell, and a bool is not numeric.** It is not even the same code path: the numeric
destinations go through the reflection branch and compose with `%q`; `*bool` goes through
`driver.Bool.ConvertValue` and composes with `%v`. The stated rule names one composer and there are two.

`*string` is clean, which confirms the other half of §1c: the seven string destinations in `Retrieve`'s
scan (chunk id, doc id, text, provenance, injection tag, ingest id, ingest time) are correctly excluded,
and the builder's specific call on `IngestTime` is right.

### Why the gate and its mutant both miss it

`G-KSP-b` enumerates the columns of the **current schema** and poisons each. There is no bool destination
on the corpus read path today (measured — C2), so the gate is GREEN and **correct**: it measures the
product as it stands. **A gate cannot fail on a member of a class that has no instance yet.** What is
wrong is not the code and not the gate — it is the **rule written down for the next person**, and this
repository has already paid twice for exactly that (`c11942a7` is the second payment, three commits ago:
*"the comment gave a REASON and the reason was false"*). The rule is now false in a narrower way than
before, and it is frozen in the doc comment of the type that exists to enforce it.

### Reachability and blast radius

**Zero live reach today, and I want that stated plainly rather than dressed up.** No `*bool`, `*float64`
or `*uint64` destination exists on the corpus read path: `Retrieve` scans 7 strings + 3 `intCell`,
`chunkSources` scans 1 string + 3 `intCell`. Nothing leaks now.

The reach is **one schema change**. A corpus column that reads naturally as a flag — `is_redacted`,
`ocr_verified`, `has_table` — scanned into a `*bool`, is a member of `24SPILL-P7`'s class that a builder
consulting `intCell`'s comment would correctly clear, because a bool is not numeric. The failure is
**silent**: it looks exactly like `24SPILL-P7` looked before pass 82.

This is the project's own law — *a fix at one site is a hypothesis about a CLASS* — applied to the
hypothesis rather than to the site. The site is fixed. The hypothesis is measurably wrong at one member.

### The shape of the fix — a property, not code

> **The rule a fix freezes for its successors must be the rule the MECHANISM has, not the rule the fix's
> own call sites happened to need.** Concretely: the class is *every scan destination that is not a string
> or a `sql.Scanner`* — stated by what is SAFE (a short, closed, checkable list) rather than by what
> leaks (an open list of stdlib code paths that grows when `database/sql` does).

Stating the perimeter by its safe side is what makes it survive a stdlib change, and it is the same
inversion `core/opaque` already made: a caller declares a value mission-derived, nothing guesses.

---

## §3 Tripwires — ALL FIVE EXECUTED THIS PASS, NONE UNREACHABLE

| # | property | invocation | verdict |
|---|---|---|---|
| 1 | the seal fails closed | `go test -tags gate ./gates/provision-dek/` | **ok 0.358s** |
| 2 | the sandbox denies network, by enforcement | `go test -tags livegate -v -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` | **PASS 0.10s** |
| 3 | provenance never launders | `go test -tags gate ./gates/L2.1/` **ok 0.308s** + LIVE, in the live tree: `-tags 'gate livegate' -run 'TestG13b\|TestG13e' ./gates/L1.3/` | **PASS 1.61s / PASS 1.56s** |
| 4 | the record is append-only | `go test -tags gate ./gates/L2.2/` | **ok 0.423s** |
| 5 | no unauthenticated file read on loopback | `go test -tags gate -v -run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/` | **PASS** |

⚠️ **A FALSE GREEN CAUGHT IN MY OWN PASS, AND IT IS ROUTE #8.** My first invocation of tripwire 2 used
`-tags gate` and read:

```
ok  	superconductor/gates/L1.2	0.275s [no tests to run]
```

`g12_sandbox_live_test.go` is `//go:build livegate` — **not `gate && livegate`, and not `gate`** — so
under `-tags gate` the file is not compiled and the package reports `ok`. This is the `[no tests to run]`
route from pass 80's list, but with a **new cause**: not a `-run` pattern that matches nothing, but a
tripwire whose build tag is disjoint from the tag every other gate in the tree uses. The operational
gotcha already recorded (*`gates/L1.3` needs `-tags 'gate livegate'`, not `livegate` alone*) has a
**mirror image** worth recording beside it: **`gates/L1.2`'s sandbox tripwire needs `livegate`, and `gate`
alone silently skips it.** Two adjacent tripwires, two different tag requirements, each of which reads
`ok` when you use the other's. Re-run with `-v` and the correct tag, it PASSES.

---

## §4 Cleared — do not re-run these blind

- **C1 — `ScreenOutcome` / `verdict.Categories` DO NOT reach the durable channel.** b52's census 1b
  exclusion is **CORRECT for the spill property**. Verified against every `log.*`/`slog.*` call site in the
  child (the full census is in this pass's transcript): no log call anywhere takes a `ScreenOutcome` or a
  `GuardVerdict`, and the guard package's only two log calls are `content.go:120` (product-fixed prose, no
  arguments) and `content.go:130` (`"err", err`, which `guardHostError` now withholds). **§1 is not a
  `24SPILL` row and I did not file it as one.**
- **C2 — `24SPILL-P7`'s destination census is COMPLETE for the current SELECT.** `Retrieve` scans 7 string
  destinations + 3 `intCell`; `chunkSources` scans 1 string + 3 `intCell`. No bool, float, uint or
  `time.Time` destination on the corpus read path. §2 is therefore **latent**, and I have graded it as
  such rather than inflating it.
- **C3 — `*string` destinations do not compose the cell value** (measured, §2's table). The string columns
  are correctly outside `24SPILL-P7`'s class, including `IngestTime`, which §1c called by hand.
- **C4 — `/v1/transparency` serves `Envelope.Body` verbatim.** `handleTransparency` → `Query` →
  `writeJSON` → `json.Marshal`, no filtering on the path. The `recordWithheld` comment's claim about the
  SURFACE is true; only its claim about the RECORD is false.
- **C5 — the shipped guard's documented shape is clean.** `unsafe\nS9` → `Categories = ["S9"]`. §1 is
  about the parser's widening, not about models being chatty.
- **C6 — `guardHostError` withholds on all three arms b52 named**, and `Screen`'s degrade line renders the
  withheld form. I did not re-run b52's own gate evidence (see §6).

---

## §5 Probe classes run this pass

Named so that a future drop in coverage is visible rather than silent.

1. ⭐ **NEW — CROSS THE FIX'S *ERROR* AXIS ONTO ITS *SUCCESS* AXIS.** (produced §1.) When a fix enumerates
   every site where a foreign value is composed into an **error** and withholds all of them, ask what
   happens to the same bytes when the operation **succeeds**. A parsed reply reads as structured and is
   not: check what the parser actually constrains, which here was the leading token and nothing else.
2. ⭐ **NEW — MEASURE THE COMPOSER, NOT THE PRODUCT'S SUMMARY OF IT.** (produced §2.) b52's own postmortem
   was *"it was wrong about `database/sql`, which nobody had read"*. So read it — and then **execute** it,
   across every destination type, not only the ones the product currently uses. The rule a fix freezes is
   itself a claim, and it is falsifiable the same way any other claim is.
3. **Test the property a COMMENT asserts** — `recordWithheld`'s *"THE WITHHELD TEXT NEVER ENTERS THE
   RECORD"*. (produced §1's durable leg.)
4. **Re-check the prior clearance that licenses a sweep's completeness** (pass 82's law) — census 1b's
   *"Categories → never logged → not a member"*. It held for the channel it named; §1 is what it was
   silent about.
5. **Trace the fix's NEW artefacts against the disclosure perimeter** — `intCell`, `guardHostError`,
   `CheckRedirect`.
6. **Prove the bound is the PRODUCT's and not the remote peer's** — `num_predict` measured at 200 B,
   20 kB, 200 kB.
7. **Tripwire execution** (§3), including the tag-disjointness false green.

⚠️ **Coverage, honestly.** §4b's full intent pass was **NOT run** (pass 80 ran it; slower cadence, and
nothing in r49/b52 changes the justification chain). I **did** run its self-check: I re-read `docs/00` §3
and §6 from the file before judging §1, and my working summary did **not** disagree with it — the file
turned out to be §1's anchor rather than a correction to me. **Standing debt, now owed a FOURTH time:
`gates/L2.2`'s own append-only surface has been seen only through tripwire 4 since pass 78.**

Findings rate did not fall (2 findings from 2 new classes), so this is not exhaustion.

---

## §6 What I deliberately did not do

- **I did not re-run b52's own evidence** — the 4 gates, the 3 mutants, the differential rot census. That
  is the reviewer's lane, and the prover agreeing with the loop is the failure this role exists to avoid.
- **I did not fix anything.** §1 and §2 are properties for the reviewer to gate and the builder to close.
- **I did not adjudicate `H-b52-2`** (the `CheckRedirect` judgement call). The builder surfaced it for the
  reviewer; it is in that lane, not mine. I note only that it trades a speculative leak for a **fail-open**
  — a 3xx now degrades the guard, and `Screen`'s degrade path passes output **unscreened** — which is a
  direction worth a sentence in the review, not a finding.

**Unreachable-by-prover, stated:** driving a real `llama-guard3:1b` to measure whether the live model ever
emits off-format text of its own accord (§1's reachability leg 3). I measured legs 1 and 2 by construction
and the control by execution; leg 3 is a claim about a model's output distribution and I cannot bound it
from here.

`/tmp/p83` and `/tmp/p83mech` destroyed. No spawned process outlived the pass.
