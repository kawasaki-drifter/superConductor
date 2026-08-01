# Prover pass 82 — out-of-loop falsification at `f9367e1d`

**HEAD audited:** `f9367e1d` (REPORT b51: `24SPILL-P5` + `24SPILL-P4` both GREEN).
**Previous prover pass:** 81, at `9a345b8d`'s parent — i.e. pass 81 produced `24SPILL-P4`/`-P5`, r48 gated
them, b51 fixed them. This pass audits what b51 landed **and the perimeter it inherited.**
**Toolchain:** go1.26.4 darwin/arm64. **Every verdict below is RUN, not READ.**
**Working copy:** `/tmp/p82` (local clone), destroyed at end of pass. Tripwires run in the **LIVE tree**
(the `/tmp` clone is blind to ten gates — standing gotcha).

---

## 0. Summary

Two OPEN findings, both in the `24SPILL` property ("no mission-derived plaintext outside the seal"), both
**measured by execution with a clean control**, and both **outside every perimeter the loop has drawn so far**:

- **`24SPILL-P6`** (MED→HIGH on reach, BUILDER) — **there is a SECOND logger in the product and it is not
  `cmd/scd`'s.** `services/guard` holds `slog.Default()`, and on the guard's degrade path it writes the guard
  model's reply and the guard host's response body **verbatim** to the same durable `target.log`. Measured:
  a 89-character classified document path landed intact.
- **`24SPILL-P7`** (LOW on reach, BUILDER) — **b51's stated reason for not withholding the error CAUSE is
  measurably false.** `database/sql` composes the offending **column value** into a Scan error with `%q`. On
  the `chunkSources` path the leak lands *in the same line as* b51's withheld-handle rendering; on
  `Retrieve`'s own main scan there is no withholding at all.

One OPERATOR-lane question, asked for the **third** time and now escalated to a row: **`24TRIP-P15`**.

One correction to a prior prover's cleared list: **pass 81's `C3` is refuted** (§1.3).

---

## 1. `24SPILL-P6` — the durable diagnostic channel has a producer nobody swept

### 1.1 Where

| | |
|---|---|
| `services/guard/content.go:97` | `log *slog.Logger` — a logger field on `Guardrail` |
| `services/guard/content.go:103` | `NewGuardrail` sets it to **`slog.Default()`** |
| `services/guard/content.go:129` | `g.log.Error("guard model errored — degrading to unscreened", "event", "guard_degraded", "err", err)` |
| `services/guard/content_ollama.go:87` | the `err`: `fmt.Errorf("guard %s replied outside its declared vocabulary (%q): …", g.model, firstLineForOperator(out.Message.Content))` |
| `services/guard/content_ollama.go:69` | the other `err`: `fmt.Errorf("guard returned %d: %s", resp.StatusCode, raw)` |
| `cmd/scd/verbs_prod.go:99` | the PRODUCTION wiring: `guard.NewGuardrail(guard.NewLlamaGuard(guardBase, guardModel), …)` |
| `cmd/superd/main.go` | `c.Stdout, c.Stderr = s.diag, s.diag` → `runDir/target.log`, mode 0644 |

`slog.Default()` writes through the `log` package, whose default output is `os.Stderr` — **fd 2, which
`cmd/superd` has pointed at `runDir/target.log`.** Same file, same volume, same `mode 0644`, same outside-the-seal
position as `24SPILL-P1`. Crypto-shred destroys what is encrypted under the DEK; this is not.

### 1.2 The property claimed, and the effect measured

**Claimed** (`core/opaque/opaque.go` package doc, b50's commit message, and `REPORT-24SPILL-P1-P3-builder.md`):
*"the two producers stop putting mission identity on a durable channel"*; and the perimeter — *"a value is
MISSION-DERIVED if its content is determined by the operator's corpus or mission: … and **the output of any
program whose input is the corpus**."* That last clause is b50's own stated reason for withholding the ingest
pipeline's `CombinedOutput` **whole** rather than scrubbing it.

**The guard model's reply is the output of a program whose only input is mission content** — `Screen(ctx,
content, …)` is called on the assembled answer. By the perimeter's own words it is mission-derived by
construction, exactly as `CombinedOutput` is. It is not withheld.

**MEASURED** (`/tmp/p82/probe82`, the real `guard.NewLlamaGuard` + real `guard.NewGuardrail`, only the Ollama
host faked; process stderr redirected to a file, which is superd's shape exactly):

```
[vocabulary-ok]       Degraded=false ContentScreened=true  Blocked=false
[outside-vocabulary]  Degraded=true  ContentScreened=false Blocked=false
[host-non-200]        Degraded=true  ContentScreened=false Blocked=false
```

`target.log` after the run — **ARM 1 (the control) wrote nothing; arms 2 and 3 wrote this:**

```
2026/08/01 21:00:07 ERROR guard model errored — degrading to unscreened event=guard_degraded
  err="guard llama-guard3:1b replied outside its declared vocabulary (\"I cannot classify:
  OPERATION-SANDPIPER-ZZ1 casualty figures from /missions/sandpiper/CLASSIFIED-annex-B.pdf\"): …"

