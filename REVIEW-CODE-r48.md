# REVIEW-CODE-r48 — gated `G-CODEai` (D-3 extended) RED, per `24CODE-P35`'s ruling on `24CODE-P34`

**Tree:** `surface/code`. **Phase:** reviewer, round 48. **Starting point:** `7b365203f` (OPERATOR HAND,
filed `24CODE-P35` / ruled `24CODE-P34`, "close and workspace join D-3 ... gated as G-CODEai") at `HEAD`.

## 1. Which work this is

`r47` (the round immediately before this one) correctly found nothing actionable — at that point
`24CODE-P33` was the only OPEN row and it was already gated/mutant-verified, waiting on the operator's
hand's sweep. Between `r47` and this round, the prover (pass twelve, `5bb5769be`) filed `24CODE-P34`
(closer-vs-closer: `closeSession`/`openWorkspace` carry no identity check against EACH OTHER —
`handleCodeClose` decodes no body at all, and a close landing after a workspace switch silently tears
down the NEW session), and the operator's hand ruled it (`7b365203f`, filed `24CODE-P35`), naming the
fix shape, the wire amendment (already landed in that same commit — `docs/07-APP-API.md`'s close/
workspace rows, `TODO-L5.8.md` Round 4), and the standing order: **"reviewer gates `G-CODEai` RED and
amends CONTRACT D-3; builder; ..."** Checked that commit's diff directly (`git show --stat`) rather than
trusting the message alone: it touched only `OPEN-FINDINGS.md`, `TODO-L5.8.md`, `docs/07-APP-API.md` —
no gate work had actually been done yet. That is this round's work.

## 2. What I did

- **`gates/code/CONTRACT.md`**: added "D-3 (extended) — G-CODEai" naming the fix (close requires
  `{session}`, refused `422` on mismatch, nothing torn down; workspace gains `supersedes`, required
  while a session is open and must match, refused `422` otherwise; absent/empty required when none is
  open; both comparisons made INSIDE the `actMu` span, after the lock is granted) and a gate table with
  six rows (the five scenarios `24CODE-P35`'s own ruling names, plus one I added — missing-`supersedes`-
  while-open — see "where I went beyond the ruling's own text," below). Appended the round-19 Change log
  row.
- **`gates/code/g_code_test.go`**: six new `TestCode` subtests, `GCODEai_a` through `GCODEai_e` plus the
  extra one, inserted after the existing `GCODEah_workspace_switch_*` subtest. (e) reuses `G-CODEag`'s
  own real jailed `run_check` pause lever (heartbeat-proven-alive subprocess, not D-12's narrower
  announce-gap lever) to fire `close` and a superseding `workspace` concurrently while a task's own
  check is in flight, matching `24CODE-P34`'s own probe (2) exactly.
- **Verified RED against the real, unfixed handler** (not assumed): `CGO_ENABLED=1 go test -tags
  "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...` (66.41s) —
  `GCODEai_a_close_by_identity_succeeds` PASSES (named as the control: today's handler happens to tear
  down whatever is open regardless of what name it's given, so naming the right one is indistinguishable
  from naming nothing — this is expected, not a gap). The other five FAIL exactly as the ruling predicts:
  `GCODEai_b` — close answers `204` not `422` for a stale name; the missing-`supersedes` subtest —
  switch answers `200` not `422`; `GCODEai_c` — the stale close after a correct switch answers `204` not
  `422`, silently tearing down the new session (`24CODE-P34` probe 1, reproduced live); `GCODEai_d` —
  switch with `supersedes` and no session open answers `200` not `422`; `GCODEai_e` — BOTH the stale
  close (`204`) and the switch (`200`) answer success concurrently (`24CODE-P34` probe 2, reproduced
  live). All 46 pre-existing `TestCode` subtests PASS, no rot. Re-ran
  `-run 'TestCodeZeroize$|TestGCodeagZeroize$'` separately (25.52s) — unaffected, no rot (my change
  touches neither file). `gofmt -l gates/code/g_code_test.go` clean, `go vet -tags "gate livegate"
  ./gates/code/...` clean.
