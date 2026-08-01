# PROVER PASS 80 — out-of-loop falsification at HEAD `8009e474`

*Prior prover pass: `b1cd081d` (round 18 / pass 79). Accepted since: r47 (`e3fb8710` `gates/operator-log`,
`6f4185e2` the `cmd/scd` route mutant class, `057f8a4a` `gates/record-wiring` amendments) and b49
(`572052be`…`8009e474` — `24OPLOG-P1` fix property 1).*

**Directed at the unit accepted this round, per §1.** The `24OPLOG-P1` fix is the only product-code change
since pass 79 (`cmd/superd/main.go`, +52). The five tripwires were executed in the live tree; §4b was run,
it was the stale cadence.

**Headline: the fix works, and that is the problem.** `24OPLOG-P1` asked that the supervised child's
diagnostics stop being discarded. They now land in a file. **Nobody asked what is IN them.** Measured
end-to-end on the shipped binaries: the full path of a classified corpus document is now written, in the
clear, to a world-readable file on durable storage, outside the seal, outside every shred half, and
outside every canary scan's root.

---

## §1 — FINDING 1 (HIGH): b49 created a durable, unsealed, world-readable plaintext channel for
mission-derived data, and zeroize cannot reach it

### Where

- `cmd/superd/main.go:172` — `artefact.OpenAppend(filepath.Join(cfg.runDir, "target.log"), 0o644)`
- `cmd/superd/main.go:394` — `c.Stdout, c.Stderr = s.diag, s.diag`
- The producers: `cmd/scd/provision_ingest.go:91` (`log.Printf("...: %v\n%s", err, out)` — `out` is the
  ingestion pipeline's **entire `CombinedOutput`**), `cmd/scd/verbs.go:429` (corpus chunk **ID** + drop
  reason, one line per dropped chunk, every ask), and the 24 other `log.Printf` sites in `cmd/scd`.
- The payload's origin: `ingestion/ingest.py:132` and `:52`, which name the **full path of the refused
  document** in the exception text.

### The property claimed

`docs/00` §3: *"**Crypto-shred zeroize.** The store is sealed under a Secure-Enclave-held key. Destroying
the key destroys the data — mathematically, not physically. **On flash, nothing else works.**"* and
*"**Scope is total under one key**… one zeroize renders the whole workspace unrecoverable — which is
exactly what the whole-volume canary scan (`02-DELIVERABLES.md` L2.3) proves."*

`docs/00` §1: the box *"can be captured; that is a design input, not an edge case."*

The `24STAGE` saga (P4→P9, eight prover passes) exists entirely to enforce one rule: **no mission-derived
plaintext survives on durable storage.** `provision_ingest.go:55-78` is that rule written out at length —
*"a leftover this endpoint cannot destroy is a PRIOR mission's plaintext"* — and it fails the request
closed rather than allow it.

### The effect measured

**MEASURED end-to-end on the shipped binaries** — the real `superd` (built from HEAD) supervising the real
gate-built `scd`, driven over its own loopback API with its own token. Nothing simulated, no replica spawn.

Corpus: one file, `OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf`. This is `docs/00` line 110's own case —
*"a real classified corpus is overwhelmingly PDFs"* — and the shipped deterministic path is text-only, so
**every PDF in a real corpus takes this branch today** (`docs/02` change log 2026-07-27: Docling PDF is IN
1.0 but is LIVE-laned and not yet built).

```
POST /v1/provision/ingest  → HTTP 422
ingest refused (fail-closed): ingestion: FAILED (fail-closed, nothing written):
/tmp/p80corp2/OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf: .pdf is not a text document. …
```

The refusal is correct. What it left behind is not:

