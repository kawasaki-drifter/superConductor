# REVIEW-EXP-r2 — `surface/export` tree, round 2: a03-ledger hand-back resolved; `gates/L3.6` E1–E9 authored

*Tree: `surface/export`, branch point `088bd2bcd`. Reads `REVIEW-EXP-r1.md` and `REPORT-EXP-b1.md` first —
this round starts from the builder's hand-back.*

## What this round did

**1. Resolved the builder's a03-ledger hand-back (`REPORT-EXP-b1.md`).** The builder built
`services/classification` to green against `gates/L2.7`'s C1–C4 and could not commit: `NewScheme` and
`UnknownMark`, both CONTRACT-frozen (r1) and both still callerless in production by the CONTRACT's own
design, moved `gates/antipattern`'s a03 ledger — a reviewer-owned file the builder may not write.

Verified independently before acting, not taken on the builder's word:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...
# FAIL — ADDED services/classification/NewScheme, services/classification/UnknownMark; 27 -> 29
grep -rn "NewScheme\|UnknownMark" --include="*.go" . | grep -v "_test.go:"
# only the two definitions in services/classification/classification.go — no production caller anywhere
```

Both are the ledger's own named, permitted shape — "landed ahead of its consumer, on purpose, and says
so" (the `PremisesCertified` row's template) — not a regression: `NewScheme` waits on an undesigned
ingestion/provisioning bridge the CONTRACT explicitly left to the builder (`H-L27-home`), and `UnknownMark`
is `L3.6`'s own export-banner derivation, frozen a round early because `gates/L3.6`'s `E4` needed it
(`REVIEW-EXP-r1.md`). Added both to `a03Ledger` in `gates/antipattern/g_a03_ledger_test.go` with per-symbol
reasons (§ below has the exact text), re-ran, green:

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...
# PASS — "the standing zero-production-caller set is unchanged at 29 entries"
```

The builder is right to have handed this back rather than finding a way around it — committing with the
ledger red, or routing through a subagent to bypass `guard-paths.sh`'s `CONDUCTOR_ROLE` check, would both
have been exactly the one-hand-grades-its-own-exam failure this rail exists to prevent. Recorded here as a
plain confirmation, per this role's own rule that the builder's correct calls are worth saying so, not just
its mistakes.

**2. `gates/L3.6` (export) — E1–E9 authored, CONTRACT-first, no implementation read** (`services/export`
does not exist). Six files, all RED by non-compilation:

| file | covers |
|---|---|
| `g36_fixtures_test.go` | shared keypair/grant/envelope fixtures — one copy, gates/operator's own reasoning for its `keypair()`/`grantSig()` helpers |
| `g36e2_destination_test.go` | E2 — `NewLocalDestination` refuses URL/UNC/relative/NFS-automount-shaped paths, accepts a plain absolute local path, and the refusal is the named `ErrNetworkDestination` sentinel |
| `g36e1e5_confirm_test.go` | E1 (confirm boundary: held + valid + envelope-bound only) and E5 (cross-gate domain separation against `auth.Zeroize`/`auth.OpAccess`, the third gate on this composition) — modelled directly on `gates/operator`'s G-OP-a/b/c |
| `g36e7_record_test.go` | E7 — record runs exactly once with hashes Shell computes from the bytes the renderer actually returned (never trusting a self-reported hash); does not run on refusal; a record failure is not reported as success (G-OP-e's shape, one domain over) |
| `g36e8_no_editable_writer_test.go` | E8 — a tree-wide code census for OOXML/RTF writer vocabulary. **The one gate in this unit that compiles and runs today**, independent of `services/export` existing |
| `g36e3469_renderfunc_contract_test.go` | E3/E4/E6/E9 — CONTRACT.md §4's own framing locates these in "RenderFunc's contract clause," not Shell's sequencing; no concrete renderer exists yet (`H-L36-home`), so this file is a reusable violation-checker exercised against a reference `RenderFunc` it defines, plus the three §5-named mutants as alternate implementations, each required to be CAUGHT |

**Verified against my own fixture, not just read.** Per this role's "Say so when you are [wrong]": I do not
get to trust my own test logic any more than the builder's. I built a THROWAWAY stub `services/export`
package (a software-signer `Shell.Export`, a string-shape `NewLocalDestination`) plus a temporary
`core/auth.Export` constant, ran all 19 new tests against it (19/19 pass), then deliberately broke the
stub's confirm check (dropped the `c.Held` guard) and confirmed `TestG36E1_ExportRefusesWithoutHoldOrGrant`
goes RED for exactly that reason — then deleted the stub package and reverted `core/auth/auth.go` to its
committed state before this round ends (`git diff --stat core/auth/auth.go` empty; `services/export`
absent). This is the same discipline the builder used for its own throwaway `zzz_debug_test.go`
(`REPORT-EXP-b1.md`): written, run, deleted, never committed, never part of a gate.

**Updated `gates/L3.6/CONTRACT.md` §7/§8** — the "owed, not yet authored" framing was stale; replaced with
what each file covers and one new recorded hole, `H-L36-operator-id-derivation` (`RecordFunc`'s
`operatorID` has no frozen derivation from `NewShell`'s raw `operatorPub []byte` — gated only for
non-emptiness and per-shell stability, derivation left to the builder, reported at acceptance).

## Verification run this round

```
CGO_ENABLED=1 go vet -tags gate ./gates/L3.6/...                     # fails: services/export not in std — correct RED
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # CENSUS: cited=420 resolving=415 declared=0 violations=0
sh scripts/lineage.sh --check                                         # files=415 json-bindings=11 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # ok
CGO_ENABLED=1 go test -tags gate -count=1 -run TestA03Ledger_TheStandingSetIsFrozen ./gates/antipattern/...  # PASS, 29 entries, unchanged this run
sh scripts/mutants.sh --exam-residue                                  # clean, no output
```

**`just tripwire`: FAILED again, same pre-existing, out-of-lane cause `REVIEW-EXP-r1.md` already
named.** `seal-persistent-custody-decision` (`gates/L2.3` `TestG_L23j_SECustodyNeverSilentlyDowngrades`, an
accepted main-tree gate) failed its control arm on the identical `/Volumes/sc-*` scratch-contention
signature — "sweep DECLINED to release /Volumes/sc-default-1d7c43a8: something is using it... another
appliance process may be alive and serving off it." Third occurrence of the same shared-machine symptom
(r1's report, `REPORT-EXP-b1.md`'s HOLES, now this round) — not caused by anything in this round
(`gates/L3.6`, `gates/antipattern`) and nowhere near `services/seal`/`hdiutil`. Confirmed the actual
commit-blocking hook does not run `just tripwire` at all (`scripts/git-hooks/pre-commit`, read directly:
it runs `scripts/mutants.sh --exam-residue` only), so this round's commit is not blocked by it — but it is
reported here, by name, a third time, rather than silently assumed harmless.

## Holes

- **`H-L36-operator-id-derivation`** (new, `CONTRACT.md` §7) — recorded above.
- **`H-L36-home`, `H-L36-live-mount`, `H-L36-pdfa-conformance`** (r1, unchanged) — still open, none block
  the builder from starting.
- **The real mutant pass for E1–E9 is NOT this round's.** `sh scripts/mutants.sh --apply-all gates/L3.6`
  was not run — there is nothing in `services/export` to mutate yet. What this round's
  `g36e3469_renderfunc_contract_test.go` demonstrates is that the CHECKER bites on the three §5-named
  mutant shapes, against a reference implementation I wrote for that purpose only — not a substitute for
  running the real mutant pass once the builder's renderer exists, which is still owed at acceptance.
- **`gates/L2.7`'s own acceptance (r1's "what's next" item 2) is still not this round's either.** The
  builder has not yet committed (that required this round's a03 fix first) or re-confirmed
  `G-L27-c1-wire`/`G-L27-c5-mutate` green against a committed HEAD — that is the next builder round's
  opening item, per `REPORT-EXP-b1.md`.

## What's next (not this round)

1. **Builder**: commit `services/classification/`, `cmd/scd/main.go`, `services/knowledge/store.go`,
   `services/knowledge/library_scoped_reads.go` (now unblocked — the a03 ledger carries both symbols).
   Re-run `gates/L2.7` in full to confirm `G-L27-c1-wire`/`G-L27-c5-mutate` green against committed HEAD.
   Then start `services/export` against this round's frozen `gates/L3.6` E1–E9.
2. **Reviewer, once `gates/L2.7` is confirmed fully green**: the mutant pass
   (`sh scripts/mutants.sh --apply-all gates/L2.7`, foreground, to completion) — the three mutants
   `CONTRACT.md` §5 already names, plus anything the acceptance reading surfaces.
3. **Reviewer, once `services/export` greens `gates/L3.6`**: the real mutant pass for E1–E9, including
   re-pointing `g36e3469_renderfunc_contract_test.go`'s checker at the real renderer (an amendment to this
   round's own gate file, recorded then, per this role's "frozen gates" rule).
