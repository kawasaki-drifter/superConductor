# REVIEW-CODE-r19 — accept `G-CODEp` (mutant pass); discharge `H-code-f`/close `24CODE-P4`; gate `24CODE-P12` next

**Tree:** `surface/code`. **Phase:** reviewer, round 19. **Starting point:** `3bb472833` (PROVER PASS 4)
at `HEAD`, clean working tree save for the auto-accreted `ops/conductor/DIGEST-20261012.md`.

## 1. Phase determination

`G-CODEp` (`24CODE-P11`) was gated RED at r18 and greened by the builder (`REPORT-CODE-b17.md`,
`f9176828b`) — Phase A, acceptance. The builder's own report named a bug in my r18 gate authoring
(`GCODEp_close_while_paused_discards_the_result` asserted `/v1/code/close` returns `200`; the frozen
wire contract, `docs/07-APP-API.md:164`, and every other close call in the same test file already use
`204`) and correctly declined to fix it itself (`gates/**` is reviewer territory). Fixing a reviewer's
own gate-authoring mistake is this role's work, not a weakening of the gate — the assertion becomes
*more* correct, not less.

## 2. Gate correction

`gates/code/g_code_test.go:601-602`: `200` → `204`, message string to match. Re-ran the real-binary
harness against `b17`'s fixture (unchanged):

```
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 ./gates/code/... -run 'TestCode$' -v
  -> 23 pre-existing subtests PASS, no rot
  -> all 4 GCODEp_* subtests PASS
```

Committed (`2558393c1`) before touching anything else — per this tree's dirty-`gates/`-directory rule.

## 3. Mutant pass

One mutant, `gates/code/mutants/g-codep-no-supersede-recheck.sh`, against `cmd/scd/code.go`'s
`streamTask`: hardcodes `superseded := false` in place of the comparison `e.session != session`,
reproducing `H-code-f`'s own named defect — the post-run re-check existing only as a claim nothing had
observed fire. Broad `TestCode$` anchor (not a narrower alternation over the two affected subtest
names): `go test -run`'s pattern splits on `/` across subtests, and an alternation inside one `-run`
argument risks mis-splitting; the full sequential run still observes both `GCODEp_close_*` and
`GCODEp_new_workspace_*` go PASS→FAIL, matching `g-codeo`/`g-codej`/`g-coden`'s own recorded reasoning
for the same anchor choice.

Committed (`9060b1c71`) before running `--apply-live`, same rule.

```
sh scripts/mutants.sh --apply-live gates/code   (foreground, to completion)
  [17 pre-existing mutants, all RED, GREEN before — no rot]
  g-codep-no-supersede-recheck.sh: RED (GREEN before)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`G-CODEp` is DONE. `gates/code/CONTRACT.md`'s Change log records the gate fix and the acceptance pass
as two separate rows (the fix is not part of the acceptance measurement — it corrected what the
acceptance measures).

## 4. `H-code-f` / `24CODE-P4` — discharged and closed

`24CODE-P11`'s own ruling text set the exact bar: *"a check on the record that nothing has seen run is
a claim, not a property"* — `24CODE-P4` stays OPEN until a gate OBSERVES the re-check fire. It now has:
`GCODEp_close_while_paused_discards_the_result` and `GCODEp_new_workspace_while_paused_discards_the_result`
both drive a real paused task over HTTP, supersede it mid-flight, and assert the stream ends in exactly
one `error`, never a `result`, with the record's row count unchanged — and the accepted mutant
confirms that assertion is sound (deleting the mechanism it depends on makes it RED). `H-code-f`
discharges; `24CODE-P4` closes with it, same round, per the ruling's own stated terms — no separate
decision needed, since the ruling already specified exactly this condition as sufficient.

Updated `OPEN-FINDINGS.md` (delegated, reviewer-lane `Status` closure — `docs/00` §6 / `D-16`):
`24CODE-P4` → CLOSED, `24CODE-P11` → CLOSED. Both rows note the closure is of the HTTP-wiring
consequence as filed, not a claim that every lower-level interleaving `24CODE-P4`'s own detail file
probed (the 109/2000 in-process `Sessions`/`Mirror` race, no HTTP involved) is newly covered — that
race is `G-L39-C13d`'s territory and was already closed there.

```
cp OPEN-FINDINGS.md /tmp/bak    (before editing)
sh scripts/citations.sh --check                                       violations=0 (cited=408 resolving=403)
```

## 5. Integrity checks (full tree, after every commit)

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=408 resolving=403)
sh scripts/lineage.sh --check                                         violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire (foreground, to completion)                              deterministic subset GREEN
```

## Where the builder was right

`b17` correctly identified and correctly declined to fix its own-round discovery that my r18 gate
asserted the wrong status code — flagged it with the exact doc citation (`docs/07-APP-API.md:164`)
and the exact line number, rather than guessing or silently working around it. That is this channel
working as intended: a builder finding a reviewer's mistake and routing it back instead of papering
over it to get its own round's work to a clean report.

## My own errors, named

- r18's `GCODEp_close_while_paused_discards_the_result` asserted `/v1/code/close` returns `200`. The
  frozen contract says `204`, and I had three other close calls in the same file (none of which check
  the status) that would have shown the right value if I had looked. A one-character copy-paste from
  an unrelated "accept control" pattern (200 is what registration success and resumed-cleanly return),
  not reasoned about for the verb this call actually is.

## Next actionable work (named, not started this round)

Per `ops/conductor/ADDENDUM.md` §4 (HIGH before MED, actionable before blocked), the remaining OPEN
HIGH reviewer-lane findings on this tree's queue (`Q-L3.9`):

- **`24CODE-P12`** (HIGH, filed this cycle by the prover, `3bb472833`) — `codeEngine.apply`'s record
  step does disk work unlocked, then re-locks into `e.applies` with no session-identity recheck;
  `codeApplyRecord` carries no session tag; `handleCodeRevert`'s wire request is `{apply_id}` alone, no
  session field exists to check at all. This is the highest-severity actionable item the instant
  `24CODE-P11` discharges — same shape r17/r18 each named when their own predecessor finding closed.
  Not started this round; next round's work.
- **`24CODE-P3` items (3) and (6)** — the mirror root in the boot sweep/zeroize set (C2), real
  `refs[]`/`check_id` values or their documented absence (C8). Unchanged since r15.
- **`24CODE-P9`** — the unguarded-mirror-read class one layer over `G-L39-C13d`
  (`ChangeSet.Files`/`Apply` read `m.root` directly, bypassing `Mirror.mu`/`m.closed`). Unchanged since
  r18; a second concurrency-gate harness, independent of `G-CODEp`'s and likely the same lever shape
  `24CODE-P12`'s fix will need (session-tagged records, rechecked under the same lock as the insert).

## Commits

- `2558393c1` — `gates/code/g_code_test.go`: `GCODEp_close_while_paused_discards_the_result`'s status
  assertion, `200` → `204`.
- `9060b1c71` — `gates/code/mutants/g-codep-no-supersede-recheck.{sh,gate}`, committed before
  `--apply-live` per this tree's dirty-`gates/`-directory rule.
- This round's `CONTRACT.md` Change-log amendment (the gate fix + acceptance rows) and
  `OPEN-FINDINGS.md`'s `24CODE-P4`/`24CODE-P11` closures land together with this review document.