```
=== superd runDir/target.log — WHAT THE PRODUCT WROTE TO DURABLE STORAGE ===
2026/08/01 18:30:17 scd: no mission key — honest COLD state (unsealed store; …)
2026/08/01 18:30:17 scd: serving app API at http://127.0.0.1:64255 (wire wire-v1-sha256:47744ed6…, pid 92028)
2026/08/01 18:30:29 scd: provision/ingest REFUSED (fail-closed): exit status 1
ingestion: FAILED (fail-closed, nothing written):
/tmp/p80corp2/OPORD-BRAVO-KANDAHAR-TS-SCI-20260801.pdf: .pdf is not a text document. …

=== grep for the classified document name ===  1
=== file facts ===  mode=-rw-r--r--  uid=501  size=634
```

**Mode `0644` — world-readable.** Compare `scd`'s own token, three directories away, at `-rw-------`. The
product knows how to write a secret; this file was not treated as one.

**It survives a restart.** Killing the child (`kill -9`), superd respawns it, the file is `O_APPEND` and
shared across every incarnation: size `634 → 923`, the leaked path still present (`grep -c` = 1).

### Why zeroize cannot reach it — by construction, not by oversight

`services/operator/operator.go:61` `Zeroize` runs one `shred()` closure. Its halves are enumerated at
`cmd/scd/provision.go:166-195`: **(1)** the persistent Secure-Enclave wrapping key, **(2)** the wrapped-DEK
blob at rest, **(3)** the mission's working-plaintext half. `superd`'s `runDir` is in none of them.

Crypto-shred destroys what is *encrypted under the DEK*. `target.log` is plaintext written outside the
sealed store, so **no key destruction can affect it.** `docs/00` §3's *"on flash, nothing else works"* is
precisely the reason this matters: the one mechanism the design has is inapplicable to this file, and there
is no overwrite path pointed at it.

**A captured box therefore yields the identity of every document the operator tried and failed to ingest,
after a completed zeroize.** On a classified corpus, document *identity* — `OPORD-<op>-<place>-<date>`,
`SIGINT-TARGET-DECK` — is frequently classified independently of content.

### Why the gate and its mutants both miss it (`docs/06` §0)

**The gate asserts the bytes ARRIVE. Arriving is the defect.**

`gates/operator-log/CONTRACT.md` §4, `G-OPLOG-b`: *"Bytes the supervised child writes to those descriptors
ARRIVE somewhere the product itself put them."* Its arm 2 searches *"any file `superd` created under
`SUPERD_RUN_DIR`"* for a marker. That assertion is **maximally satisfied** by the defect: the more
faithfully the child's output is preserved, the greener the gate. No mutant can red this, because every
mutant in §6's list (*stderr left nil* · *a pipe nobody drains* · *only stdout wired*) perturbs the
delivery **downward**. There is no mutant for "delivers too much", because the contract has no clause the
payload could violate.

The contract is scrupulous about its holes — `H-oplog-1`, `-2`, `-3`, and §5's launcher warning — and
**not one of them is about content.** The property was framed entirely as *does the channel exist*, never
*what may travel on it*. §5 says *"IT DOES NOT PICK THE SINK, because that is not the exam's to pick"* and
lists *"a file under the run dir"* as acceptable — which is true as a **routing** question and silently
also decides a **confidentiality** question the contract never noticed it was deciding.

**Neither did the canary scans, for two independent reasons.** `gates/zeroize-staging`'s `canaryHits`
(`g_stg_staging_corpus_test.go:61`) walks a root and greps file *content* for `stgCanary`, which is planted
as `"sqlite pages\x00" + stgCanary + "\x00more pages"` — **document CONTENT, never document IDENTITY** —
and its root is the staging dir, **never `superd`'s runDir**. So the whole-volume canary discipline
`docs/00` §3 cites as its proof is blind here twice over: wrong secret, wrong tree. Its own comment
(`:58`) is *"don't reason about where plaintext might be, search for it"* — the right law, scoped to one
directory.

**And the tripwire list itself has the gap.** §3 of the prover prompt carries *"The seal fails closed"* —
a property about the sealed store's refusal — but no member reading *"nothing mission-derived is ever
written in the clear outside the seal."* That is the `24STAGE` saga's whole subject, it is a `docs/00` §3
promise, and it is the property this finding breaks. **All five tripwires are green at HEAD and this
finding is real; the two facts do not conflict, which is the point.**

