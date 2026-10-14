# REVIEW r297 — gate `24INGEST-P7` (`gates/ingest-nested-corpus`), arc slot 2

## 0. Orientation

`git log --oneline -3` at start: newest `b600446b9` (r296, this arc's reviewer-slot-1 gating `24PERF-P1` /
`gates/perf-entail-sharing`, RED by observation). Per `ARC-SLOT-2.md` §2: acceptance debt first (none —
`gates/perf-entail-sharing` has no mutants dir yet, correctly; nothing else sits green with mutants owed or
broken), then count builder-actionable RED units. Found exactly **one** (`gates/perf-entail-sharing`,
authored this round by slot 1, not yet built) — `gates/grounding-absence-cap`/`-absence-scope` are built but
stuck on `D-40`'s unapplied prepared diff, not "authored, not yet built," so they don't count per slot-1's
own r296 framing. 1 < 2, so this round authors the next gate rather than stopping.

**Next unit, by `ops/conductor/ADDENDUM.md`'s V1-LINE order:** grounding stream (operator-blocked on `D-40`),
`L3.7` (accepted), `24PERF-P1` (just gated), `R3-5`/`24WALR-P3` (both accepted) — then **`24INGEST-P7`**,
HIGH, `OPEN-FINDINGS.md`, "REVIEWER lane — gate-first," pulled into v1-dogfood. Checked it is not already
covered anywhere: `grep -rl "subfolder\|subdirector\|nested dir\|os.walk" gates/ docs/ ingestion/
cmd/scd/provision_ingest.go` — zero hits.

## 1. What I gated — `gates/ingest-nested-corpus`, CONTRACT + `G-INC-a/-b/-c/-d/-e`, RED by observation

**Measured before writing anything**, per §0's "expect to be wrong": built a disposable Python probe (not
committed; `git status --short` clean before and after) that calls the real `ingestion.ingest.ingest_dir`
directly over a temp directory holding `top.txt` at the top level and `notes/nested.txt` one level down,
with `ingestion.embed.embed` monkeypatched to a fixed vector (see §2 on why that stub is legitimate here).
Confirmed directly, not assumed from reading the source:

```
OK:1:0:1          # 1 chunk, 0 (!) skipped, 1 parent — store WRITTEN
store exists: True
```

`notes/nested.txt` is gone with no trace — not even in the `skipped` list `ingest.py:590-597` already
maintains for dotfiles (24INGEST-P4). This is `docs/04` #14, "silent loss reported as success," reproduced
exactly, and matches the measured 2026-09-10 incident this row cites (a 69-document corpus silently
ingested as the 2 top-level PDFs, destroying the previously-served corpus in the same whole-store-REPLACE
call). Also measured the two controls (empty subdirectory; subdirectory holding only a dotfile) — both
currently succeed, which is the correct baseline for a "both halves" gate (CONTRACT.md §"Gates").

**CONTRACT.md commits to REFUSE, not WALK** — the finding names both directions. Reasoning recorded in the
CONTRACT: refuse is the minimal change consistent with the function's own existing fail-closed shape (the
empty-corpus check two lines below already does the same thing), and walking the tree would reopen
`doc_id`/locator invariants `gates/L2.4` (f)/(g)/(h) already froze for the flat case (`doc_id =
os.path.basename(path)` collides across subfolders) — a correct tree-walk is a materially larger unit that
does not exist today and is not gated here.

