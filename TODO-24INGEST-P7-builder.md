# TODO — `24INGEST-P7` / `gates/ingest-nested-corpus` (builder)

Gate authored r297 (`b84138c36`), RED by observation: `G-INC-a`, `G-INC-b`. Controls `G-INC-c`/`G-INC-d`
green at HEAD and must stay green. `G-INC-e` vacuous-SKIP at HEAD until something raises. CONTRACT.md
commits to REFUSE, not WALK — mechanism left to the builder.

## Done

- [x] `ingestion/ingest.py`'s `ingest_dir` enumeration loop (`:590`): added an `os.path.isdir(full)`
      branch before the existing `isfile` check. Lists the subdirectory's own entries, filters dotfiles
      (same noise rule 24INGEST-P4 already applies one level up), and raises `IngestError` naming the
      subdirectory and one example nested entry when anything non-noise remains. An empty or
      dotfile-only subdirectory falls through to `continue` — unchanged, still inert.
- [x] The raise fires inside the enumeration loop, before `ingest_id`/`rows`/`corpus.write` exist —
      refusal-before-write (G-INC-e) falls out of ordering, not a separate check.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/ingest-nested-corpus/...
--- PASS: TestGINCa_NestedDocumentRefusesTheRun
--- PASS: TestGINCb_RefusalNamesTheSubdirectory
--- PASS: TestGINCc_EmptySubdirectoryDoesNotBlockIngest
--- PASS: TestGINCd_DotfileOnlySubdirectoryDoesNotBlockIngest
--- PASS: TestGINCe_RefusalLeavesNoStoreFile
PASS
```

## Regression checked

- `CGO_ENABLED=1 go build ./...` — clean
- `CGO_ENABLED=1 go vet -tags gate ./gates/ingest-nested-corpus/...` — clean
- `python3 -c "import ast; ast.parse(open('ingestion/ingest.py').read())"` — clean
- `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L2.4/...` — still green (flat-corpus invariants
  untouched; the new branch only fires for `os.path.isdir`, which the flat-corpus fixtures never are)
- `sh scripts/citations.sh --check` — violations=0
- `sh scripts/lineage.sh --check` — violations=0
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — ok

## HOLES for the reviewer's mutant pass

- CONTRACT.md's "Owed at acceptance" names the exact mutant: re-introduce the silent `continue` for
  non-file entries with no subdirectory-content check. That reverts my `isdir` branch to the original
  bare `if not os.path.isfile(full): continue` — turns G-INC-a/-b RED, leaves G-INC-c/-d GREEN.
- Not touched: `cmd/scd/provision_ingest.go`'s caller — CONTRACT.md §"Not gated here" already records
  that a refused `ingest_dir` call never reaches the swap step, so the previously-served corpus survives
  untouched; nothing on the Go side needed a change for this unit.
