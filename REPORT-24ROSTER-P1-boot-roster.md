# REPORT `24ROSTER-P1` — the served roster reflects the installed loadout at cold boot

## What I built

`cmd/scd/main.go:845-857`: after the honest-empty `s.loadout.Store(&router.Manifest{})`, if `SC_LOADOUT`
is set, calls the existing `rosterManifestFromLoadout` (`provision_refresh_dark.go:95` — the same
validated-read seam `POST /v1/provision/refresh` already uses) and stores its result over the empty
manifest before `ListenAndServe` starts. A parse failure is logged, not fatal — the CONTRACT's own Hole
says a second independent read failing differently from `wireVerbs`'s `log.Fatalf` would be a new defect,
so this path degrades to the honest-empty state rather than inventing its own failure mode; `wireVerbs`
(unchanged) still owns the fatal path for routing itself.

No other file touched. `rosterManifestFromLoadout` was reused verbatim, not re-derived, per the CONTRACT's
recorded Hole.

## Gates' state

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGROST ./gates/roster/...
  TestGROSTa_ColdBootWithLoadoutServesRoster     PASS
  TestGROSTb_ColdBootWithoutLoadoutServesEmpty   PASS
  TestGROSTc_RefreshAfterLoadoutBootStillSwaps   PASS
```

All three green: `-a` (the defect, fixed), `-b` (control, still honest-empty with no `SC_LOADOUT`), `-c`
(boot-time fix composes with Q2's existing refresh — no shadowing).

## Commands run

```
CGO_ENABLED=1 go build ./...                                        -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGROST ./gates/roster/...  -> all PASS
sh scripts/citations.sh --check                                     -> violations=0
sh scripts/lineage.sh --check                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                                                        -> deterministic subset GREEN
```

Committed at `25f5ea721`.

## HOLES

- No new mutant exists yet for this unit — `gates/roster/mutants/` is the reviewer's to write at
  acceptance, per the standing rule. I did not write one.
- The CONTRACT's own recorded Holes (digest/lineage fields; SC_LOADOUT-fails-validation behaviour) are
  unchanged by this build — I did not touch `rosterRow`'s field set and the malformed-SC_LOADOUT path
  degrades to log-and-stay-empty, deliberately not fatal, as reasoned above. Flagging again in case the
  reviewer's mutant pass wants to probe that specific choice: a malformed `SC_LOADOUT` today produces
  TWO different outcomes depending on which consumer reads it first — `wireVerbs` fatals the whole
  process, this new code merely logs and leaves the roster empty. Both are reachable in the same boot
  (wireVerbs runs later, at line ~1004+14, so in practice the fatal fires first and the roster's log line
  never surfaces) — but if `wireVerbs`'s ordering ever moved, the roster's silent degrade would be the
  only visible signal. Not a new externally observable property per the CONTRACT, but worth a second set
  of eyes.

## Nothing in GATES.md/CONTRACT.md disputed

The CONTRACT's reasoning and field list matched the running code exactly as described; no correction owed.