### Reachability / blast radius

**Not adversarial, not latent, and it is the DEFAULT path.** No attacker, no capture, no misconfiguration
is required — an operator provisioning a normal classified corpus of PDFs hits `ingest.py:132` on the
first document, and every refused path is written. The corpus dir is operator-supplied and is echoed
verbatim.

Second producer, independent of provisioning: `verbs.go:429` writes a **corpus chunk ID** for every chunk
the injection screen drops, on every ask, for the life of the box.

Radius: `runDir/target.log`, mode `0644`, on the appliance's durable volume; unbounded (§2); surviving
zeroize permanently. **Environment note, stated so this is not over-claimed:** the file is created by
`superd`, so this arms wherever `superd` runs — the shipped launchd vehicle (`docs/00` 2026-07-27 vehicle
row) and `scripts/run.sh` alike. It is **not** environment-dependent the way `24OPLOG-P1`'s own delivery
half was.

### Shape of the fix (a property for the reviewer, not code)

1. **A diagnostic channel is a data channel, and it must be classified as one.** The property to gate is
   not "the child's output is preserved" but **"no mission-derived string reaches a sink outside the
   seal"** — where mission-derived includes document *paths, filenames, chunk and document IDs*, not only
   document text. The distinction the canary scans do not currently draw is the whole finding.
2. **The two candidate resolutions are a scope call, and they are Dave's:** either the sink comes inside
   the shred perimeter (sealed, or overwritten by a fourth `cryptoshred.Half`, and mode `0600`), or the
   producers stop emitting mission-derived substrings (the operator gets a document *count* and a stable
   opaque handle; the path goes to the sealed record, which `docs/01` already calls *"the memory and the
   audit trail at once"*). The second is the better fit for `docs/00` §3 and needs no new destruction path.
3. **The gate must plant a canary in a document's NAME, not its contents, and search the whole run dir.**
   That single change is what separates this gate from the existing zeroize family, and it is the arm that
   would have been red the day `c.Stdout, c.Stderr = s.diag, s.diag` was written.
4. **Anti-vacuity, load-bearing:** `G-OPLOG-a`/`-b` must stay green — the child's diagnostics must still be
   preserved and must still be attributable. A "fix" that reverts to `/dev/null` reinstates `24OPLOG-P1`
   and is the wrong direction. The gate must therefore assert **delivery AND non-disclosure in the same
   run**, or it will simply trade one finding for the other, which is what this round did.

---

## §2 — FINDING 2 (MED): the same file is unbounded and unrotated, on the volume that carries the sealed store

`cmd/superd/main.go:172` opens one descriptor for the daemon's lifetime, `O_APPEND`, shared by every
incarnation. The builder's own comment at `:390-393` states the design — *"restarts must accumulate rather
than truncate"* — and **nothing bounds the result.** Tree-wide: `target.log` appears at exactly three
sites in non-gate Go (`main.go:172`, `:174`, and a comment); there is no rotation, no size cap, no
truncation, no reaper.

**Measured:** `634 → 923` bytes across one supervised restart, monotonically, with no bound consulted.

The structural miss is precise and it is the project's own law. **`gates/bounded-read`/BR-7 was applied to
this open, and only its entry-type clause.** The comment at `:167-171` cites BR-7 explicitly and carries
the fifo guard from `24COST-P7` — so the builder reached for the bounded-read contract, took the clause
about *what kind of thing the descriptor is*, and did not take the clause about *how big it may get*. A
crash-looping child under launchd `KeepAlive` writes its boot banner every restart cycle, forever, with the
sealed store on the same volume; a full volume is a store that cannot append, and `gates/L2.2`'s
append-only record is the first casualty.

**Shape of the fix:** the run dir's diagnostic sink carries a size bound and a defined behaviour at the
bound, and the behaviour must be chosen against `24OPLOG-P1`'s own property — a rotation that *deletes* the
older segment silently re-creates "the operator never sees it" for exactly the messages a crash loop is
generating. Note the interaction with §1: **if §1 is fixed by bringing the file inside the shred perimeter,
the bound must not be a scheme that leaves un-shredded rotated segments behind.**

---

## §3 — FINDING 3 (MED): b49 added a fail-closed boot precondition whose refusal is delivered to the null device

`cmd/superd/main.go:173-175` — `log.Fatalf("opening supervised target log: %v", err)`. Before b49 this
condition did not exist: `superd` booted and discarded the child's output. Now an unopenable `target.log`
**stops the appliance before the child is ever spawned.**

**MEASURED**, target.log unopenable, run twice — once with stderr discarded (the launchd condition the
contract itself names in `H-oplog-2`), once captured:

```
--- stderr to /dev/null (the launchd condition) ---
EXIT=1                                    ← and nothing else. No message, anywhere.
--- same run, stderr captured ---
superd: 2026/08/01 18:33:35 supervising [/bin/sleep 30] out of /tmp/p80f/rd
superd: 2026/08/01 18:33:35 opening supervised target log: open /tmp/p80f/rd/target.log: is a directory
--- did the child ever run? ---  0
```

`gates/operator-log/CONTRACT.md` §5 establishes the premise: *"neither committed plist sets
`StandardErrorPath`/`StandardOutPath`, so under launchd `superd`'s own fd 2 is the null device too."*
Composed with `KeepAlive`, the appliance enters a **silent boot loop**: never serves, never logs, and
`docs/00` §5's *"no terminal, ever"* means the operator has no way to read the one sentence that explains
it. The `24COST-P7` fifo case the comment cites is reachable by anything that can create a name in the run
dir; `is a directory`, a permissions change, or a full volume (§2 supplies that) all reach it too.

**Fairly stated:** the recovery shell is a launchd *peer*, not superd's child (`docs/00` 2026-07-28 vehicle
amendment 2), and survives this — which is exactly the property that amendment was for, and it is the
mitigation. What it cannot do is *say why*, because the reason went to `/dev/null`.

