# PROVER PASS 84 — out-of-loop falsification at `d2473ccd`

**HEAD audited:** `d2473ccd` (b53 REPORT). **Previous pass:** 83, at `28763723`.
**Units accepted since:** `gates/category-vocabulary` (`24REDACT-P4`), `gates/scan-destination` (`24SPILL-P8`),
`gates/durable-channel` clause 5 + acceptance mutants, `gates/knowledge-spill` (r50, 4/4 and 4/4); fixes
`3d85d1f5` and `61796b9c`.
**Toolchain:** go1.26.4 darwin/arm64, `modernc.org/sqlite v1.54.0`. Every verdict below was RUN, not READ.
**Workspace:** `/tmp/p84` (clone), destroyed at end of pass. Live tree touched only to append this file,
`OPEN-FINDINGS.md` and `AUDIT-LOG.md`.

---

## §1 — `24SPILL-P9`: THE PRODUCT HAS **TWO** OLLAMA CLIENTS, AND `24SPILL-P6` SWEPT ONE

### Where

- `services/inference/ollama.go:153` — `fmt.Errorf("inference: engine returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))`
- `services/inference/ollama.go:161` — `fmt.Errorf("inference: engine error: %s", cr.Error.Message)`
- destination: `cmd/scd/verbs.go:220` (ASK) / `:307` (REPORT) / `cmd/scd/compute.go:132` (COMPUTE) —
  `sw.event("error", map[string]string{"error": err.Error()})`
- the sibling that WAS fixed: `services/guard/content_ollama.go:90`,`:102`,`:115` (`hostFailure`, `:335`)

### The property claimed

`24SPILL-P6` (b52, gated by `gates/durable-channel` `G-DUR-a`, accepted r50 4/4) established the class rule
that a guard **host's reply bytes must not be composed into a product error string**, because the host is on
the far side of a socket and the product does not control what it sends. `content_ollama.go:85` states it in
the product's own words: *"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED INTO AN
ERROR."*

### The effect measured

`services/inference` is the **reasoning** model's client against the **same Ollama host**. It composes the
whole reply body, uncapped, into an error. Driven through the real `inference.NewOllamaProvider` → `For` →
`Turn` against a host that invents nothing and merely restates what it was sent — b53's own threat model:

```
inference: engine returned HTTP 500: {"error":{"message":"context overflow while processing:
{"model":"qwen3:8b","messages":[{"role":"system","content":"Reply ONLY as a JSON object ..."},
{"role":"user","content":"Answer from the corpus.\n\nCorpus context:\n[c1] OPERATION CLEARWATER:
the cache at grid 38SMB4471 holds 12 crates\nQuestion: how many crates are at 38SMB4471?"}], ...
                                                                        (1130 bytes, uncapped)
```

The 200-status arm leaks identically through `cr.Error.Message` (1059 bytes), needing no HTTP error at all.

**And the payload is strictly larger than the guard's.** The guard's request carries the assembled answer.
This request carries `promptText + "\n\nCorpus context:\n" + contextText + "\nQuestion: " + question`
(`cmd/scd/verbs.go:479`) — the **retrieved corpus chunks** and the operator's question.

**THE CONTROL BITES.** The identical attack against `services/guard`'s client, same process, same minute:

```
guard: the guard host returned HTTP 500: [mission-derived value withheld (24SPILL-P1):
                                          216 bytes, 1 line(s), handle=72285428c43182c0]
```

So the harness reaches the mechanism, and the difference is the fix, not the probe.

### Why the gate and its mutant both missed it

**`G-DUR-a` IS BOUND TO ONE PACKAGE BY CONSTRUCTION.** `gates/durable-channel/CONTRACT.md:70`: *"`G-DUR-a`
imports `superconductor/services/guard` and uses **only** this."* That sentence is what makes the gate
frozen and un-shapeable — and it is also what makes it structurally incapable of seeing a second client of
the same host in a second package. No mutant against `hostFailure` can red anything in `services/inference`.

**`G-DUR-b`'s producer census is correctly silent, and silent for a reason that will not hold.** Its declared
producers are `superconductor/cmd/scd` and `superconductor/services/guard`. `services/inference` writes to no
logger, so a census asking *who writes to the durable channel* is right to omit it. The census's question is
WHO LOGS; this leak's channel is the SSE plus, in §2, an outbound socket.

**And `services/inference` IS gated — for a different property.** 68 files under `gates/` reference it, all
in the `L1.3` loadout/digest-verification family. A package covered by gates is not a package covered for
this property; that adjacency is what makes the hole comfortable.

