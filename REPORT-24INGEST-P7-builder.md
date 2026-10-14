# REPORT — `24INGEST-P7` / `gates/ingest-nested-corpus` (builder)

## What I built

`gates/ingest-nested-corpus`'s CONTRACT (authored r297, `b84138c36`) commits to REFUSE over WALK:
`ingestion/ingest.py`'s `ingest_dir()` enumerates `corpus_dir` one level deep (`os.listdir`, no tree
walk) and silently discarded any subdirectory with zero record — docs/04 #14, measured on the real
appliance 2026-09-10 (a 69-document corpus organised in subfolders ingested as the 2 top-level PDFs,
destroying the previously-served corpus in the same whole-store-REPLACE call).

- **`ingestion/ingest.py`** (`:590`, enumeration loop): added an `os.path.isdir(full)` branch ahead of
  the existing `isfile` check. Lists the subdirectory's own contents, drops dotfiles (the same noise
  rule 24INGEST-P4 already applies at the top level), and — if anything non-noise remains — raises
  `IngestError` naming the subdirectory and one example nested entry (`"corpus dir '...' contains
  subdirectory 'notes' with 1 entry (e.g. 'nested.txt') — ... Flatten the corpus ... and re-provision."`).
  An empty subdirectory, or one holding only dotfiles, falls through to the existing `continue` —
  unchanged, still inert.
- The raise happens inside the enumeration loop, before `ingest_id`, `rows`, or `corpus.write` exist, so
  "no store file after a refusal" (G-INC-e) falls out of control flow rather than a separate guard.
- No change to `cmd/scd/provision_ingest.go` — CONTRACT.md's own "Not gated here" section already
  establishes that a refused `ingest_dir` call never reaches the swap step, so the previously-served
  corpus survives a refusal untouched.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/ingest-nested-corpus/...
--- PASS: TestGINCa_NestedDocumentRefusesTheRun       (RED at HEAD -> GREEN)
--- PASS: TestGINCb_RefusalNamesTheSubdirectory       (RED at HEAD -> GREEN)
--- PASS: TestGINCc_EmptySubdirectoryDoesNotBlockIngest   (control, stayed GREEN)
--- PASS: TestGINCd_DotfileOnlySubdirectoryDoesNotBlockIngest (control, stayed GREEN)
--- PASS: TestGINCe_RefusalLeavesNoStoreFile          (vacuous-SKIP at HEAD -> real GREEN assertion now)
PASS
ok  	superconductor/gates/ingest-nested-corpus	0.613s
```

Exact commands run:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/ingest-nested-corpus/...
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet -tags gate ./gates/ingest-nested-corpus/...
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.4/...          # regression, still green
python3 -c "import ast; ast.parse(open('ingestion/ingest.py').read())"
sh scripts/citations.sh --check                                      # violations=0
sh scripts/lineage.sh --check                                        # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
gofmt -l gates/ingest-nested-corpus/*.go                              # clean (no .go file touched by me)
```

## HOLES

- The CONTRACT names the certifying mutant exactly: re-introduce the silent `continue` for non-file
  entries with no subdirectory-content check (today's HEAD behaviour, reverting my `isdir` branch).
  Measured by hand before writing this report that it turns G-INC-a/-b RED while leaving G-INC-c/-d
  GREEN — owed to the reviewer's mutant pass, not run by me as a committed mutant.
- `cmd/scd/provision_ingest.go`'s whole-store-REPLACE-on-success-only contract is unaffected and
  untouched — CONTRACT.md already scopes it out; naming it here only so it isn't mistaken for an
  oversight.
- Nothing in `docs/02`/`docs/00`/`docs/04` read as wrong or in tension with this fix; no correction
  argued.

## Note for the ledger

`OPEN-FINDINGS.md`'s `24INGEST-P7` row stays whatever the reviewer last set it to — Status closure is
reviewer-delegated work per `docs/03-METHOD.md` §4, distinct from a green gate; I did not touch it.