The builder's comment argues the Fatalf is correct because *"booting anyway would reinstate the finding
silently."* That reasoning is sound about the finding and does not weigh the new failure it creates: a
supervisor that will not run without its log file is strictly less available than one that will, and the
appliance's job is to answer questions. **Shape of the fix — and it is a genuine scope call, not an obvious
defect:** either the refusal is delivered somewhere that survives (which is fix property 2/3 of
`24OPLOG-P1`, still unlanded, and would resolve this row as a side effect), or the diagnostic sink is
degraded-but-serving rather than fail-closed. **The two are not equivalent and the choice is Dave's.**

---

## §4 — §4b INTENT PASS (run; the stale cadence, last run pass 76)

`docs/00-PRODUCT.md` re-read from the file, in full, before any unit was judged.

### Self-check first, per §4b's own instruction — and it registered

**My working summary of this project had drifted, and in a specific direction: it is almost entirely the
verification apparatus, not the product.** The compressed state I carry into a pass is gates, mutants, rot
censuses, RED/GREEN arms, lane queues. Re-reading `docs/00` the vivid things are different: *an operator
who cannot build software*; *no terminal, ever*; *it can be captured, that is a design input*; *the
comparison that matters — TAK-ML is a socket, this is meant to be a lamp*.

**That drift is not cosmetic and it produced this pass's findings.** Every finding above comes from asking
a `docs/00` question (*what is in the file? who can read it? does zeroize reach it? can the operator see
this?*) rather than a loop question (*is the gate red?*). The loop question about `24OPLOG-P1` was fully
and correctly answered by r47 and b49. **Recording this as §4b instructs: the prover noticing its own
compression is the finding that infects every other judgement.**

### Drift candidate — QUESTION FOR DAVE, not a routed lane

**`24OPLOG-P1`'s justification reaches `docs/00`, but the sink it shipped contradicts the sentence it
reaches.**