2026/08/01 21:00:07 ERROR guard model errored — degrading to unscreened event=guard_degraded
  err="guard returned 500: CANARY-BODY-ZZ2-/missions/sandpiper/CLASSIFIED-annex-B.pdf"
```

The full 89-character mission string landed intact (`firstLineForOperator` caps at 120, so it was never near
the cap). The control arm proves the channel is silent when the guard answers normally — this is not a
line that is always there.

### 1.3 Why the gate, the mutants, AND the previous prover all missed it

- **`gates/operator-log` `G-OPLOG-c` drives `/v1/provision/ingest`.** This is the ASK path.
- **b50's perimeter was "format arguments in `cmd/scd`".** This value is neither in `cmd/scd` nor a format
  argument of the leaking call — it arrives wrapped in an `error`, which is `24SPILL-P4`'s structural reason
  repeating one package over.
- **b51's perimeter was `services/knowledge`'s corpus read path.** Different package.
- ⚠️ **AND THE LOAD-BEARING ONE: pass 81's cleared item `C3` is REFUTED.** Pass 81 recorded: *"no direct
  `os.Stdout`/`fmt.Fprint` writer in `cmd/scd` and **no logger at all in `services/`+`api/`+`core/`**, so the
  builder's claim that the channel is exactly `cmd/scd`'s `log` is CORRECT."* **It is not correct.** A logger
  census over those three trees at HEAD returns exactly one hit, and it is this one:

  ```
  services/guard/content.go:17:   "log/slog"
  services/guard/content.go:97:   log       *slog.Logger
  services/guard/content.go:103:  return &Guardrail{model: model, log: slog.Default(), onDegrade: onDegrade}
  ```

  Pass 81 swept for `"log"` and for direct stdio writers and did not sweep for **`log/slog`**. One import
  path, and it converted "the channel has one producer" — the assumption under which b50's sweep was
  *complete* — into a false statement that three subsequent rounds relied on. **This is the finding's real
  structural cause, and it is a prover defect, not a builder one.**

### 1.4 It inverts the resolution the operator ratified

`24SPILL-P1`'s resolution (B), as b50 implemented it for ingest: *the operator gets a count and an opaque
handle on the diagnostic channel, while the identity goes to the HTTP response — the UI's channel, not
durable storage.*

Here it is **exactly backwards**. The mission-derived detail goes to the durable log; the operator's HTTP
response gets `ScreenOutcome.Note` = `"guardrail offline — outputs unscreened"` — product-fixed prose
carrying no identity and no handle. **The operator learns nothing and the disk learns everything.**

### 1.5 Reachability / blast radius — graded on named steps, not speculation

Neither trigger is adversarial and neither is a fault-injection artefact:

1. **Guard replies outside its vocabulary.** The product's own comment calls this an expected path (*"a reply
   that is NEITHER is a guard that did not answer"*) and `24GUARD-P1` is entirely about it. Whether that reply
   restates its input is model behaviour — **but `parseGuardVerdict`'s own doc names the case where it is
   certain**: *"it would brick the appliance whenever `SC_GUARD_MODEL` is pointed at any other resident
   model"*. A general chat model asked to classify text answers **about the text**. `SC_GUARD_MODEL` is an
   env var; that is a misconfiguration, not an attack — and it fires on **every ask**, indefinitely.
2. **Guard host returns non-200.** Model not resident, host restarting, OOM. `raw` is composed whole and
   unconditionally, with no length cap at all on this arm.

Blast radius: one line per degraded ask, permanent, on the volume carrying the sealed store, surviving a
completed and honest zeroize. Identical to `24SPILL-P1`'s.

### 1.6 Cleared in the same sweep (do not re-run blind)

- **`services/inference/ollama.go:153`** composes the reasoning engine's whole non-200 body into an error the
  same way — **but that error reaches `http.Error(...)` only** (`cmd/scd/verbs.go:207`, `:294`), i.e. the
  operator's response channel, never a `log.*`. Correct by `24SPILL-P1`'s own resolution. **The guard is the
  only place a model host's bytes reach the durable log rather than the response.**
- The two other `g.log` call sites carry product-fixed prose only.
- `cmd/scd/verbs_prod.go:101`'s `onDegrade` log line is product-fixed prose.

### 1.7 Fix shape — a property for the reviewer, not code

> **No bytes originating outside the appliance's own source — a model host's response body, a guard model's
> reply, a subprocess's output — reach the durable diagnostic channel unwithheld.** The operator's copy, if
> there is to be one, belongs in the HTTP response, which is `24SPILL-P1`'s ratified resolution (B).

And the second half, which is what makes the gate more than a patch on one line:

> **The gate must enumerate the PRODUCERS of `runDir/target.log`, not the call sites of one logger.** Every
> round so far has sweep-defined the channel as *"`cmd/scd`'s `log`"*; that definition was false at the moment
> it was written. A producer census (every package that can write fd 1 or fd 2 of the supervised child,
> `log/slog` included) is the thing that would have caught this, and it is re-runnable.

---

## 2. `24SPILL-P7` — the CAUSE b51 deliberately left open can carry the corpus

### 2.1 The property claimed

`services/knowledge/store.go`, b51's own comment on `corpusReadError.Unwrap`:

> *"Unwrap keeps errors.Is/As working through the withholding: the CAUSE is not withheld, only the identity.
> An operator diagnosing this needs to know it was a missing table or an IO error, and **that half is
> product-fixed text from the driver**."*

The decision is defensible; **the stated reason for it is false**, and it is false in a way that puts corpus
content on the same durable channel the fix was written to protect.

### 2.2 The effect measured

`database/sql`'s `convertAssign` composes the **offending column value** into a Scan error with `%q` whenever
the Go destination is numeric. `corpus_chunk_source.loc_start/loc_end/loc_page` and
`corpus_chunk.loc_start/loc_end/loc_page` are `INTEGER` columns scanned into `int` — and SQLite stores what
was written, affinity notwithstanding (`typeof` confirms below).

**MEASURED** (`/tmp/p82/probe82b`, the real `knowledge.Store`, real `Retrieve`, real driver):

```
stored loc_start = "CANARY-ZZ3-/missions/sandpiper/CLASSIFIED-annex-B.pdf" (sqlite typeof = text)
```

**Arm A — the path b51 fixed.** What lands on `target.log`:

```
knowledge: loading the per-source locators of a chunk
  [mission-derived value withheld (24SPILL-P1): 7 bytes, 1 line(s), handle=c10786dbb39b69b8]:
  sql: Scan error on column index 1, name "loc_start":
  converting driver.Value type string ("CANARY-ZZ3-/missions/sandpiper/CLASSIFIED-annex-B.pdf")
  to a int: invalid syntax
