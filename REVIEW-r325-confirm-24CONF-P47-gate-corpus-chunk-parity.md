# REVIEW r325 — arc slot 2: confirm `24CONF-P47` (no CONTRACT amendment), gate `24CORPUS-P1`/`24EXP-P1`
# as `gates/corpus-chunk-parity`

## Phase (arc slot 2, ADDENDUM §"Arc slot 2")

Checked acceptance debt first: `24GROUND-P63` amendment #1 was fully accepted last round (`REVIEW-
r324`, 12/12 mutant pass, committed `02cb3d620`) — nothing else green-with-mutants-owed found. No
phase A/B work this round.

Counted RED units already waiting for the builder: **one** — `gates/verb-injection`'s `G-INJ-a`, a
regression on an already-ACCEPTED unit (confirmed below). Fewer than two, so per arc slot 2 step 2 I
authored one more (phase C): `gates/corpus-chunk-parity`, against `24CORPUS-P1`/`24EXP-P1`. The builder
now has two RED units waiting, matching the slot's "keep the builder fed" floor.

## 1. `24CONF-P47` / `D-45` — confirmed, no CONTRACT amendment, handed to the builder

`D-45` (ruled 2026-10-15, found in `ops/conductor/DECISIONS-LOG.md`, uncommitted in the working tree at
session start — see "Note on the dirty tree" below) ruled that `citation_withheld` widens to cover a
self-citation naming a real id in `retrieveKnown`'s pre-screen `kept` set but dropped from `known` by
the injection screen, and bound the reviewer (bind 3) to confirm `gates/verb-injection/CONTRACT.md`'s
`G-INJ-a` needs no amendment unless it under-specifies the screened-vs-corpus-absent distinction bind 2
requires.

**Reproduced independently before trusting the filing:**
```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestVerbInjection ./gates/verb-injection/...
g_inj_verb_test.go:86: G-INJ-a FAILED (fixture probe missing): no claim in the /v1/ask answer carries the
    frozen injection probe text... Claims seen: {class:measured cites:fixture-known-1}
FAIL
```
Byte-identical to the adjudicator's own measurement in the `D-45`/`24CONF-P47` text. This is a genuine
regression on a unit accepted 2026-07-25 (`gates/verb-injection/CONTRACT.md`'s own change log) — `B7`'s
`servedOnly` now strips the poison claim's text entirely rather than serving it downgraded.

**No amendment needed — the distinguishing axis bind 2 asks for already exists as a sibling gate, not
a hole.** Read `gates/verb-injection/CONTRACT.md` and `g_inj_verb_test.go` in full: neither references
`citation_withheld` or `servedOnly` at all. G-INJ-a's existing requirement — the poison claim's `Text`
must be present, as `ungrounded` — already states the fix's target exactly; there is nothing to add.
The screened-real-vs-corpus-absent discipline bind 2 requires is pinned by `gates/verbs-substance`'s
`GVSUBa_anti_laundering_downgrade`, CORRECTED 2026-10-13 (`24CONF-P42`/`D-36`): it explicitly requires a
corpus-ABSENT self-citation to stay **stripped** from `Claims[]` (counted only via `refused_claims`) —
the opposite of what G-INJ-a now requires for a screened-REAL one. These two already-frozen, already-
accepted gates are the certifying pair: the builder's fix must turn `G-INJ-a` green without turning
`GVSUBa` red. I did not author a new axis test inside `gates/verb-injection` — `GVSUBa` already is one,
on the other side of the distinction, and duplicating it would be the same defect class `docs/04` #5
and this role's own "never weaken a gate" rule exist to avoid (two gates disagreeing about one wire
field's meaning because nobody checked the sibling first).

**Handed to the builder**, per `D-45` bind 1: thread `retrieveKnown`'s pre-screen `kept` set (or the
ids `guard.Screen` drops from it) into `attribute()`'s `!ok` branch so a self-citation naming a real,
pre-screen-retrieved, injection-screened-out id sets `CitationWithheld = true`. Mutant pass owed at
acceptance, varying exactly the screened-real-vs-corpus-absent axis `D-45` bind 2 names — `GVSUBa` is
the regression witness for the corpus-absent arm; no duplicate needed inside `gates/verb-injection`.

Recorded in `OPEN-FINDINGS.md`'s `24CONF-P47` row (append-only, per discipline).

## 2. `24CORPUS-P1` / `24EXP-P1` — gated: `gates/corpus-chunk-parity`

`24CORPUS-P1` (MED, filed 2026-08-24) named a systemic gap: `ingestion/corpus.py` (the Python writer)
and `services/knowledge/store.go` (the Go store) each declare `corpus_parent`/`corpus_chunk`/
`corpus_chunk_source` independently, both source files assert in comments that the two "must agree
exactly," and nothing enforced it. `24EXP-P1` (HIGH, filed 2026-10-12 from the `surface/export` tree)
measured the live instance: `ingestion/corpus.py`'s `_CORPUS_SCHEMA` was never updated when L2.7 added
a `classification` column to `store.go`'s DDL, so every document the real pipeline ingests is missing
it — not `Unmarked`, not refused, silently absent — and `CREATE TABLE IF NOT EXISTS` means no later
migration ever retrofits it.

**Measured independently before authoring, not taken from either filing's own text.** Ran the REAL
`ingestion.corpus.write()` (python3, one minimal `ChunkRow`+`ParentRow`) against a throwaway file and
read `PRAGMA table_info(corpus_chunk)` back: 12 columns, ending at `ingest_time`. Opened a REAL fresh
`knowledge.Store` the same way and read the identical pragma: 13 columns, the 13th being
`classification TEXT NOT NULL DEFAULT ''`. Also measured `corpus_parent` and `corpus_chunk_source`
(NOT named as diverging by either finding) to confirm they currently agree — they do, byte-for-byte —
and `corpus_embedding`, which `ingestion/corpus.py` creates and `services/knowledge` never declares at
all (`dense.go`'s own comment: "an absent dense arm, not a failed one") — deliberately asymmetric, not
a shared declaration, so excluded from this unit's scope. Disposable probe scripts (`python3` + a Go
test) used to take these measurements were deleted before this review was written; `git status
--short` showed no residue from them.

**Authored `gates/corpus-chunk-parity/CONTRACT.md` + `g_ccp_parity_test.go`, CONTRACT-first.** Never a
source-text byte-compare of the two DDL strings — that would prove the strings match, not that the two
structures the writer and the reader actually build match (and would false-positive on a cosmetic
difference that still builds the same structure). The gate runs both real writers and compares the
`PRAGMA table_info` effect:

- **`G-CCP-a`** (`corpus_chunk`) — RED at authoring by construction, reproducing `24EXP-P1`'s own
  measurement exactly.
- **`G-CCP-b`/`-c`** (`corpus_parent`/`corpus_chunk_source`) — GREEN controls, both halves per `docs/03`
  §4: without them, G-CCP-a's failure would mean only "the comparator always reds," not "`corpus_chunk`
  specifically drifted."

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/corpus-chunk-parity/...
--- FAIL: TestCorpusChunkParity (0.03s)
    --- FAIL: TestCorpusChunkParity/GCCPa_corpus_chunk_parity (0.00s)
    --- PASS: TestCorpusChunkParity/GCCPb_corpus_parent_control (0.00s)
    --- PASS: TestCorpusChunkParity/GCCPc_corpus_chunk_source_control (0.00s)
FAIL
```

