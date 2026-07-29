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

## HOLES

*(filled as they are found; the report carries them to the reviewer)*
