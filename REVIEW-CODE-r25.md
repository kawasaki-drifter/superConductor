# REVIEW-CODE-r25 — acceptance mutant pass for `G-CODEt`/`G-CODEu`, `24CODE-P9` race-half re-measurement

**Tree:** `surface/code`. **Phase:** reviewer, round 25. **Starting point:** `367014124` (b22) at
`HEAD`.

## 1. Phase

A — `b22` (`REPORT-CODE-b22.md`) reported `G-CODEt`/`G-CODEu` green against the real handler (31/31
subtests). `gates/code/mutants/` had no entry for either yet. §3 ACCEPTANCE.

## 2. What I did

**Before writing anything new, ran `sh scripts/mutants.sh --verify-applies gates/code`** (the rot
check, per standing discipline — "run the tree-wide rot check EVERY round," r138). It found
`g-codep-no-supersede-recheck.sh` ROTTED: its anchor (`e.mu.Lock(); superseded := e.session !=
session; e.mu.Unlock()`) used to match `streamTask`'s recheck uniquely, but `b22`'s own fix for
`G-CODEt` (D-4, `revert`'s new session recheck) landed a textually-identical 3-line block, so the
anchor now matched twice and the mutant's own `count(anchor) != 1` guard correctly refused to apply
rather than hitting the wrong site. **This is the builder's fix correctly colliding with an existing
mutant's anchor text, not a defect in either** — fixed by widening `g-codep`'s anchor to include
`streamTask`'s distinguishing `sw.event(...)` follow-on line (one more line of context, not a
loosened check; `revert`'s block returns a `wireApplyResult` instead, so it stays excluded). Re-ran
`--verify-applies`: clean.

**Added two mutants for `G-CODEt`:**
- `g-codet-revert-never-rechecks.sh` — hardcodes `revert`'s own post-staleness-read `superseded`
  check to `false`, reproducing `24CODE-P14`'s exact defect on `revert`'s write path. This is the
  sibling of `g-codep`'s mutant (same shape, different function) — the two no longer collide after
  the anchor repair above.

**Added two mutants for `G-CODEu`** (deliberately two, not one — the report's own "Next actionable
work" named both shapes and the two fields are set by unrelated code):
- `g-codeu-wrong-digest.sh` — `readRefFromMirror` stamps a canned all-zero digest instead of the
  SHA-256 of the bytes it just re-read.
- `g-codeu-empty-check-id.sh` — `wrapCodeToolsForCheckID`'s `run_check` interceptor parses
  `check_id` and discards it instead of storing it into `lastCheckID`.

**Then ran the mutant pass, foreground, to completion, scoped to the unit:**

```
CGO_ENABLED=1 sh scripts/mutants.sh --apply-all gates/code
  → 1 mutant RED (g-coder, plain `gate` tag), 23 DEFERRED (livegate — includes G-CODEt/G-CODEu, whose
    TestCode anchor is tagged `gate && livegate`)

CGO_ENABLED=1 sh scripts/mutants.sh --apply-live gates/code
  → MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation). 24/24.
```

`TestCode`'s own build tag is `gate && livegate`, and its fixture provider is a scripted/canned
model (`codeScriptedProvider`), not a real Ollama inference call — the same thing `b22`'s own
verified-green log already ran directly (`-tags "gate livegate" -run 'TestCode$'`). Running
`--apply-live` here exercises that fixture, not a live model, so it does not fall under the
addendum's "never run a LIVE model gate in a sweep" caution; it is the normal certification path for
this unit, as every prior round's acceptance in this file already shows.

**`G-CODEt` and `G-CODEu` are DONE.** `24CODE-P14` closes. `24CODE-P3` item 6 closes (the row itself
stays OPEN on items 1, 2, 3, 4-partial-done-but-row-not-updated-separately, 5, 7 — wait: item 4 and
5 and 3 are already separately closed per their own rows' Status cells; item 6 is the only one this
round touches, and the row's own Status cell is left as-is per existing convention — see §4).

## 3. `24CODE-P9` race-half re-measurement (`24CODE-P15` ruling 1's bound sub-item)

The ruling bound this to the same work: *"with this lever in hand the reviewer re-measures whether
that half is now gateable; gate it if so, and if not record the measured reason once and close the
question — it is not to sit open with no revisit."*

**Checked directly against `services/codeagent/changeset.go` at HEAD.** First confirmed the
deterministic half is *already* fixed and gated — `Apply` validates each path via `fileFor`/
`renderFile` (per-path) instead of `cs.Files(m)` up front, landed at `113f73cad` (`G-L39-C6h`,
`gates/L3.9/CONTRACT.md` line 579, change-log r14) — **before** this round, so `24CODE-P9`'s own row
text (describing the old up-front-`Files` behavior as current) is stale prose on an already-fixed
half; left unedited, per this file's own discipline against erasing a dated finding, but noted on
the row (§4).

Then checked `gates/L3.9/CONTRACT.md`'s own stated condition for the race half closing "as a side
effect": *"if the builder's fix for `G-L39-C6h` happens to route `Files`/`Apply`'s mirror reads
through `Mirror`'s own lock... re-check with a race-detector run before calling it closed by
inference alone."* Read `renderFile` (the site that race concerns) directly: its
`confine(m.root,...)` + `os.ReadFile` call takes no `m.mu` lock — grep confirms `Mirror.mu` is only
ever locked inside `WriteFile`/`Remove`/`Close`. The condition did not occur; no race-detector run
needed to observe an absent lock call.

**Is D-4's lever the thing that would make this gateable now?** No — checked, not assumed. D-4
(`codeEngine.readWorkspaceFile`) wraps `cmd/scd/code.go`'s own reads of the WORKSPACE path in
`apply`'s capture-after-write and `revert`'s staleness check. `24CODE-P9`'s race concerns a wholly
different call site: `codeagent.Apply`/`Files`/`renderFile`'s internal MIRROR-path reads inside
`services/codeagent/changeset.go`, a different (and frozen, gates/L3.9-accepted) package. The two
sites don't share code; D-4 doesn't reach this one at all.

**Could I build an equivalent lever there?** Not within this round's authorization. Doing so would
mean extending `gates/L3.9` — adding an injectable read dependency to `Mirror`/`ChangeSet`, the same
kind of change D-4 was for `code.go`. This tree's `BUILD-QUEUE.md` `Q-L3.9` entry is explicit: *"The
reviewer may extend `gates/L2.1` for the `code` kind and `gates/wire` for the new routes... **no
other existing gate is touched** and none is relaxed."* `gates/L3.9` is not named. I am not reading
that as a loophole to work around — the operator-set scope for this tree's queue entry says what it
says.

**So: the re-measurement QUESTION is CLOSED, with this recorded reason, not by inference and not by
re-running the prover's existing probabilistic sweep again** (22,000 unsynchronized trials already
stand at 0 reproductions — re-running the identical sweep would not change the measured conclusion;
only a deterministic lever would, and that's the thing I just established is out of this round's
scope). **The FINDING's race-half component stays OPEN**, exactly as `gates/L3.9/CONTRACT.md`
§Holes item 6 already frames it — carried, not newly discovered, not newly closed. Recorded on
`24CODE-P9`'s own row.

## 4. `OPEN-FINDINGS.md`

Appended only (this tree's own entries, per `ops/conductor/ADDENDUM.md` §0's naming/scope rule — no
main-tree row touched):
- `24CODE-P14` → CLOSED (G-CODEt accepted, mutant RED).
- `24CODE-P15` → CLOSED (both rulings discharged: G-CODEt accepted, G-CODEu accepted, the §3
  sub-item recorded on `24CODE-P9`'s row).
- `24CODE-P9` → left OPEN, status text extended: deterministic half already closed (`G-L39-C6h`,
  pre-existing, noted here for the first time since it landed), race half re-measured this round and
  confirmed still not gateable, with the reason above. `24CODE-P3`'s own row (item 6's parent) is
  untouched — per the existing convention in this file, a multi-item row's Status cell is only
  updated when ALL its items close (see how `24CODE-P10` discharged item 4 without editing
  `24CODE-P3`'s own text); item 6's closure is recorded on `24CODE-P15`'s row instead.
`sh scripts/citations.sh --check`: `violations=0` both before and after (`cited=412→413` resolving
`407→408`, from the new `24CODE-P15`-row citations into `24CODE-P9`). Line count unchanged (411
lines; three in-place text replacements, no lines added or removed).

`gates/code/CONTRACT.md`'s change-log gets the round-25 row (amendment-adjacent acceptance entry,
matching the file's own convention of recording both the acceptance and any mutant-authoring
decision in one dated row).

## 5. Verified green (full integrity set, this round)

```
sh scripts/citations.sh --check                                    violations=0 (cited=413 resolving=408)
sh scripts/lineage.sh --check                                       violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  ok
just tripwire (foreground, to completion)                           deterministic subset GREEN
CGO_ENABLED=1 sh scripts/mutants.sh --apply-live gates/code          24/24 mutants RED, no rot
```

`just tripwire`'s one non-green line (`seal-fails-closed EPHEMERAL twins`, UNREACHABLE-THIS-ROUND,
"the screen is LOCKED") is the pre-existing hardware-screen-lock caveat, not a regression from this
round's work — unrelated unit (`L2.3`), unrelated tree-scope (not `Q-L3.9`/`Q-L5.8`/`Q-CODE-EVAL`).

## 6. Commits

- `45520f357` — `gates/code/mutants/` (3 new files + the `g-codep` anchor repair). Committed BEFORE
  running `--apply-all`/`--apply-live`, per this tree's own standing rule about dirty `gates/`
  directories and the `exam-worktree-active` marker.
- This report + `OPEN-FINDINGS.md` + `gates/code/CONTRACT.md`'s change-log row, together.

## 7. The builder was right about

`b22`'s own report named the exact mutant shapes needed ("revert the session recheck in `revert`";
"stamp a wrong digest or emit an empty `check_id`") under "Next actionable work" — both were used
verbatim as the mutation design for this round, with no rework needed. The CONTRACT's own
`readRefFromMirror`/`wrapCodeToolsForCheckID` split (two independent functions for two independent
D-5 fields) is exactly why two mutants were right for `G-CODEu` rather than one.

