# TODO — `24SPILL-P1` (`G-OPLOG-c`, HIGH) and `24SPILL-P3` (`G-OPLOG-d`, MED)

*Builder round b50. Unit: `gates/operator-log`, amendment 1 (`CONTRACT.md` §9/§10). Handed over by
`REVIEW-24SPILL-P1-oplog-accept.md` §6: "THE BUILDER IS UNBLOCKED AND HAS A GATE."*

**HEAD at start: `da4dcdde`.** Both new gates measured RED at HEAD before a line was written — see §1.

---

## 1. BASELINE, MEASURED FIRST (never assumed)

```
$ go test -tags gate -count=1 -p 1 -run 'TestGOPLOGc_' ./gates/operator-log/
--- FAIL: TestGOPLOGc_… (3.64s)
  …/superd-run/target.log   mode=-rw-r--r--  768 bytes  (1 occurrence(s))
  first line carrying it: ingestion: FAILED (fail-closed, nothing written):
      …/corpus/OPLOG-C-MISSION-DOCUMENT-IDENTITY-CANARY-4b7e21d0.pdf: …

$ go test -tags gate -count=1 -p 1 -run 'TestGOPLOGd_' ./gates/operator-log/
--- FAIL: TestGOPLOGd_… (21.00s)
  the supervised child NEVER RAN (no self-measurement) … nothing under the run dir names the sink
  every file the daemon created under the run dir: (none — the daemon created no files at all)
```

**EXACTLY ONE hit for `c`, and it is a relay, not an author.** The canary reaches `target.log` through
`cmd/scd/provision_ingest.go:91` — `log.Printf("… REFUSED (fail-closed): %v\n%s", err, out)` — where `out`
is the WHOLE `CombinedOutput` of `scripts/ingest.sh`. The string itself is authored by
`ingestion/ingest.py:193`. The daemon's own stream carried nothing.

---

## 2. THE RESOLUTION I AM PICKING, AND WHY IT IS NOT A FREE CHOICE

`24SPILL-P1` offers two and routes the choice to Dave. **Dave is not in this loop (§0), so I pick and log.**
But it is not arbitrary — **resolution (A) is architecturally blocked and I can say why in one sentence:**

> (A) is *"bring the sink inside the shred perimeter"*, and `CONTRACT.md` §9 reads that as *"crypto-shred
> destroys what is **encrypted** under the DEK, so a sink genuinely inside the perimeter does not hold the
> identity in the clear"*. **The process that opens the sink is `superd`, and `superd` never has the DEK** —
> the mission key belongs to `cmd/scd` (`main.go:315-330`), which is `superd`'s CHILD. A supervisor cannot
> encrypt under a key held only by the process it supervises. (A) is a different product.

So: **(B) — the producers stop emitting mission-derived substrings on the diagnostic channel.** The row
itself already prefers it (*"this one needs no new destruction path and fits `docs/00` §3 better"*).

---

## 3. THE CLASS, STATED BEFORE THE FIX (`docs/03` — a fix at one site is a hypothesis about a class)

> **The perimeter:** a value is MISSION-DERIVED if its content is determined by the operator's corpus or
> mission. Install paths, staging paths, config values and product-fixed strings are NOT — they exist
> identically on a blank box. **Every mission-derived value that reaches `cmd/scd`'s `log` reaches
> `superd`'s `target.log`, which is durable plaintext outside the seal that no destruction the product has
> can touch.**

### The census — every site adjudicated, not grepped

| site | value | mission-derived? | this round |
|---|---|---|---|
| `provision_ingest.go:91` | `out` — the ingest pipeline's whole `CombinedOutput` | **YES, BY CONSTRUCTION** — the pipeline's only input is the corpus | **FIX (B1)** — measured leak |
| `verbs.go:429` | `d.ID` (corpus chunk id) and `d.Reason` (embeds a second corpus id) | **YES** — the row names *"chunk and document IDs"* | **FIX (B2)** — same class, not exercised by the gate |
| `provision_ingest.go:75/97/112` | `serr` from `ShredCorpusFile(tmpPath)` | no — `<staging>/corpus.db.staging`, a fixed install path | leave |
| `provision_ingest.go:147/154/159` | reopen errors, `stagePath` | no — install paths | leave |
| `main.go:324` (Fatalf) / `:328` | `*missionID` | arguable — the mission LABEL, not a document identity | **HOLE `H-b50-2`**, see §6 |
| `main.go:260/280/289` boot sweep | device nodes, counts | no | leave |
| `operator_zeroize.go:80/87`, `operator_opaccess.go:57` | half names, fixed prose | no | leave |
| `verbs_prod.go:101/144` | guard state, retrieve error | no | leave |
| `superd` (all) | its own paths + errno | no — `superd` never sees mission content | leave |

**The `http.Error` bodies are DELIBERATELY UNCHANGED.** That is the operator's channel (the UI), it is not
durable storage, and resolution (B)'s own words are *"the operator gets a count + an opaque handle"* — the
operator must still learn WHICH document failed. `H-oplog-6` already records that this channel is
`gates/guard-output`'s and not this unit's.

---

## 4. THE MECHANISM — the discrimination must be something the COMPILER carries (b47)

New package **`core/opaque`**. `opaque.Ref` wraps a mission-derived string and implements
`fmt.Formatter` for **every** verb, so `%v`/`%s`/`%q`/`%#v`/`%+v` all render