The chain as built: *the operator must receive the honest-failure disclosures* → *those go to `log.Printf`*
→ *that went to `/dev/null`* → *so give it a file under the run dir*. The first link is a real `docs/00`
§3 invariant (*"The system reports its own truth"*). **The last link is loop-introduced**, and it lands on
a channel `docs/00` §5 forbids as the operator's: *"no terminal, ever. Not in the recovery UI, not in an
error message, not as a stack trace leaking through a failure path"*, restated at `docs/02` L5.6. A file at
`runDir/target.log` is readable **only** with a terminal.

The loop was honest about this — the contract's §5 declines to pick the sink, cites line 110, says it *"cuts
both ways"* and routes it to you; the builder's comment repeats it (*"this is a copy that exists, not a
claim that the operator has seen it"*). **So the question is not whether anyone hid it. It is whether
shipping the copy before the sink was chosen was the right order**, given that the copy turned out to
carry classified strings (§1) and to be unbounded (§2) and to be able to stop the boot (§3).

The sharper form: **`24GUARD-P3` (pass 79, HIGH, unqueued) already owns the same operator's-visibility
property, and its fix property is the WIRE and the RECORD** — channels the operator actually has. If
`24GUARD-P3` is fixed as specified, the operator receives the degrade signal through the UI, and
`target.log`'s operator value goes to zero while its three costs remain. *Question: is `24OPLOG-P1`'s
remaining scope (fix properties 2 and 3) still a product row, or is it now a developer-diagnosability row
that `24GUARD-P3` supersedes for the operator-facing half? Drift, or did I lose the thread?*

### What I checked and did NOT raise, so the negative is on record

I went looking for a bigger drift claim — that fifteen loop rounds of gate/mutant work had walked away from
`docs/00` line 110's frozen v1.0 completion set — **and the evidence refuted it.** `gates/L5` exists with a
contract and mutants; `superConductor/*.swift` holds 5 files (`App`, `Wire`, `AskClient`, `Answer`,
`Anchors`), last touched `af62877b`, 2026-07-28, in the bundle-skeleton session. The completion set is
being approached, not abandoned. **Raising it would have been §4b's own predicted failure — a compressed
agent rationalising a prioritisation call as drift — and it is recorded here because a negative from this
pass is worth as much as the positive.**

---

## §5 — Tripwires: ALL FIVE EXECUTED IN THE LIVE TREE, none unreachable-by-prover

Run in the live tree, not the `/tmp` clone (the clone is blind to ten gates). Toolchain go1.26.4.

| # | property | verdict |
|---|---|---|
| 1 | the seal fails closed | `gates/provision-dek` **ok 0.348s** |
| 2 | the sandbox denies network **by enforcement** | `TestG12a_NetworkDeniedByEnforcement` **--- PASS (0.09s)**, `-tags 'gate livegate'`, genuinely ran |
| 3 | provenance never launders | `gates/L2.1` **ok 0.297s** + live `TestG13b_SwapOnRealModelRefused` **PASS 1.81s** / `TestG13e_MlxLabelledSwapStillRefused` **PASS 1.54s** |
| 4 | the record is append-only | `gates/L2.2` **ok 0.394s** |
| 5 | no unauthenticated file read on the loopback API | `TestGStoreI_TraversalTagFailsClosed` **--- PASS**, in `gates/store` |

**Tripwire 2 re-confirmed NOT a hardware-day item** (0.09s here).

⚠️ **Gotcha paid again, and it is the one on the standing list:** `go test -run TestGStoreI… ./gates/...`
printed `ok … [no tests to run]` for 38 packages — **which reads as green**. The test lives in
`gates/store` (source dir `gates/STORE/`). The verdict above is from the pinned package. *A `-run` filter
across `./gates/...` is one of the six routes to a green verdict that never ran; it is worth adding
"`-run` with no matching package" to that list explicitly.*

⚠️ **Note on tripwire coverage, which is itself a finding-shaped observation (§1):** all five are green and
§1 is real. The list has no member for *"no mission-derived plaintext outside the seal"* — the `24STAGE`
saga's entire subject and a `docs/00` §3 promise. **A sixth tripwire is warranted.**

---

## §6 — Cleared (recorded so the next prover does not re-run these blind)

