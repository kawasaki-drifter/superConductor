# TODO — builder round after `REVIEW-24SEAL-P5-24PROV-P4-accept.md` (HEAD `124b12c`)

Gated and ready per that review §4/§5/§8:

- **24ZERO-P2 (HIGH)** — `gates/zeroize-shred/` (`CONTRACT.md` + `G-SHRED-a…g`, RED: the package does not
  exist). Plus `G-OP-e` in `gates/operator`, already green.
- **24PROV-P5 (LOW)** — `G-DEK-g` in `gates/provision-dek/`, RED.
- The builder's own carried items: the `obs` line for `declaredIndex` #21, `-p 1` on `gates:`, `F-vc-1`.

Nothing here is a NOT-QUEUED unit: both are OPEN-FINDINGS remediations on built units, not new
`docs/02` units.

---

## Order, and what blocks what

| # | item | blocks | state |
|---|---|---|---|
| 1 | `core/cryptoshred` — `Half`, `Shred`, `Survived` (`gates/zeroize-shred/CONTRACT.md` §3) | 3 | |
| 2 | `seal.PersistentKeyPresent(tag, accessGroup) (bool, error)` — frozen by the same contract §3 | 3 | |
| 3 | `cmd/scd` caller obligations: `provision.go` (`shred` → `func() error`, `keyShred` → `cryptoshred.Shred`), `main.go` (`shredEffect` surfaces it), `operator_zeroize.go` (401 vs **500**) | — | needs 1 + 2 |
| 4 | `dekblob.Inspect` — absence decided by `os.Lstat`, an unresolvable entry refuses (24PROV-P5, row 6) | — | independent |
| 5 | justfile `tripwire`: the `obs` line for `declaredIndex` #21 (`zeroize-reports-only-what-it-observed`) | — | needs 3 to be honest, but the line observes `gates/operator` which is green today |
| 6 | justfile `gates:` — add `-p 1` (H-4, reviewer seconds it) | — | independent |
| 7 | `scripts/mutants.sh` — `F-vc-1`: the id-collapse that reports an owed mutant as covered | — | independent |

**Gate commands** (scoped — `just gates` is RED tree-wide by construction):

```sh
go test -tags gate -count=1 ./gates/zeroize-shred/
go test -tags gate -count=1 ./gates/provision-dek/
go test -tags gate -count=1 ./gates/operator/
go test -tags gate -count=1 -p 1 ./gates/D0/          # G0.10 for item 5
just tripwire
sh scripts/mutants.sh --verify-coverage gates/provision-dek   # item 7
```

---

## Design notes taken from the frozen contracts, so a later round does not re-derive them

**`Shred` must run EVERY half** (`G-SHRED-f`) and return nil **iff** every `Destroy` returned nil **and**
every `Gone` reported `(true, nil)`. `Survived(err)` returns the survivors **in the order given**, nil for
a nil error and for any error not from `Shred` — so the error carries the list as a typed value, not as a
string a caller re-parses.

**A nil `Destroy` or `Gone` is an error, not a skip** (`G-SHRED-g`), as is zero halves.

**`PersistentKeyPresent` needs a new C helper.** `l23_persist_find` returns `NULL` for both "absent" and
"the query failed", so it cannot answer "I cannot tell" — and `Gone` reporting `(false, err)` for
unknowable is the whole point (`G-SHRED-e`). The helper must return the `OSStatus`:
`0` present, `-25300` absent, anything else unknowable.

**`Inspect`'s row 6.** Decide the ENTRY with `os.Lstat` before reading through it; a `ReadFile` failure on
an entry that exists is `errBlobUnreadable`, and it must not satisfy `errors.Is(err, fs.ErrNotExist)`
(wrap the cause with `%v`, never `%w`).

---

## DONE — all seven items, at `ad4bd4e`

1–3 (`core/cryptoshred`, `seal.PersistentKeyPresent`, the three caller obligations), 4 (`Inspect`'s
`Lstat`), 5 (the `obs` line), 6 (`-p 1`), 7 (`F-vc-1`). Full state and evidence:
**`REPORT-24ZERO-P2-24PROV-P5-builder.md`**.

## BLOCKED — one, handed back

**`G-L23k` is RED**: `PersistentKeyPresent` links into the shipping binary and no tripwire line names it.
An `obs` line is G0.10 `smuggled-in` without a reviewer declaration; `UNREACHABLE` would be false and I
measured it false. Reviewer work — REPORT §3.

## HOLES

Carried in the report: `H-shred-1` (`G-SHRED-s` named in the contract, does not exist), `H-shred-2`
(gone-but-Destroy-errored), `H-shred-3` (zero-halves has no half to name), `H-shred-4` (no row for `Lstat`
failing on the blob entry), `H-runner-1` (**the runner cannot tell a compile-fail RED from a real one**),
`H-l23e` (still gates/), `H-a03-vars`.

And three reviewer-side defects, REPORT §4: **`g-l23j` is rotted and reports a FALSE PASS**;
**`G-SHRED-e` is satisfied by an implementation that discards `Gone`'s error entirely**; nothing observes
that `Gone` runs after `Destroy`.