Five gates, confirmed by running the suite (not asserted):

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/ingest-nested-corpus/...
--- FAIL: TestGINCa_NestedDocumentRefusesTheRun     (did not refuse — the finding)
--- FAIL: TestGINCb_RefusalNamesTheSubdirectory     (nothing to name — depends on (a))
--- PASS: TestGINCc_EmptySubdirectoryDoesNotBlockIngest   (control — empty dir is inert, both now and after)
--- PASS: TestGINCd_DotfileOnlySubdirectoryDoesNotBlockIngest (control — dotfile-only dir is inert, 24INGEST-P4)
--- SKIP: TestGINCe_RefusalLeavesNoStoreFile        (vacuous at HEAD — nothing raises yet to check)
```

- **G-INC-a** — the finding itself. RED at HEAD.
- **G-INC-b** — the refusal must name the offending subdirectory, not a generic message. RED at HEAD
  (nothing raises to check).
- **G-INC-c** (control) — an empty subdirectory must NOT block ingest. GREEN at HEAD and must stay GREEN —
  without this, a mutant that refuses on *any* directory entry (not just one with content) would satisfy
  (a) while being theatre, exactly the "rejects everything" half `docs/03` requires a control against.
- **G-INC-d** (control) — a subdirectory holding only a dotfile must NOT block ingest, consistent with
  24INGEST-P4's own ruling one level down. GREEN at HEAD and must stay GREEN.
- **G-INC-e** — a refused run must leave no store file behind (the refusal happens before `corpus.write`,
  not after). SKIP at HEAD by construction (nothing refuses yet); becomes a real assertion once the fix
  exists, so a mutant that refuses correctly but writes first is still caught.

Integrity checks run after adding the files, all clean:

```
CGO_ENABLED=1 go build ./...                                       # clean
CGO_ENABLED=1 go vet -tags gate ./...                               # clean
sh scripts/citations.sh --check                                    # violations=0
sh scripts/lineage.sh --check                                      # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  # ok
gofmt -l gates/ingest-nested-corpus/*.go                            # clean
```

## 2. Why the embedder is stubbed, not livegate — recorded as a deliberate departure from `gates/L2.4`'s shape

`ingest_dir` mandatorily embeds every admitted chunk (`docs/02` L2.4 (d)), which is why `gates/L2.4`'s
end-to-end arms are `//go:build gate && livegate`. This unit's property lives entirely in the initial
directory-enumeration loop (`ingest.py:590-597`), which runs *before* any chunk is read or embedded.
Requiring a live resident model to certify a directory-walk refusal would gate an irrelevant dependency and
make the unit flake on a box with no model pulled. `gates/L2.4/g24i` already draws exactly this line (its
own comment: "four of the five invariants are properties of the ingestion STAGES, observable WITHOUT the
embedder") by calling pure stage functions directly with no filesystem component. This unit goes one level
higher — it calls the real orchestrating function (`ingest_dir`, unmocked, over a real on-disk fixture tree
the test builds) and monkeypatches only `ingestion.embed.embed`, the one producer this property does not
exercise. This is not mocking the SUT (docs/04 #2's concern is synthetic *input* standing in for a
producer the gate is supposed to be certifying) — the subdirectory-detection control flow is the SUT and it
runs for real. `embed.pack` (pure, no network) is left real. Embedding-correctness stays exactly where
`gates/L2.4`'s livegate suite already certifies it; this unit asserts nothing about it either way.

## 3. Not gated here (recorded, not buried)

- **Walking the tree** as an alternative fix — not this unit's mechanism; a future unit choosing that
  direction needs its own `doc_id`/locator scheme and does not relax this CONTRACT (if the operator later
  prefers it, the CONTRACT is amended with a recorded reason, not silently reinterpreted).
- **The shell-side confirmation dialog** — already shipped 2026-10-11 (`9c327a974`/`ebc00de3b`), Track B,
  not re-gated.
- **Whole-store REPLACE destroying the superseded corpus** — unaffected either way once ingest refuses
  before `provision_ingest.go`'s swap step is ever reached; falls out of G-INC-e, not separately asserted.

## 4. Builder HOLES from the prior round

None owed to this round — `REPORT-H-L57-1-posture.md` (the most recent builder report) is `/v1/posture`,
already accepted (`e060582f7`). No open builder HOLES reference `24INGEST-P7` or this gate.

## 5. Errors, named

None caught this round after the measured-first discipline (§1) — the first draft of G-INC-a's fixture
briefly used only a subdirectory with no top-level document, which turned out to already raise today (for
the wrong reason — "corpus dir is empty," not naming the subdirectory) rather than demonstrating the
"silent success" half of the finding; caught before writing the gate by running the probe, not after, and
the fixture was corrected to match the actually-reproducing shape (top-level doc + nested doc) before
anything was frozen.
