# REPORT — bundle session 4: sealed corpus, self-knowledge, chunker fix

**Mode:** ATTENDED (Dave operator, Claude Code builder). **Date:** 2026-08-23.
**Authority:** `docs/00-PRODUCT.md` §6 > `docs/03-METHOD.md` §7.
**Commits in scope:** `27bc865ba` **through** `7a0822895` — 11 commits inclusive of the base
(`git log 27bc865ba..7a0822895` lists the 10 that follow it). All on `main`.

*Structural note: the task names `REPORT-BUNDLE-SESSION-3-2026-08-23.md` as the template. **That file
does not exist**, in the working tree or anywhere in git history — `REPORT-BUNDLE-SESSION-2-2026-08-23.md`
is the only prior report. This report follows the section list the task specifies, in the header-block and
evidence-table style of session 2.*

---

## 1. Headline

**The corpus now survives restart — `24WIRE-P1` is closed.** Gap A alone was sufficient: making the sealed
path trigger automatically when SE custody is active means `provisionDEKWithSE` selects *reopen* on
subsequent boots through its existing `dekblob.Inspect` logic, so no Gap B was needed — and Gap B as
specified would not have been safe. The self-knowledge corpus is live (`docs/` ingested whole, **337
chunks from 10 documents**) and the appliance answers factual questions about its own architecture with
`MEASURED`, cited claims.

---

## 2. What landed

### 2.1 `24WIRE-P1` Gap A — the sealed path auto-triggers on SE custody (`b4e25bd26`, `975e65716`)

- `cmd/scd/main.go`: `if *missionKeyFile != ""` → `if *missionKeyFile != "" || effectiveSECustody`, with
  the `effectiveSECustody` derivation moved **above** the branch because it is now part of the condition.
- `provisionSealedStore` ignores `keyFile` in SE mode — `provisionDEKWithSE` generates the DEK internally
  — so an empty `keyFile` on that path is correct, not a hole.
- **Gap B was not built.** `dekblob.Inspect` already selects reopen vs. create. The spec's sketch selected
  the reopen with `os.Stat(dekPath)`, which is exactly the stat-based selection `dekblob.Inspect` was
  built to replace (`24PROV-P4`: *"reopen selected by 'the read succeeded' … mints a fresh random DEK over
  a provisioned one"*). Its premise — *"on subsequent boots scd falls through to the cold open"* — was true
  only **because of** Gap A's wrong condition, so fixing the condition fixed both boots.
- **Migration hazard, measured before deployment.** `dekblob.Inspect` refuses store-present-with-blob-absent
  as `errMissionLost` (*"a missing blob beside a live store is evidence of loss, not of newness"*). That is
  correct and must stay, but it is the state of any box already running an **unsealed** `store.db`, which
  after Gap A `Fatalf`s on every boot and KeepAlive-thrashes. This box's pre-existing unsealed store
  (6 record rows, 0 corpus chunks) was backed up and moved to `store.db.unsealed-preSE` before launch.
  Documented in `docs/05-REPO.md` §3.1 (`88a3b3727`).
- **Criterion 4 measured twice.** Two `launchctl kickstart -k` cycles; after each, `/v1/library` still
  returned the corpus and the question still returned `class=MEASURED` with its citation. `store.db` is
  written as ciphertext (73981 B) on shutdown and reopened through the SE-wrapped DEK on the next boot.
- **And it survived a real bundle upgrade.** The sealed store reopened after `/Applications` was replaced
  with a freshly built, notarised bundle — a stronger condition than the restart criterion asks for.

### 2.2 `G-ATTR` mutant re-certified for the numbered-ref world (`5a0648e67`)

- `cmd/scd/attribute.go:133` held unreachable code (`go vet`: `unreachable code`): the `24GROUND-P28`
  `ResolveCitation` block was stranded below a `return` by the `5a203edf1` numbered-refs rewrite, together
  with a comment describing an acceptance rule that no longer ran.
- The dead block was removed and its explanation condensed to a NOTE on the live return.
- The certifying mutant was re-targeted: its old anchor was gone, so it now replaces the `strconv.Atoi`
  error path with a fail-open that defaults to `admitted[0]`.
- **Re-measured at this report:** `--apply` reports `RED (gate TestGATTRa_AnEchoedAttributionReplyCitesNothing
  caught it; GREEN before the mutation)`, and `go vet ./cmd/scd/` is clean. Before `5a0648e67` the same
  runner reported `GREEN … the gate is VACUOUS`.

### 2.3 Roster injection (`a051c5946`)

- `cmd/scd/verbs.go` appends the active model's name, tier and capability to the ask and report prompt
  text on every call, from the verified `entry` in `sess.Model`.
- **Verified:** *"What model are you using?"* → *"I am an AI model based on the olmo3-instruct:7b
  architecture, which is part of the T1 tier."* Class `ungrounded`, which is **correct** — a roster row is
  not a corpus fact. The envelope simultaneously carries `producer.tier = unattested`, which is the
  `24LOADOUT-P5` distinction between the row the operator signed for and what this ask established.

### 2.4 `docs/05` field box-setup prerequisites (`88a3b3727`)

New §3.1: `pip3 install pypdf`, embed-model keepalive via the per-model pin, and the SE migration step for
an existing unsealed store.

### 2.5 `24INGEST-P1` — chunker size bound (`548273601`, `7fc454191`, `7a0822895`)

- **Finding.** `_chunk()` split on blank lines only, with no size bound. A paragraph exceeding
  `nomic-embed-text`'s context (ledger row's measured boundary: ~7040 chars for table content, ~10200 for
  prose) draws HTTP 500 `{"error":"the input length exceeds the context length"}`, and the ingest is
  fail-closed — so the whole corpus aborts and the operator sees only a withheld byte count.