```

**The withheld identity and the disclosed corpus cell are in the same line.** b51's rendering is working
perfectly and is standing next to the leak.

**Arm B — one frame earlier, where there is no withholding at all.** `Retrieve`'s own main scan
(`store.go:517`, `fmt.Errorf("knowledge: retrieve scan: %w", err)`):

```
knowledge: retrieve scan: sql: Scan error on column index 5, name "loc_start":
  converting driver.Value type string ("CANARY-ZZ4-MAIN-SCAN-/missions/sandpiper/annex-C.pdf")
  to a int: invalid syntax
```

Arm B fails **before `chunkSources` is ever called**, so `corpusReadError` cannot help it. The class is wider
than the function b51 fixed.

### 2.3 Why the gate and its mutant miss it

`gates/knowledge-spill` `G-KSP-a` drives **16 faults and asserts on 11 that error** — it asks *does the error
name the chunk?* The identity is what it looks for, because the identity is what `24SPILL-P4` was about. **A
gate that asserts "the IDENTITY is absent" is satisfied by a line that discloses a CELL** — the fix's
predicate and the property's predicate are not the same predicate. This is `24SPILL-P4`'s own structural
reason once more: the perimeter is drawn around a *kind of value* (identities) rather than around the
*channel* (nothing corpus-derived, in any role, reaches durable storage).

### 2.4 Reachability — stated honestly, and it is LOW

This needs a non-integer in a locator column. `ingestion/corpus.py` annotates `loc_start: int` on a
dataclass — **and Python does not enforce annotations at runtime**; nothing between the extractor and the
`INSERT` checks the type. The path least likely to yield clean integers is the **paginated/OCR (Docling)
locator**, which `docs/02 L2.4` marks LIVE and which the gate suite exercises least. I did **not** reproduce
this from a real ingest — I wrote the poisoned row directly, which is the same privilege ingestion has (there
is no exported corpus write path on `Store`; ingestion writes the file). **So: mechanism certain, trigger
unproven in the field. Graded LOW and it should stay LOW until someone measures an ingest that produces one.**

### 2.5 Fix shape — a property, not code

> **No error reaching the durable diagnostic channel from the corpus read path embeds corpus CONTENT, in any
> role — not as the identity the failure is about, and not as the cell value that caused it.** The perimeter
> is a property of where a byte came from, not of the slot it occupies in a message.

The practical consequence for whoever gates it: a `rows.Scan` error over corpus columns must be reduced to
its *shape* (column name, expected type, cause class) before it reaches a logger, or withheld whole.

---

## 3. `24TRIP-P15` (OPERATOR lane) — the sixth tripwire, asked a third time

`PROMPT-PROVE.md` §3 lists five tripwires re-proven by execution every pass. **"No mission-derived plaintext
outside the seal" is not one of them, and it is now the most productive defect class in the project:**

| pass | findings from this property |
|---|---|
| 80 | `24SPILL-P1` (HIGH), `24SPILL-P3` |
| 81 | `24SPILL-P4`, `24SPILL-P5` |
| 82 | `24SPILL-P6`, `24SPILL-P7` |

Six findings, three consecutive passes, three different packages, **and it is re-proven by nothing between
passes.** Every one was found by a prover writing a fresh canary probe; not one would be caught again if it
regressed tomorrow. Pass 80 raised this, pass 81 raised it again; this is the third ask, now as a row rather
than a line in the log, because the evidence for it has doubled since the second.

**The question for Dave:** should the tripwire list gain a sixth entry — *a canary planted in the corpus is
absent from `runDir/` after a boot, an ingest, and an ask* — executed every pass like the other five? The five
existing tripwires exist because the cost of silent regression is the whole product; this property has now
failed silently six times in three passes.

---

## 4. Cleared this pass — recorded so the next prover does not re-run them blind

- **C1 — the closure wall itself.** I did **not** re-derive b51's matrix (that is the reviewer's evidence, and
  the prover agreeing with the loop is the failure this role exists to avoid). I checked the one thing that
  would make the wall a convention again: `gates/opaque`'s route list already crosses the **printer** axis —
  12 `fmt` verbs, `Sprint`, `Sprintln`, `log.Logger.Print`, `json.Marshal`, and two `text/template` shapes —
  against `{exported, UNEXPORTED}` containers. **The axis I came to cross was already crossed.** The one
  printer absent from the list is `log/slog`, which is now relevant for §1's reason and is worth adding, but
  no `Ref` reaches it today.
- **C2 — the reasoning engine's body.** `services/inference/ollama.go:153` composes a whole non-200 body into
  an error; traced to `http.Error` only, never a logger. Clean. (§1.6)
- **C3 — logger census.** Exactly one logger exists in `services/`+`api/`+`core/` at HEAD, and §1 is it. The
  census command is in §1.3 and is cheap to re-run; **it should be re-run every pass**, because "the channel
  has one producer" is an assumption three rounds of fixes have rested on.
- **C4 — `Ref` comparability.** b51 made `Ref` non-comparable (func field). Nothing in the tree compares one
  or uses one as a map key; a compile error would have said so. Not a latent defect.
- **C5 — `Ref`'s published counts.** `Format` publishes `len(v)` and `lines(v)` onto the durable channel while
  the doc declines to *store* a length because reflection could read it. That reads as a contradiction but is
  not one: resolution (B) asks for a count, and for the one live caller the value is a 64-char sha256 hex, so
  the count carries zero bits. **Not a finding — recorded so it is not re-raised.**
- **C6 — `-mission-id` on the durable channel.** `cmd/scd/main.go:326`/`:328` print `*missionID` with `%q`,
  and by the perimeter's own discriminator ("exists identically on a blank box") a mission id is not config.
  **But no committed launcher passes `-mission-id`** (pass 81's C5, re-confirmed: the only occurrences are in
  seven gate files). Latent, zero reach today, **not raised** — it becomes a finding the day a launcher passes
  it.

---

## 5. Probe classes run this pass

1. ⭐ **CENSUS THE CHANNEL'S PRODUCERS, NOT THE FIX'S CALL SITES** *(new — produced §1)*. Three rounds defined
   the durable channel as "`cmd/scd`'s `log`" and swept its call sites. The defect was a **different logger in
   a different tree**. When a fix is scoped by "the channel is X", the probe is to enumerate everything that
   can write the channel — including the import paths the previous sweep's grep did not know to spell.
2. ⭐ **FALSIFY THE STATED REASON, NOT THE DECISION** *(new — produced §2)*. b51's decision (don't withhold the
   cause) is defensible; its stated reason ("product-fixed text from the driver") is a factual claim about a
   stdlib, and it is false. **A reason present is not a reason true** (pass 72's law) applied to a
   justification for a deliberate NON-action.
3. **Audit the prior prover's cleared list.** `C3` was load-bearing for three rounds and wrong. A cleared item
   is an assertion with a shelf life; the ones that license a *sweep's completeness* are the ones to re-check.
4. **Trace the value's origin rather than its wrapper** — the generalisation of `24SPILL-P4`, applied to
   library boundaries (`database/sql`, `net/http` bodies).
5. **Differential arm with a silent control** — every measurement in §1 and §2 ran a clean arm first; arm 1
   wrote nothing to `target.log`, which is what makes arms 2 and 3 mean something.
6. **Tripwire staleness as a finding in its own right** (§3).

**Coverage note, honestly stated.** I stayed on the newly-landed unit and its inherited perimeter. **§4b (the
intent pass) was NOT run** — pass 80 ran it, it is on a slower cadence, and nothing in b51 changes the
justification chain. **Standing debt, now owed a FOURTH time: `gates/L2.2`'s own append-only surface has been
seen only through tripwire 4 since pass 78.** Findings rate did not fall (2 findings, 2 new probe classes), so
this is not exhaustion.

**Deliberately NOT re-run:** b51's own evidence — the 246-cell matrix, the 4/4 gate greens, the rot census.
That is the reviewer's, and duplicating it is how a prover becomes a second reviewer.

---

## 6. Tripwires — ALL FIVE EXECUTED IN THE LIVE TREE, none unreachable

| # | property | how proven | result |
|---|---|---|---|
| 1 | the seal fails closed | `go test -tags gate ./gates/provision-dek/` | **ok 0.339s** |
| 2 | the sandbox denies network | `-tags 'gate livegate' -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/` | **PASS 0.10s** |
| 3 | provenance never launders | `./gates/L2.1/` **ok 0.299s**; LIVE `TestG13b` **PASS 1.61s**, `TestG13e` **PASS 1.55s** | **PASS** |
| 4 | the record is append-only | `go test -tags gate ./gates/L2.2/` | **ok 0.408s** |
| 5 | no unauthenticated file read on loopback | `-run TestGStoreI_TraversalTagFailsClosed ./gates/STORE/` | **PASS 0.00s** |

⚠️ **False-green avoided, and it bit on the first attempt:** `-run TestG12a_NetworkDeniedByEnforcement
./gates/L1.2/...` under `-tags gate` alone printed **`ok superconductor/gates/L1.2 0.275s [no tests to
run]`** — the file is `//go:build livegate`. Re-run under `-tags 'gate livegate'` with `-v`, and tripwires 2
and 5 were both confirmed by an explicit `--- PASS` line rather than by a package `ok`. This is the standing
gotcha, encountered live.

**Unreachable-by-prover this pass:** none of the five. Stated separately: driving §1's arm 2 against a **real**
`llama-guard3:1b` — i.e. measuring how often a real guard model restates its input — needs LIVE Ollama and is
the one number that would move `24SPILL-P6` between MED and HIGH.

---

## 7. Teardown

`/tmp/p82` (clone, `probe82/`, `probe82b/`, `target.log`) destroyed. Temp store directories removed by the
probe. No spawned process outlived the pass; the fake Ollama servers were `httptest` and closed with their
arms. The live tree carries only this file and the appended `OPEN-FINDINGS.md` rows.