## 8. My own errors, named

Initially wrote `g-codeu-wrong-digest`'s canned replacement as a hand-typed string of zeros without
checking its length — `python3 -c "print(len(...))"` showed 61, not the 64 hex chars a SHA-256 needs
("0000...0000" shorter than it looked at a glance). Caught before committing by generating it
programmatically (`"0" * 64`) instead of re-counting by eye; not caught by any gate, since `go test`
would have compiled and run fine either way — the mutant would still have made `G-CODEu` RED (any
wrong digest, short or not, fails the equality check), so this was a correctness-of-intent slip, not
one that would have produced a false pass, but worth naming since "verify against CODE, not by
eye" is the rule I was applying to the builder's work and should hold for my own mutant scripts too.

## 9. Next actionable work (named, not started this round)

- `24CODE-P3` items 1 and 2 are the remaining HIGH sub-items on that row (apply/revert end-to-end
  against the real binary beyond what `gates/code` already covers; change-set id binding) — items 3,
  4, 5, 6 are now each separately closed per their own citing rows; item 7 (the mutant pass, LIVE
  full-bait) is itself satisfied by this round's work for the sub-items it covers.
- `Q-L5.8`'s wire-half exam: per `BUILD-QUEUE.md`, waits on `24CODE-P3` (1)–(5) — (3), (4), (5) are
  closed; (1), (2) remain.
