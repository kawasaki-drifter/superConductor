# TODO — `gates/zeroize-staging` (24STAGE-P1 HIGH / 24STAGE-P2 MED)

Unit named by `REVIEW-24SBOX-24SWEEP-24STAGE.md` §9: *"RED on `gates/zeroize-staging` only … it is the
builder's next unit."* Contract: `gates/zeroize-staging/CONTRACT.md`, authored 2026-07-29 before any
implementation. Six gates `G-STG-a…f`, reviewer-measured **6/6 RED** against a stub of HEAD's behaviour.

## Baseline measured at `66741d8` (before I wrote a line)

```
go vet -tags gate ./gates/zeroize-staging/   → undefined: knowledge.ShredStagingDir     (gate-first RED)
go build ./...                               → OK
go test -tags gate ./gates/provision-reopen/ → ok  9.577s     ← the anti-vacuity controls
go test -tags gate ./gates/zeroize-plaintext/→ ok  7.270s     ← the third half, must not regress
go test -tags gate ./gates/zeroize-shred/    → ok  0.360s     ← the composition, must not regress
```

## The work, in dependency order

| # | item | blocks | state |
|---|---|---|---|
| 1 | `services/knowledge/staging_shred.go` — `ShredStagingDir(dir) error` | 2, 3, 4 | DONE |
| 2 | same file — `StagingHalf(dir) cryptoshred.Half`, `Gone` an INDEPENDENT walk | 5 | DONE |
| 3 | `sealed_open.go` — `ReopenCorpus` destroys its input on EVERY exit | — | DONE |
| 4 | `cmd/scd/main.go` — boot sweep of the staging dir, error REPORTED | — | DONE |
| 5 | `cmd/scd/main.go` — `StagingHalf` as `shredEffect`'s fourth half | — | DONE |
| 6 | `cmd/scd/provision_ingest.go` — three `_ = os.Remove(tmpPath)` → `ShredCorpusFile`, error handled | — | DONE |

Gate coverage: 1 → `G-STG-a`/`b`; 2 → `G-STG-c`; 1+2+3 → `G-STG-d`; 3 → `G-STG-f`; 4 → `G-STG-e`
(shipped-binary boot). 5 and 6 are frozen caller obligations (CONTRACT §3) that **no gate can observe** —
`package main` is unimportable and `G-STG-e` observes the boot sweep's EFFECT, not the half's registration.
Built anyway, and named in the report as unobserved rather than left implicit.

## Design decisions I had to make, recorded so the reviewer can contest them

**(D1) `ShredStagingDir` destroys EVERY non-directory entry under `dir`, not a name list.** The contract's
doc comment enumerates (promoted corpus, temp corpus, sidecars of each) but its verdict clause is *"returns
nil IF AND ONLY IF nothing carrying mission content remains anywhere under dir"*, and `G-STG-a`'s oracle is
a WALK, not a stat of six names. A name list cannot satisfy an IFF over the whole directory — it is short by
whatever the next filename is, which is `24STAGE-P1`'s own lesson one layer down. `G-L23e`'s discipline:
don't reason about where plaintext might be, search for it. **Cost, stated:** a staging dir sharing a
directory with operator files loses them. See `## HOLES` H-stg-1.

**(D2) Gather-then-destroy, two passes.** Removing entries during `filepath.Walk` mutates the directory the
walk is reading. Collect first, destroy second.

**(D3) The boot sweep LOGS rather than `log.Fatalf`s.** Contract §3 says "error reported, not `_ = `" and
does not say fail-closed. A refusal to boot does not destroy the survivor either, and it converts a
recoverable state into an appliance that can never come up — the contract's own anti-vacuity warning
(§4: *"an appliance that can never complete a zeroize is the WORSE version"*). See H-stg-2.

**(D4) `main.go`'s existing `ShredCorpusFile(stagingCorpusPath)` call stays** even though `ReopenCorpus`
now does it internally. Removing it would delete a live observer to tidy a redundancy. It is idempotent
(`shredFile` treats absent as nil). **But it makes a reviewer mutant rot — see H-stg-3, which is the
highest-value line in this file.**

## HOLES

- **H-stg-1 — the extension of "mission plaintext" vs the extension of "the staging dir".** D1 destroys
  everything under `dir`. Correct for a dir the product owns; destructive if an operator points
  `--provision-staging-dir` at a shared directory. No doc constrains the flag's target. Fix would be either
  a documented "this directory is exclusively the product's" clause in `docs/07`, or a marker file the
  product writes at first use and refuses to sweep without. Not mine to decide.
- **H-stg-2 — "error reported" has no defined surface at boot.** Every other fail-closed provisioning error
  in `main.go` is `log.Fatalf`. Chose `log.Printf` (D3). If the reviewer wants fail-closed, it is one word.
- **H-stg-3 — `gates/provision-reopen/mutants/g-reopen-d-no-shred-plaintext-staging.sh` ROTS on this
  contract's own instructions.** It deletes `main.go`'s `ShredCorpusFile(stagingCorpusPath)` and expects
  `G-REOPEN-d` to go RED. `ReopenCorpus` now shreds the same path internally — mandated by CONTRACT §3 —
  so the mutated tree still destroys the staging plaintext and `G-REOPEN-d` stays GREEN: **the mutant is
  UNCAUGHT, i.e. rotted, and rotted mutants are silent.** Reviewer artefact; I did not touch it.
- **H-stg-4 — CONTRACT §3 writes `ReopenCorpus` as returning `(*SealedStore, error)` under the comment
  `// signature UNCHANGED`.** The shipped signature is `(*Store, error)` and the gates compile against
  `(*Store, error)`. Prose typo, no build impact; the change log should carry the correction.
- **H-stg-5 — nothing observes obligations 5 and 6.** `shredEffect` gaining the fourth half and
  `provision_ingest.go`'s three call sites are frozen in CONTRACT §3 and unobservable by any gate here.
  §5 admits the first ("a single argument in a slice literal"); it does not name the second, and
  `provision_ingest.go` is `24STAGE-P2`'s own call site — the row's origin has no gate on it.
