# PROVER PASS 111 — out-of-loop falsification at `d3e16b22`

**Date:** 2026-08-10 · **HEAD at orientation:** `d3e16b22` · **Last prover pass:** 110 at `a50a1ee1`
**Accepted since:** `gates/seal-readback` (reviewer r80, `dd881730`), the `g-abs-d` and `g-img-b` mutant
repairs, and the operator's `H1-SCOPE` ruling (`4410227c`).

All probes were run on a disposable copy at `/tmp/scprobe`. The live tree carries only this file and the
`OPEN-FINDINGS.md` rows.

---

## §0 — READ THIS FIRST: `main` IS PARKED ON AN APPLIED MUTANT, RIGHT NOW

`HEAD` (`d3e16b22`) **is** an interrupted exam's temp-commit, and it is not a stale marker — it carries a
**live mutation of production code**:

```
commit d3e16b22  "temp-mutant g-rbk-b-the-membership-test-is-replaced-by-the-structural-reading.sh"
 services/knowledge/seal_image.go | 5 ++---
```

```diff
 func parseCertify(path string) error {
 	...
-	if derr := certifyImageDeclaresTheMission(db); derr != nil {
-		return derr
-	}
+	// MUTANT (24SPILL-P38 (P-b)): quick_check walks every page of the image, …
 	return certifyImageReadsOut(db)
 }
```

**`24SPILL-P36`'s membership test is unwired from the product.** `certifyImageDeclaresTheMission` still
exists, is still perfectly correct, and has **ZERO production callers** — measured:

```
$ grep -rn "certifyImageDeclaresTheMission" --include="*.go" .
services/knowledge/p38_readback_coverage_probe_test.go:49    ← test
services/knowledge/p38_readback_coverage_probe_test.go:324   ← test
services/knowledge/p38_image_domain_probe_test.go:122        ← test
services/knowledge/seal_image.go:382                         ← the definition
```

⭐ **A REFUSAL PRESENT IS NOT A REFUSAL REACHED** — this project's own law, arriving as the actual state of
`main`.

This is the **third** occurrence of the parked-temp-mutant incident (2026-07-31 justfile; the `e9ddccb5` dry
pass; now). The detector works and nothing runs it: `--exam-residue` is an orientation *ritual* recorded in
prose, enforced by no hook, no gate and no pre-commit.

### What each channel says about a tree whose seal has lost half its certification — MEASURED

| channel | verdict at `d3e16b22` | sees it? |
|---|---|---|
| `git status` | clean | ❌ |
| `go build ./cmd/scd` | `BUILD_OK` | ❌ |
| `go vet ./services/knowledge/` | clean | ❌ |
| `go test ./services/knowledge/` | **`ok … 70.624s`** | ❌ |
| the builder's own §6.1 coverage census | **`130/130, 100.0 %, 0 laundered`** — PASS | ❌ |
| `scripts/mutants.sh --exam-residue` | RED, names the sha | ✅ |
| `go test -tags gate ./gates/seal-readback/...` | **FAIL** (`TestGRbkB…/4`) | ✅ |

Reverting the single commit returns `G-RBK-b` to `ok … 24.798s`, so **`d3e16b22` is the entire problem** —
nothing else in the tree is implicated.

### The harm, in the product's own words (from the gate run at `d3e16b22`)

`DROP TABLE record` leaves a database `PRAGMA quick_check` answers `"ok"` over. With the membership test
unwired, the seal is blind to it:

```
act:        DROP TABLE record (the membership half of the shipped certification)
Close():    <nil>                      ← THE SEAL REPORTS THE SHUTDOWN CLEAN
next boot:  REFUSES — "it was sealed attesting 60 record row(s) (tail "abe0591c0ac9")
            and the store inside it carries 0"
```

**Tripwire 1 in its strict form still holds** (the boot refuses; the box does not degrade to open). What is
lost is the **seal-time** refusal — the operator receives an authentic artefact that will not open, with
nothing said at the moment they could still act. That is `gates/corpus-address` §2 P2's own sentence: *a
refusal with no route back is a destruction with better manners.*

**This is not mine to fix (§5).** It is one `git revert d3e16b22` plus `--exam-clear --dismiss d3e16b22`, and
it is the operator's call.

---

## §1 — `24SPILL-P44` — the coverage census measures the DETECTORS, not the CERTIFICATION