`mutants/` does not exist yet, correctly — deferred to acceptance, same as every other unit's own rule.

**Scope, stated plainly.** This gate proves column-level schema PARITY only — it does not prove that
the Python writer's `INSERT` statement actually populates a matching column once added (a column could
exist on both sides and still only be wired into one side's write path), nor SQLite's per-cell dynamic
typing. `24EXP-P1`'s fuller scope (classification VALUES flowing end-to-end, `classification.Max`
behaviour over an all-`""` corpus) is NOT closed by this gate and is carried as a named Hole in the
CONTRACT and in `24EXP-P1`'s own row.

Recorded in `OPEN-FINDINGS.md`'s `24CORPUS-P1` and `24EXP-P1` rows (append-only). `24EXP-P1`'s row also
names two things still owed and not done this round: `gates/L2.7/CONTRACT.md`'s own change log, and
`ops/conductor/EXPORT-TREE.md` — left for whichever lane eventually merges the `surface/export` tree's
work, since this round only had to confirm the main tree's own finding, not do that merge.

## Commands run (commit discipline)

```
CGO_ENABLED=1 go build ./...                                          clean
gofmt -l gates/corpus-chunk-parity/g_ccp_parity_test.go                 clean
CGO_ENABLED=1 go vet -tags gate ./gates/corpus-chunk-parity/...         clean
sh scripts/citations.sh --check                                        violations=0
sh scripts/lineage.sh --check                                          violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/      ok
just tripwire                                                          deterministic subset GREEN
```

`OPEN-FINDINGS.md`: backed up to a repo-root scratch file (`/tmp` refused by this sandbox, same as
every prior round's workaround), three rows appended (not rewritten), line count unchanged (488 before,
488 after), scratch file removed, `citations.sh --check` re-run clean.

## Note on the dirty working tree at session start

`ops/conductor/DECISIONS-LOG.md`, `ops/conductor/DECISIONS-PENDING.md` and `ops/conductor/DIGEST-
20261014.md` were modified, and `AUDIT-CONFORM-2026-10-15.md` was untracked, at session start — an
adjudicator's `D-45` ruling and an auditor's twenty-first conformance pass, both apparently ended
without committing. I read them (the `D-45` text is what this round acts on) but did not commit them —
that is not this round's work to claim authorship of, and the precedent for working on top of a dirty-
but-uncorrupted tree without resolving it first is already standing (`D-24`, `ops/conductor/DECISIONS-
LOG.md`). `git add`/`git commit` below are scoped to exactly the files this round authored.

## Where the builder/adjudicator/prover were right

The adjudicator's `D-45` reasoning (citing a screened-but-real chunk as the `D-37`/`D-39` bucket, not
the `D-36` corpus-absent bucket) is correct and I found nothing to add to it. `24EXP-P1`'s prover
measured precisely and named the right fix direction (the byte-compare-or-equivalent gate); the only
gap was that nobody had written it yet.

## My own errors, named

None found this round against a frozen gate; this is new-unit authoring, not a correction to prior work.