- **Measured:** `docs/` failed on **2 of 370** chunks, both the `| Date | Change | Reason |` change-log
  tables — 14317 chars in `00-PRODUCT.md`, 8442 in `01-ARCHITECTURE.md`. A table has no blank lines, so
  the whole table is one chunk.
- **Fix.** `_CHUNK_CHAR_LIMIT = 4_500` and `_split_oversized()`, three passes: sentence → line → hard cut.
  **Not** the spec's `re.split`/rebuild approach — see §4.
- **Measured across `docs/`:** **375/375** chunks satisfy `text[start:end] == chunk_text`; **0** over the
  limit; all 375 embed against the live model with **0 refused**. The 14317-char table became **4**
  sub-chunks (max 4495), the 8442-char table **2**.
- `docs/` now ingests whole: **337 chunks, 10 documents**, `00-PRODUCT.md` contributing 26 and
  `01-ARCHITECTURE.md` 76 where both previously contributed **zero**.

---

## 3. Self-knowledge demo

```
Q: What is every verb response?
   class=MEASURED   cited 8df2422bd6b5… → docs/07-APP-API.md
   "Every verb response is an `api/envelope.Envelope` (or an array of the
    `grounding.Claim`s inside one)."

Q: What model are you using?
   class=ungrounded  (correct — a roster row is not a corpus fact)
   "…based on the olmo3-instruct:7b architecture, which is part of the T1 tier."

Q: What happens when Zeroize is triggered?
   class=ungrounded  (correct — a synthesis across several chunks)
   answer content correct: deletion of the persistent SE key and the wrapped DEK blob
```

The Zeroize result was checked rather than assumed: `grounding.ChunkBacksClaim` returns **false for all 12
zeroize-mentioning chunks** against that claim. No single chunk states it, so a per-fact veto refusing to
cite one is `docs/00` §2 holding — the same boundary as `24GROUND-P9`. The control on the same corpus is
the `MEASURED` answer above, so the pipeline grounds; what varies is claim shape.

---

## 4. Spec errors caught before deployment

Two, and both would have done silent harm.

**Gap B would have regressed `24PROV-P4`.** Its sketch selected the reopen with `os.Stat(dekPath)` — the
stat-based selection `dekblob.Inspect` exists to replace. Not built; the arc closed without it.

**The spec's `_split_oversized` corrupted the locator.** It `re.split`s on the separators and rebuilds each
segment with `cur += part + " "`, advancing offsets by the **rebuilt** length. `re.split` consumes a
separator that may be a newline or several spaces and the join puts back exactly one, so every later offset
drifts and `text[start:end] != chunk_text` — the `docs/02` L2.4 field-2 locator, which is what lets a
citation point *inside* a source rather than merely name it. **Measured, not argued: 80 of 718 sub-chunks
broken** across `docs/*.md` with the limit forced low enough to exercise the sentence path.

⭐ **It holds for exactly the two chunks that motivated the finding.** A markdown table has no `.!?`, so the
sentence pass never fires and the line pass rejoins `line + "\n"` byte-for-byte. Verifying the fix only
against the case that prompted it would have shipped a silent provenance corruption on ordinary prose.

The shipped implementation keeps the spec's names, constant, three-pass shape and `_chunk` call site, and
changes only the internals: cut points are computed as **indices**, chunks are emitted as `text[a:b]`
verbatim slices, and whitespace is trimmed by moving indices rather than `rstrip()` on a copy. A third
**hard cut** was added because the spec's docstring promises "sentence → line → hard" while its code has
two passes — one unbroken line would otherwise pass through over the limit, which is the exact thing that
aborts a corpus.

---

## 5. Owed / deferred

- **Answer-prompt lift-verbatim tweak**, so synthesis questions like Zeroize can ground. Low priority: the
  veto refusing a synthesis is correct behaviour, not a gap.
- **Multi-model loadout** — T2 entries for the thinking model. One tier is rostered today.
- **`24WIRE-P1` on field boxes.** The sealed store persists; the migration hazard (an existing unsealed
  store must be moved aside) is documented in `docs/05` §3.1 but **not automated**.
- **`24INGEST-P1`'s ledger row is column-misaligned, and still reads `OPEN`.** Measured at this report: the
  main table's header is `| ID | Sev | Unit | Finding | Status |`, and the row is
  `| 24INGEST-P1 | HIGH | OPEN | builder | <finding text + closure> |` — so `OPEN` sits in the **Unit**
  column, `builder` in **Finding**, and the finding text plus `7a0822895`'s closure narrative in
  **Status**. The fix is shipped and the closure is recorded, but a reader scanning the Unit column sees
  `OPEN`, and no automated check catches it: citations and G0.9 both pass. Reviewer's pen.

---

## 6. Repo state

- `main`; working tree clean apart from two pre-existing Xcode user-state files.
- `sh scripts/citations.sh --check` → `violations=0`. `go test -tags gate -run TestG09 ./gates/D0/` → ok.
  `just tripwire` → deterministic subset GREEN. `go vet ./cmd/scd/` → clean.
- `/Applications/superConductor.app` is the notarised, stapled build carrying the bounded chunker
  (notarisation `2ec32e62-c847-4d64-b134-1314fb7ece27`, Accepted), running with a **sealed** mission whose
  corpus survives restart.
- Known pre-existing reds, measured identical with this session's changes stashed at HEAD:
  `gates/provision` `TestGProvA_IngestWiring`, and the `gates/L2.3` / `gates/seal-absence` families.