**Where:** `services/knowledge/p38_readback_coverage_probe_test.go:43-50` (`p38CertifyHalves`), the evidence
behind `gates/seal-readback` CONTRACT §6.1 and `REPORT-seal-readback-builder.md`'s headline
*"§6.1 coverage SWEPT: 0/130 → 130/130, 0 laundered"*.

**Property claimed.** §6.1 asks *"what does the certification now read, and over what fraction of the
image — as a claim about the whole file"*. The number is quoted as a property of **the certification**.

**Effect measured.** `p38CertifyHalves` calls the two halves **directly**:

```go
return certifyImageDeclaresTheMission(db), certifyImageReadsOut(db)
```

It never goes through `parseCertify`, and `parseCertify` is the only thing `certifySealedImage` calls. So the
census is structurally incapable of observing whether either half is **wired**. Run at `d3e16b22`, with the
membership half unwired from the product:

```
=== §6.1 COVERAGE — 634880-byte image, 155 pages of 4096 bytes, 400 chunks + 200 record rows ===
  leaf pages carrying 24SPILL-P38's act ................ 143
  ... whose mutation COSTS THE MISSION a full row read . 130
      caught by the reading THIS FIX ADDS .............. 130
      caught by NEITHER (still laundered) .............. 0  []
⭐ … the certification after it catches 130 (100.0 %).
--- PASS
```

**100.0 %, zero laundered, PASS — over a product from which one of the two measured statements had been
deleted.**

The two probe tests that *do* call `parseCertify` (`p38_image_domain_probe_test.go:161`, `:168`) feed it only
inputs both halves agree on — a corrupt image (caught by `quick_check`, still wired) and an honest one. The
one input class that **distinguishes** them — `DROP TABLE record`, where the builder's own table records
*"the membership DETECTS · quick_check BLIND"* — is never fed to `parseCertify` outside the gate. ⭐ **The
builder wrote the table proving the detectors do not nest, and then never sent the non-nesting input through
the seam.**

**Why the gate and its mutant both missed it.** They did not: `G-RBK-b` reds correctly. The gap is that the
**fast, always-run channel** — the in-package suite carrying the unit's own acceptance evidence — is blind,
so between full gate runs the census is a *false affirmative* about the shipped product. `--verify-applies`
cannot see it either: the mutant applies cleanly and the anchor is intact.

**Reachability / blast radius.** No attacker. Any future edit that unwires either half from `parseCertify` —
a refactor, a "this looks redundant" cleanup (exactly the diff `g-rbk-b`'s header argues a real person
ships), or an interrupted exam — leaves 130/130 standing as the recorded evidence. This is `24SPILL-P43`'s
own law one level up: **the census's logic is right and its subject is the wrong object.**

**The shape of the fix (properties, not code).**
- **(P-a)** The coverage evidence must be produced **through the product's certification entry point** —
  `parseCertify` or `certifySealedImage` — so the fraction is a claim about the certification and not about
  two functions that happen to exist. Attribution *per half* is still wanted; take it by driving the seam and
  attributing the refusal, not by calling the halves.
- **(P-b)** The census's domain must include at least one payload from **each** row of the unit's own
  non-nesting table, `DROP TABLE record` in particular — a census whose inputs are all agreed-on by both
  detectors cannot measure that there are two.
- **(P-c)** ⚠️ A gate arm asserting *"`certifyImageDeclaresTheMission` has ≥1 production caller"* would be a
  grep, and `docs/04` #5 has fired on exactly that shape before. The gateable property is behavioural: **over
  an image whose only defect is a dropped appliance table, `certifySealedImage` refuses.**

---

## §2 — `24SPILL-P45` (LOW) — "refusing to reopen onto nothing" tests the artefact's BYTE LENGTH

**Where:** `services/knowledge/sealed_open.go`, in `ReopenCorpus`:

```go
corpus, err := readStagedCorpus(plaintextCorpusPath, filepath.Dir(oldWork))
if len(corpus) == 0 {
    return nil, fmt.Errorf("knowledge: reopen: ingested corpus %q is empty — refusing to reopen onto nothing")
}
```

**Property claimed.** The refusal names *reopening onto nothing*. **Effect measured:** the test is on the
file's byte count; a well-formed, schema-complete artefact carrying **zero chunks** is 69 632 bytes, so
`len(corpus) == 0` is false and it is promoted. Measured end to end on the product's own route:

```
THE MISSION IS SERVING: Retrieve("valve") => 50 chunks, first cited as "d000.pdf#p0"
the artefact an empty ingestion run produces: 69632 BYTES, 0 chunks, schema complete, opens cleanly
PROMOTED. After: Retrieve("valve") => 0 chunks, err=<nil>
the staged artefact after the promotion: no such file or directory   (shredded by the defer ⇒ no way back)
corpusExtent: count=0 digest=ae7403af… err=<nil>
VerifyRecord: <nil>
Close:        <nil>                    ← the SEAL reports the shutdown CLEAN over the emptied mission
```

The serving corpus is replaced by nothing, the artefact is shredded, and **every self-report the box has says
healthy.**

**Reachability — and this is why the grade is LOW, stated plainly.** The blessed route is closed by the
producer: `ingestion/ingest.py:118` refuses an empty corpus dir and **`:181` refuses *"no chunks produced …
refusing to write an empty corpus"***; `cmd/scd/provision_ingest.go` writes to `corpus.db.staging` and
promotes only on exit 0. So today this needs an artefact placed at the staging path by something other than
the pipeline, or a future change to the pipeline's refusal. It is a **defence-in-depth gap and a latent hole
one feature away**, not a live breach — recorded because `ReopenCorpus` explicitly distrusts this same
artefact for *structure* (`takeCorpusInventoryCustody`, whose own comment calls an ingestion artefact *"the
cheapest reach this finding has — no scratch access, no live box, no mission key"*) while trusting it for
*content-presence*, and because the consequence is silent, irreversible destruction of a serving corpus.

**Fix shape.** The emptiness question should be asked of the **corpus** and not the **file** — the promotion
already computes `corpusExtent(...).Count`, so the value is in hand at the point of decision. Refusing at the
promotion, where the mission that is serving is untouched, is `24SPILL-P40`'s own principle, already
implemented ten lines above for *space*.

---

## §3 — CLEARED THIS PASS (do not re-run blind)

- ⭐ **The promotion's domain is COMPLETE for single-page corruption.** Every page of a staged ingestion
  artefact (98 304 B, 4 096 B pages, **24 of 24** b-tree pages, 120 chunks + FTS + sources), cell-count
  inflated in turn and promoted through the real `ReopenCorpus`: **24/24 REFUSED**, positive control (honest
  artefact) promoted and served. The comment asserting *"a corrupt/unopenable corpus … fails HERE"* **holds**.
  `24SPILL-P38`'s domain argument does **not** reproduce one door upstream.
  - ⚠️ **A fixture artefact caught and corrected, recorded because it is the same failure I audit.** The
    first run left `corpus_chunk_source` empty; its root page (page 13) was the **one page of 22** the
    promotion accepted, and I nearly filed it. `dbstat` attribution named the object; populating the table
    turned the sweep to 24/24. **An empty table cannot be harmed by inflating its cell count.**
- **Both non-adversarial availability shapes at the promotion REFUSE** — truncation to 60 % (`database disk
  image is malformed (11)`) and a zero-filled final page (`24SPILL-P28`'s attestation refusal). The
  availability spine holds at this door.
- **A dropped FTS index is REBUILT** by `takeCorpusIndexCustody` at the promotion; retrieval is unharmed.
- **`chunkSources` returning nil over a dropped `corpus_chunk_source` is DOCUMENTED, DELIBERATE tolerance**
  (`store.go:736-739`: *"absence is honestly represented"*), not a defect. Probed and dismissed on the merits.
- **Zero request-derived filesystem paths in `cmd/scd`** — all 11 `filepath.Join`/`os.ReadFile`/`os.Open`
  sites derive from flags (`runDir`, `provisionStagingDir`) or constants.

---

## §4 — TRIPWIRES: ALL FIVE EXECUTED, ALL FIVE HELD, EVERY ONE WITH A POSITIVE CONTROL

- **T1 — the seal fails closed.** Positive control first (honest 57 523 B artefact reopened and served), then
  **five** tamper shapes, all REFUSED: one flipped byte, truncated to half, all zeros at the same length,
  **ABSENT**, and — new this pass — **replaced by another mission's artefact**. The last three are the ones
  that matter: `cipher: message authentication failed` with the commitment *still opening under the same
  key*, so the refusal correctly says *the key is not the fault*.
- **T2 — the sandbox denies network, BY ENFORCEMENT, on this hardware.** Prover's own listener; the
  **unsandboxed dial ARRIVED** (control), `print(6*7)` ⇒ `42` (non-vacuity), then five escape shapes:
  `socket.create_connection`, raw `AF_INET` connect, outbound UDP/53, `urllib` to a public host, and binding
  a listener of its own ⇒ four `denied`, one `error`, **zero stdout**, and **zero connections arrived**.
- **T3 — provenance never launders.** `24SPILL-P35`'s forging covering index + poisoned `sqlite_stat1`, built
  from a separate process, schema text swapped to look honest. **Non-vacuity control: index present=1, the
  forging expression really does yield `T1`.** `Store.Query` served **3 entries, all `tier="T3"`, zero
  laundered**, and the seam's **EFFECT** confirmed: `SELECT count(*) … WHERE name='ix_p111_cov'` ⇒ **0**.
- **T4 — the record is append-only.** `DELETE` and `UPDATE` from a separate process both refused at the
  trigger (`record is append-only (docs/02 L2.2) (19)`), with a **non-vacuity control** proving that same
  process can `CREATE`/`DROP` its own table. The documented gap holds as documented: a forged `INSERT` lands
  and the chain **names** it — `chain break at seq 5 — prev_hash mismatch`.
- **T5 — no unauthenticated file read on the loopback API. ⭐ RE-RUN LIVE THIS PASS; pass 110's carry is
  DISCHARGED.** A real `scd` booted on `127.0.0.1:64577`; **42 live requests** over all 14 routes ×
  {no token, wrong token, right token}: **13/14 return 401 to both no-token and wrong-token**, `/v1/status`
  the documented tokenless carve-out. Five traversal shapes (`?tag=../../../../etc/passwd`, percent-encoded,
  path-segment, and authenticated) — **nothing leaked**; `401`/`404`, and zero `/etc/passwd` content in any
  authenticated body.

---

## §5 — PROBE CLASSES RUN THIS PASS: 6, TWO NEW

1. ⭐ **NEW — INTERROGATE THE TREE'S OWN STATE BEFORE ITS CODE.** The first question is not "is this unit
   right" but "is the tree I am auditing the tree the loop thinks it committed". It paid immediately, and it
   is the only class that could have.
2. ⭐ **NEW — ASK WHETHER A UNIT'S ACCEPTANCE EVIDENCE GOES THROUGH THE SEAM IT IS EVIDENCE ABOUT.** Run the
   acceptance probe against a product with the property removed; if it still passes, the probe was measuring
   something else. Generalises directly: *every census in this tree that calls an unexported helper directly
   while its report describes the product's behaviour.*
3. **Test the property a COMMENT asserts** (`sealed_open.go`'s *"fails HERE"*) — cleared it, which is a
   result.
4. **The domain sweep one door upstream** — `24SPILL-P38`'s question re-asked at `ReopenCorpus`, over the
   whole class (24/24 pages) rather than a sample.
5. **Shape variation against one detector** — structural loss vs. partial write vs. zero-fill vs. row
   deletion, each labelled with its `docs/00` reach so the H1-SCOPE ruling can grade it.
6. **The tripwires**, each with a positive control and an effect check.

⚠️ **On my own coverage, honestly.** Pass 110 said *"the next pass should open an attacker-shaped family, or
say plainly that it did not."* I did open one — the poisoned provisioning artefact at `ReopenCorpus`, which
the `H1-SCOPE` ruling puts explicitly in scope — and **it came back almost entirely clean** (24/24 pages,
both availability shapes, the FTS rebuild). That is a real result and not a dodge, but it means the pass's
two substantive findings are again **coverage/evidence** findings rather than attacker findings. The one
place I did not reach is the durable **staging path between `ingest.sh`'s write and `ReopenCorpus`'s read** —
a poisoned-artefact window on durable storage that the H1-SCOPE ruling does **not** exclude. **That is the
next pass's first move.**

**§4b NOT RE-RUN.** `24INTENT-Q6` was **adjudicated by Dave on 2026-08-10** (`4410227c`, the `H1-SCOPE`
ruling) — the standing reason for deferring §4b is discharged, and the next pass should run it properly
against the *new* boundary rather than the old one. I re-read `docs/00` §3 and §5 from the file before
grading every row above, and used the ruling's two in-scope reaches as the grading axis throughout.
