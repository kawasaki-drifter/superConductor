# REVIEW — 24L24-F1 g24f live-verified RED-at-HEAD; builder is up

HEAD `b197135` (my own prior commit authoring `gates/L2.4/g24f`, RED at HEAD, discharging 24L24-F1's REVIEWER lane).

## Phase

Not acceptance, not gate-next. HEAD is a reviewer commit; the builder has not acted since. This pass's real
work was to **verify my own frozen gate by execution** — the reviewer's standing failure mode is shipping a
broken or vacuous gate and "verifying" it by reading. The embedder was up (`nomic-embed-text` resident), so
I ran the LIVE gate instead of asserting it.

## What I executed (verbatim)

**g24f RED-at-HEAD, for the right reason** — `go test -tags 'gate livegate' -run TestG24f -count=1 -v ./gates/L2.4/`:

```
--- FAIL: TestG24f_EveryContributingSourceRecoverable (0.17s)
    g24f_provenance_survives_dedup_test.go:134: G24f FAILED: source document "twin-b.txt" contributed the
    deduped chunk but is NOT recoverable from the store — provenance across the surviving chunk was: [twin-a.txt]
--- PASS: TestG24f_ProvenanceStaysAccurate (0.14s)
```

- Recovery half (load-bearing) **RED** — reproduces the audit's measured `provenance LIKE '%name%' → 0` defect
  on the real store via the real `scripts/ingest.sh` seam. A gate that fails the current implementation cannot
  have been shaped to it (docs/03 §4) — the shaped-to-code objection is answered mechanically.
- Accuracy half (anti-vacuous) **PASS** — so a cheap "smear every filename onto every chunk" fix reds it.
- Dedup-preserved precondition holds (the failure message shows the twins collapsed to ONE surviving chunk
  before the recovery assertion) — so buying recovery by disabling dedup would also red.

Not vacuous, not broken. `go vet -tags 'gate livegate' ./gates/L2.4/` clean.

**g24b still GREEN live, no regression** — `go test -tags 'gate livegate' -run TestG24b -count=1 -v`:

```
--- PASS: TestG24b_InjectionTagTravels (0.22s)
--- PASS: TestG24b_CleanTextNotFlagged (0.19s)
```

g24b was mutant-certified 3/3 RED at `4490e0a`; `git diff 4490e0a HEAD -- ingestion/ scripts/ingest.sh` is
empty, so the certification stands unchanged.

## Frontier — builder is up, no reviewer work

- `git diff e71ad93 HEAD -- '*.go' ':(exclude)gates/**'` empty (0 product .go drift since cert).
- `git diff eb8c000 HEAD -- ingestion/` empty (24L24-F1 fix not started).
- 38/38 gate dirs; g24f compiles under both tags.

| Row | Lane | This pass |
|---|---|---|
| 24L24-F1 | REVIEWER (author) + BUILDER (fix) | REVIEWER portion **discharged & live-verified** (above). BUILDER portion — make chunk↔provenance many-to-many, dedup accumulates provenance — is builder work; not started. |
| 23STORE-F3 | BUILDER | builder work (two-tier blob verify, cached per `(tag,manifest-digest)`). |
| 23STORE-F5 | BUILDER | builder work (resolve the Resolve/VerifyArtefact digest-format mismatch while wiring F3). |
| 24L24-F2 | HELD · OPERATOR | context, not work. |
| 23META-M1 | OPERATOR | not reviewer work. |

No OPEN·REVIEWER row remains. No unit is in acceptance state: g24f is RED-at-HEAD awaiting builder-green; its
`g24f-*` mutant is **owed at acceptance**, correctly not authored now — the fix does not exist, so there is
nothing yet to mutate away (the same lifecycle g24b had: gate-first RED, mutant once the code greens it).

## Declined (recorded)

Late-authoring L2.4's forgone invariants (dedup as an independent gate, embeddings-present, fail-closed-on-
partial) is the shaped-to-code disease the last five passes declined and the memory repeatedly flags. Not
authored. A live OPEN·REVIEWER row (like 24L24-F1 was) is the legitimate exception — RED-at-HEAD, tracked —
and it is now discharged.

## Builder was right about

The whole L2.4 gate-first RED lifecycle: g24f, like g24b before it, is authored RED before the fix and greened
by the builder, with the mutant owed only at acceptance. Nothing to correct this pass.

## My own errors

None found this pass. The one guard I exercised — running g24f live rather than trusting my prior commit's
"RED at HEAD" claim — confirmed the claim holds and the anti-vacuous half is genuinely green.