- **C1 — the `exec.Command` class sweep.** `24OPLOG-P1`'s law is *a spawner must not discard its child's
  diagnostics*; a fix at one site is a hypothesis about a class, so the class was swept. **11 non-gate,
  non-test `exec.Command` sites; all others already capture.** `provision_ingest.go:81`
  (`CombinedOutput`), `services/sandbox/sandbox.go:168` (explicit `cappedWriter` on both, and the stderr
  one is commented *"captured for outcome classification; NEVER surfaced"* — the right instinct, present
  in the sandbox and absent in superd), `sandbox.go:123`/`:413`, and the five
  `ramscratch/scratch_sweep_darwin.go` sites (`Output`/`CombinedOutput`). **CLEAR — b49's site was the only
  discarding spawner.**
- **C2 — `cappedWriter` on the sandbox's stderr.** Checked as the nearest prior art for §2's missing
  bound: it is bounded at `8 * 1024`. The product already knows this discipline; it was not carried to the
  new sink.
- **C3 — the leak reaching the operator's own channels.** The `422` body correctly names the path (that is
  the operator's news and is not a finding). `scd`'s `token` is `-rw-------`; `address`, `pids`,
  `flight.jsonl`, `served`, `deploy.json` carry no mission-derived strings. **The spill is specific to
  `target.log`, not general to the run dir** — which matters, because it means the fix is scoped, not a
  redesign.
- **C4 — `ingestion/` echoing document CONTENT.** Checked as the worse version of §1: does the pipeline
  ever print a document's *text*? **No** — the only `sys.stderr.write` sites are `ingest.py:188/193/195`,
  and all five `IngestError` messages carry paths, extensions and directory names, never body text.
  **§1 is an identity leak, not a content leak, and is graded as such.**

---

## §7 — Probe classes run this pass (§2's guard on my own blind spot)

1. **⭐ ASK WHAT TRAVELS ON A CHANNEL A FIX JUST OPENED (new, and the productive one).** The loop's fixes
   are routinely *"make X reach Y"*. Every such fix is a new data path, and the gate that proves it works
   is structurally incapable of objecting to the payload — its assertion is maximised by the defect.
   **Generalises to every "publish the verdict" fix in this project's recent history**, which is most of
   them: `24REC-P8` (publish the tamper verdict), `24REC-P9` (publish the writer's set), `24GUARD-P3`'s
   pending fix (publish `Degraded` to the wire and the RECORD). *For each: what is now in the payload, who
   can read the sink, and does zeroize reach it?* **`24GUARD-P3`'s fix should be gated on this before it is
   written, not after.**
2. **Class-sweep the law a fix's own comment states** (C1) — carried forward from pass 79, cleared here.
3. **Trace a new artefact against the destruction perimeter.** For any file the product newly creates: is
   it in a `cryptoshred.Half`? in a canary scan's root? is the canary the right *kind* of secret?
4. **Differential boot on a fail-closed precondition** (§3) — run the same failure twice, once with the
   diagnostic channel the product actually has in production and once with the one the developer has.
5. **Reach the payload through the product's own front door**, not a replica — real `superd` + real `scd` +
   real HTTP + real token, so no step is asserted.
6. **§4b intent pass**, `docs/00` re-read from the file, self-check first.

⚠️ **Coverage note.** This pass broke the eight-consecutive-pass concentration on the record/`cmd/scd`
front and went to the unit accepted this round. Class 1 is new and produced all three findings, so this is
not exhaustion. **Still owed and now owed twice: a directed probe at a unit the builder has NOT touched
recently** — the standing candidate `gates/L2.2`'s own append-only surface was again not reached (seen only
through tripwire 4). **`api/grounding` + `services/guard` was covered by pass 79; the boot seam is covered
here; `gates/L2.2`'s surface is the outstanding one.**

Toolchain go1.26.4, **all verdicts RUN, not READ.** `/tmp/p80`, `/tmp/p80run`, `/tmp/p80e2e`, `/tmp/p80f`,
`/tmp/p80corp*` destroyed; all spawned `superd`/`scd` processes reaped.