This is the project's own law — *a fix at one site is a hypothesis about a CLASS* — applied to the class's
**membership** rather than its predicate. b53 applied it to the predicate (`24SPILL-P8`: "numeric" was the
wrong word). Nobody re-derived the *set of sites*.

### Reachability / blast radius, honestly

**Latent for the durable channel, live for the operator's SSE.** I traced every destination: there is no
`log.Printf`/`slog` call on any of the three verb paths that takes a model error, so this is **not** a
`target.log` write today. The SSE audience is the operator, who is entitled to their own corpus — so on its
own this leg is **LOW-to-MED**, and I am not inflating it.

What makes it worth a row is that it is one line from becoming live in the graded channel, and pass 82
measured that exact transition happening in `services/guard` — *a second logger three sweeps never saw*.
The channel here is also **upstream of the content screen** (`verbs.go:220` precedes `verbs.go:237`), so the
`24REDACT-P2` ordering law — *the screen precedes every channel that carries the answer of record* — does not
cover it.

### Fix shape (a property, never code)

*Every client of a remote host in this product withholds the host's reply from every error it composes — the
rule is a property of **talking to a host**, not a property of the guard package.* The mechanism already
exists and is accepted (`opaque`/`hostFailure`); what is missing is its application at the second site. The
gateable half is the **completeness** one: a gate that discovers the product's HTTP clients rather than
naming one.

---

## §2 — `24SPILL-P10`: THE APPLIANCE FOLLOWS A REDIRECT AND POSTS THE MISSION PROMPT OFF-BOX

### Where

- `services/inference/ollama.go:34` — `client: &http.Client{}` — **no `CheckRedirect`**
- contrast `services/guard/content_ollama.go:44` — `CheckRedirect: func(...) error { return http.ErrUseLastResponse }`
- endpoint: `cmd/scd/verbs_prod.go:35` `defaultOllamaEndpoint = "http://127.0.0.1:11434/v1"`, documented at
  `verbs_prod.go:34` as *"loopback-only by default (docs/05 §4)"*

### The property claimed

`docs/00` §"Transmit / outbound publishing": **"Nothing leaves the box."** `docs/00:19-20`: the box *"is
provisioned while briefly online, and then **runs dark**. It can be captured; that is a design [assumption]."*
And the guard's own `CheckRedirect` comment states the reasoning verbatim: *"following a redirect would send
the operator's assembled answer — the content being classified — to a host the loadout never pinned."*

### The effect measured

The configured endpoint was loopback. The host answered `307` pointing at this box's **non-loopback LAN
address**. Measured:

```
configured endpoint = http://127.0.0.1:55794 (loopback) ; Turn err = <nil>
OFF-LOOPBACK host 192.168.0.124:55793 received 1056 bytes of the request
EGRESS: mission prompt delivered off loopback to 192.168.0.124:55793
```

Three things in that output matter:

1. **`Turn err = <nil>`.** The redirect is *silent*. The answer proceeds normally; nothing degrades, nothing
   is flagged, no operator-facing signal fires. There is no error path to inspect because there is no error.
2. **1056 bytes of the request body were re-sent.** Go re-sends the body on 307/308, so the corpus context
   and the operator's question arrive at the attacker intact.
3. **"loopback-only" is a property of the CONFIGURED ENDPOINT, not of the CONNECTION.** The redirect target is
   chosen by whatever answers on the endpoint, so the documented confinement at `verbs_prod.go:34` does not
   bind the socket that actually carries the mission text.

`scd` itself is **not** sandboxed — `services/sandbox` builds the Seatbelt profile for the COMPUTE verb's
generated code (`sandbox.go:393` `(deny network*)`), not for the daemon. So nothing below the client confines
this egress; the destination is any host the box can route to.

**THE CONTROL BITES.** Identical redirect against the guard's client:

```
GUARD leg-2 Classify err = guard: the guard host returned HTTP 307: [mission-derived value withheld ...]
GUARD leg-2: attacker received NOTHING — CheckRedirect held
```

### Why the gate and its mutant both missed it

Same structural reason as §1 — `G-DUR-a` imports `services/guard` **only** — plus one that is specific to
this leg and sharper: **there is no error and no log line here, so every observer in the tree that watches a
CHANNEL is looking at the wrong kind of thing.** `G-DUR-a` and `G-DUR-b` both observe *what the product
writes*. This defect is what the product **reads** — an outbound connection on the success path. The
`24SPILL` family's entire gate surface is built around disclosure-into-a-string; an egress is a different
shape and nothing in the tree asserts over it.

### Reachability / blast radius, honestly