```
[mission-derived value withheld (24SPILL-P1): 231 bytes, handle=a1b2c3d4e5f60718]
```

and the value is reachable ONLY through an explicitly-named `Reveal()`. That makes every disclosure site
greppable and makes accidental disclosure through a format verb impossible rather than merely unlikely.

**The handle is HMAC-SHA256 under a PER-PROCESS CSPRNG key, not a bare digest.** A bare digest of a
low-entropy string (a filename) is confirmable by guessing; a keyed one is not. Per-process (rather than
per-value random) is what lets the log line and the HTTP body carry the SAME handle so a developer can
correlate the two channels without either channel disclosing anything.

---

## 5. WORK ITEMS

- [x] **B0** — baseline both gates RED at HEAD. **DONE, §1.**
- [x] **B1** — `core/opaque`: `Ref`, `Wrap`, `Format` (all verbs), `Handle`, `Reveal`. Own tests
      (mine, they do not count) proving every verb is opaque and that `Reveal` is the only way out.
      ⚠️ An exported `Len` was written and then DELETED: it had no caller, and A03 cannot see that because
      its scan is blind to exported METHODS (`a03-method-blindspot`). The count is in the rendering.
- [x] **B2** — `provision_ingest.go:91`: withhold `out` from the log; keep `lastLine(out)` in the 422 body
      and append the handle so the two channels correlate.
- [x] **B3** — `verbs.go:429`: withhold `d.ID` and `d.Reason`. ⚠️ See `H-b50-1` — this interacts with
      `gates/known-set` KS-1(a) and must be argued, not just done.
- [x] **B4** — `G-OPLOG-c` green, `G-OPLOG-a`/`-b` GREEN IN THE SAME RUN (`CONTRACT.md` §9 — the trade is
      the failure mode).
- [x] **B5** — `24SPILL-P3`: `superd`'s unopenable sink → **SERVE, AND SAY WHY**. Both arms, not one:
      degrade the child's descriptors to `superd`'s own stream, and record the condition durably under the
      run dir. ⚠️ Must NOT touch `c.Stdout, c.Stderr = s.diag, s.diag` — all three accepted mutants pin
      that line verbatim.
- [x] **B6** — the say-why file must not become `24SPILL-P2` again: **truncate at first write each boot**,
      so a `KeepAlive` boot loop rewrites one line rather than growing forever.
- [x] **B7** — the class's other boot-path refusals in `superd` say why too (`flight.jsonl`, initial spawn)
      — the SAY-WHY half is orthogonal to the fail-closed/serve choice and costs nothing.
- [x] **B8** — `G-OPLOG-d` green.
- [x] **B9** — regression sweep: `gates/known-set`, `gates/provision`, `gates/provision-reopen`,
      `gates/zeroize-*`, `gates/superd*`, `gates/bounded-read`, `gates/guard-output`, `gates/L2.3`.
- [x] **B10** — `--verify-applies` tree-wide AFTER committing (r46's law: every fix is a candidate rot
      event; and a dirty tree reports false ROT tree-wide).
- [x] **B11** — `REPORT-24SPILL-P1-P3-builder.md`.

---

## HOLES

- **`H-b50-1` — fixing `verbs.go:429` makes the ONLY rendering of `dropped` opaque, and `dropped` reaches
  no other channel (`H-r43-1` / `24GUARD-P3`).** `gates/known-set` KS-1(a) exists so *"a refusal an operator
  cannot see"* does not happen. **I claim this trades nothing the operator actually has:** `target.log` is
  readable only with a terminal, and `docs/00` §5 forbids a terminal — so it was never an operator channel,
  which is `24INTENT-Q5`'s own point. `G-KS-c` asserts on the `DroppedChunk` STRUCT, not on this log line,
  so it stays green — verified by running it. **But the practical discharge of KS-1(a) degrades until
  `24GUARD-P3` wires `dropped` to the wire and the record, and this makes that pressure explicit instead of
  masking it behind a leaky log line.** Reviewer's to rule on.
- **`H-b50-2` — the mission LABEL (`*missionID`) still reaches `target.log` in the clear** at
  `cmd/scd/main.go:328`, and at `:324` inside a `Fatalf`. Not fixed, two reasons, and the second is the
  real one: (1) the row's class is *"paths, filenames, chunk and document IDs"* — a mission label is a
  different sub-class and plausibly the operator WANTS it in the daemon's boot line; (2) **`:324` is pinned
  verbatim by `gates/L2.3/mutants/g-l23j-refusal-half-provisions.sh:33`, so changing it ROTS a reviewer's
  mutant.** Fixing one and not the other would be arbitrary, so I fixed neither and handed both over.
- **`H-b50-3` — `superd`'s `flight.jsonl` `Fatalf` is the SAME availability shape as `24SPILL-P3` and
  PREDATES b49.** It is not this row (the row says *"before b49 this condition did not exist"*, true of
  `target.log` only). I am giving it the SAY-WHY half but NOT changing its fail-closed decision: an
  appliance that serves with no audit trail is `docs/00` §3's *"the system reports its own truth"* broken,
  which is a different and worse trade. Ungated either way.
- **`H-b50-4` — the say-why file is a NEW file in the run dir, and I have to justify it not being
  `24SPILL-P1` all over again.** It carries only `superd`'s own paths and errno text; `superd` never sees
  mission content (the child does). Bounded by truncate-per-boot (B6). Named here so the next round finds
  it stated rather than assumed.