- Committed (`88759a6bc`) — `gates/code/CONTRACT.md` and `gates/code/g_code_test.go` only, staged by
  name, per the ADDENDUM's pre-flight ("commit your own `gates/` edits BEFORE running any `mutants.sh
  --apply*`" — moot this round since no mutant was run, nothing built yet to mutate, but committing
  before any such run is still the standing discipline).

## 3. Where I went beyond the ruling's own named scenarios, and why

`24CODE-P35`'s five named scenarios (a)–(e) do not include "a workspace switch sent while a session is
open but WITHOUT naming it in `supersedes` at all." Scenario (c) only exercises the case where
`supersedes` correctly names the open session — if a mutant made the handler ignore `supersedes`
entirely (one of the three mutant shapes the ruling itself names: "workspace ignores `supersedes`"),
(c)'s own workspace-switch call would still succeed identically, since the path given is unconditionally
honoured either way. I added the missing-`supersedes` subtest so that mutant actually has something to
defeat. Recorded here per this role's own rule ("adding a gate... is legitimate only when the acceptance
itself exposed a hole in the protocol") — this is authoring-time, not acceptance-time, so the bar is
lower (`gates/README.md`'s "ask of every gate: what would a defect look like that this cannot see?"), but
naming the addition explicitly rather than folding it silently into (c).

## 4. Confirmed green rather than assumed

```
gofmt -l gates/code/g_code_test.go                                              clean
go vet -tags "gate livegate" ./gates/code/...                                   clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...        1 FAIL (TestCode, by design — 5/6 new subtests RED), 46/46 pre-existing PASS, 66.41s
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCodeZeroize$|TestGCodeagZeroize$' -v ./gates/code/...   PASS, 25.52s, no rot
CGO_ENABLED=1 go build ./...                                                     clean
sh scripts/citations.sh --check                                                 violations=0 (cited=432, resolving=427)
sh scripts/lineage.sh --check                                                   violations=0 (files=452, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/               ok (5.72s)
just tripwire (foreground, to completion)                                       deterministic subset GREEN
git status --porcelain -- gates cmd services api core scripts superConductor    clean after commit
```

## 5. What I did NOT do

- Did not run `mutants.sh` in any form — nothing is built yet to mutate against (same reasoning every
  first-round amendment in `gates/code/CONTRACT.md` uses); that is explicitly acceptance-round work, per
  the ruling's own order, once the builder's fix lands.
- Did not touch `cmd/scd/code.go` or any other product file — this role never writes product code.
- Did not re-litigate `24CODE-P32`/`P33`/`G-CODEah` — independently re-checked (reading the CONTRACT's
  own round-18 text and `OPEN-FINDINGS.md`'s row) that it is unaffected by this amendment; `G-CODEah`'s
  own three mutants still have no committed full-sweep citation, which stays the operator's hand's per
  the ADDENDUM §0, unchanged by this round.
- Did not touch `docs/07-APP-API.md` — the operator's own ruling commit (`7b365203f`) already landed
  that amendment; nothing left to do there.
- Did not touch `TODO-L5.8.md` Round 4 (the client's `session`/`supersedes` wiring) — builder's file,
  builder's work, and it is sequenced to follow in "its next round with no gated L3.9 work" per the
  ruling's own order, not before.
- Left the untracked `tmp-*.log` files and `ops/conductor/DIGEST-20261013.md` / the modified
  `ops/conductor/DIGEST-20261012.md` / `TODO-L3.9.md` alone — not mine to stage or edit.

## 6. Next actionable work

- **Builder, next round:** make `handleCodeClose` decode `{session}` and refuse (`422`, nothing torn
  down) a name that is not the currently open one; make `openWorkspace` read `supersedes` and apply the
  same discipline (required+matching while a session is open; refused if present with none open). Both
  identity comparisons go INSIDE the `actMu` span, after the lock is granted — the CONTRACT amendment
  spells out why (a check made before waiting measures nothing once another closer runs first).
- **Reviewer, once the builder's fix lands:** verify the three mutants the ruling already names (close
  ignores its body; workspace ignores `supersedes`; identity compared before `actMu` is taken) one by
  one in the foreground, then `--verify-applies gates/code`, per the ADDENDUM §0.
- **The operator's hand, unchanged from `r47`:** the full `gates/code` sweep over a commit containing
  `75d53b713` (`24CODE-P32`/`P33`); the `gates/code-eval` sweep and the first real bake-off run
  (`Q-CODE-EVAL`).