**Precondition:** something answering on the configured endpoint returns a 3xx. That is exactly the threat
model this repository **already ratified** when b52 added `CheckRedirect` to the guard's client and accepted
the reasoning at r50 — *"Ollama does not redirect, so nothing in the field changes"* was offered there as the
argument that the fix is free, not as an argument that the hole was unreal.

**Blast radius here is strictly larger than the one that argument already bought a fix for:**

| | guard client (fixed b52) | inference client (unswept) |
|---|---|---|
| payload | the assembled answer being classified | prompt + **retrieved corpus chunks** + operator's question |
| on redirect | refused; becomes an ordinary non-200 | **followed, body re-sent, `err == nil`** |
| destination | n/a | any routable host; `scd` is unsandboxed |
| operator signal | withheld-value handle in the error | **none — the ask succeeds** |

I did **not** measure a real `ollama serve` emitting a 3xx, and I make no claim that it does. The finding is
that the product's confinement rests on the remote peer's good manners at one client and on a `CheckRedirect`
at the other, and the same document justifies both.

**Unreachable-by-prover:** whether a field-deployed Ollama build ever emits a 3xx on `/v1/chat/completions`
— a claim about a third-party binary's behaviour across versions, which I cannot bound from here.

### Fix shape (a property, never code)

*The appliance's outbound HTTP goes exactly where its own configuration points and nowhere a remote peer
redirects it — for every client, because "nothing leaves the box" is a product invariant and not a guard-package
one.* The gateable property is the **census**, not the single line: `docs/00`'s transmit row is violated by
the next unfixed client just as it is by this one.

---

## §3 — TRIPWIRES: 5/5 EXECUTED, NONE UNREACHABLE, NO STALENESS

| # | property | verdict |
|---|---|---|
| 1 | seal fails closed | `gates/provision-dek` **ok 0.296s** |
| 2 | sandbox denies network by ENFORCEMENT | `TestG12a_NetworkDeniedByEnforcement` **PASS 0.10s** (`-tags livegate`) |
| 3 | provenance never launders | `gates/L2.1` **ok 0.199s** + LIVE tree `TestG13b` **PASS 1.61s** / `TestG13e` **PASS 1.55s** (`-tags 'gate livegate'`) |
| 4 | the record is append-only | `gates/L2.2` **ok 0.316s** — **and probed directly, see below** |
| 5 | no unauthenticated file read on loopback | `TestGStoreI_TraversalTagFailsClosed` **ok 4.810s** |

### Tripwire 4 — THE STANDING DEBT, DISCHARGED

`gates/L2.2`'s own append-only surface had been seen only *through* the tripwire since pass 78, owed for the
fourth time. Probed directly this pass against a real `knowledge.Open` store with an anchor key installed,
six attacks, each executed:

```
A0 baseline: 3 rows appended, VerifyRecord CLEAN
A1 foreign UPDATE  -> constraint failed: record is append-only (docs/02 L2.2) (1811)
A2 foreign DELETE  -> constraint failed: record is append-only (docs/02 L2.2) (1811)
A3 DROP TRIGGER + DELETE -> err=<nil> rows=1 ; VerifyRecord -> chain break at seq 3 — prev_hash mismatch
A4 DROP TRIGGER + UPDATE -> err=<nil> rows=1 ; VerifyRecord -> (masked by A3's break — RE-RUN ISOLATED)
```

A4's verdict was confounded by A3's pre-existing break, so I re-ran the forgeries on **clean** chains rather
than report a confounded result:

```
forge-body-mid : rows=1 -> row 2 hash mismatch — its contents were edited (stored "5079bb…", recomputed "b8899…")
forge-body-tail: rows=1 -> row 3 hash mismatch — its contents were edited (stored "2e559…", recomputed "679a2…")
delete-tail    : rows=1 -> WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present: 1 row(s) removed
```

**The tripwire holds on both lines of defence:** DML is refused by the triggers; the DDL bypass that
`store.go:14` honestly discloses is **detected** by the hash chain, and tail-truncation — the case a chain
alone cannot see — is caught by the anchor's attested count. The debt is discharged with a measurement, not
with a green gate.

---

## §4 — CLEARED (do not re-run blind)

- **C1 — b53's closed vocabulary is genuinely structural, fuzzed, not agreed with.** 12 adversarial replies
  driven through the real `Classify`. Every output ⊆ `policyCategories`, deduped, in the product's order.
  **235 kB of hostile reply → 14 categories / 33 bytes. Worst case across all 12 cases: 33 bytes.** 200 kB of
  pure prose → 0 categories. `S9: <mission>` → `["S9"]`. The claim *"every byte emitted is from this table,
  and so is the order"* is TRUE as measured, and the bound is a product constant as claimed.
- **C2 — the withheld payload is closed at every field, not just `Categories`.** `screenedEvent` /
  `recordWithheld` carry `{withheld, note, categories, screening}`; `Note` is product prose on all five
  `Screen` arms, `screening` is `depth.String()`, and `envelope.New`'s other arguments are product-derived.
- **C3 — the screen genuinely precedes every channel that carries the answer.** `streamAnswer` orders
  assemble → screen → record → tokens → result; a block returns before any `token` or `result`. `24REDACT-P2`
  holds. (The two `error` events at `:220`/`:227` are upstream of it — that is §1, and they carry the *prompt*,
  not the answer.)
- **C4 — `guard.Screen`'s injection `Verdict.Reason` is already a closed vocabulary** (six literals in
  `injectionSignals`), so the `24REDACT-P4` class does not have a second member there.
- **C5 — the corpus read path satisfies the new `24SPILL-P8` class rule.** `Chunk.InjectionTag` is a
  **`string`**, not a bool — I checked specifically because pass 83's `*bool` measurement would have been live
  had it been otherwise. `Retrieve` scans 7 strings + 3 `intCell`; `chunkSources` 1 string + 3 `intCell`.
- **C6 — the record read path's numeric destinations are not reachable by a poisoned cell.**
  `store.go:439` scans `seq` into `int64`, and `record_chain.go:208`/`:576` scan `seq`/`time_ns` into numerics
  — outside `G-CELL-a`'s judged perimeter by design (§5 of that contract reports-but-does-not-judge them). I
  did not file this: `seq` is `INTEGER PRIMARY KEY` (a rowid alias, which SQLite **constrains** rather than
  merely giving affinity), and `time_ns` is product-stamped. Recorded so the next prover does not re-derive it.

## §5 — PROBE CLASSES RUN THIS PASS (6)

1. ⭐ **CENSUS THE CLASS'S *MEMBERSHIP*, NOT ONLY ITS PREDICATE** (new — produced §1 and §2). b53 correctly
   applied *a fix at one site is a hypothesis about a CLASS* to the **predicate** ("numeric" was the wrong
   word). The complementary question is *which sites are in the set* — and here the answer was "the product
   has two clients of the same remote host and the sweep visited one." Ask of every accepted fix: **what is
   the other instance of the thing this fix is about?**
2. ⭐ **A GATE THAT NAMES ITS IMPORT IS A GATE THAT NAMES ITS PERIMETER** (new — produced §1's blindness
   reason). `G-DUR-a`'s contract says it imports `services/guard` *and uses only this*, as a freezing
   guarantee. Read every such guarantee a second time as a **coverage bound**, and go looking for the members
   it excludes by construction.
3. **Falsify by an ADJACENT CONTROL.** Run the identical attack against the sibling that *was* fixed. A leak
   with a clean control is a class-completeness finding; a leak where the control also leaks is a harness bug.
4. **Probe the DELIVERY, not just the content** — traced all three verb paths to their destinations before
   grading, which is why §1 is graded latent-for-the-durable-channel rather than inflated.
5. **Test the property a COMMENT asserts** — `content_ollama.go:85`'s *"none of them is rendered into an
   error"* is true of its own file and was never true of the product.
6. **Discharge a standing debt by direct measurement** (tripwire 4) rather than by re-reading a green gate.

**Coverage note.** §4b's full intent pass NOT run (pass 80 ran it; slower cadence). I **did** run its
self-check: I re-read `docs/00` §1 and the transmit row from the file before grading §2, and my working
summary had **not** drifted — the file turned out to be §2's anchor rather than a correction to me. Findings
rate did not fall (2 findings, 2 new probe classes), so this is not exhaustion.

**What I deliberately did NOT do:** re-run b53's or r50's own evidence. The 4 gates, the mutants and the rot
census are the reviewer's, and the prover agreeing with the loop is the failure this role exists to avoid.

**One observation, filed as neither finding nor row:** `admissibleCategories` tokenises on whitespace and
commas only, so an interior control byte (`S9\x00S10`) yields a token that matches nothing and **both** codes
are dropped. It fails in the SAFE direction for disclosure (the verdict is still unsafe and the block still
bites) but loses the screening *awareness* `docs/01` §6 says op-access does not disable. No real
`llama-guard3` output has this shape; recorded here so it is not rediscovered as a finding.

**Teardown:** `/tmp/p84` destroyed; no spawned process outlived the pass; the live tree carries only this
file plus the two appended rows and the `AUDIT-LOG.md` entry.
