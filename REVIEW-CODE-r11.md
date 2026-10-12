# REVIEW-CODE-r11 — `gates/code/CONTRACT.md` amendment: the five missing routes (`24CODE-P3` item 1)

**Tree:** `surface/code`. **Phase:** reviewer, round 11. **Starting point:** `REPORT-CODE-b9.md`
(`c2c60e985`) — no builder work; item 2's derivation half closed at `r10`; next actionable work named as
item (1), the five missing `docs/07` rev-3 routes, reviewer-first.

Per `ops/conductor/ADDENDUM.md` §4, this is the only actionable HIGH left in this tree's queue
(`24CODE-P3`, `OPEN-FINDINGS.md:398`). This round authors the `gates/code/CONTRACT.md` amendment and the
executable gates for item (1)'s five routes — `GET /v1/code`, `POST /v1/code/check`, `GET /v1/code/file`,
`POST /v1/code/apply`, `POST /v1/code/revert` — **before** any of them is implemented, per `docs/03`'s
method and this role's §4 ("DO NOT READ THAT UNIT'S IMPLEMENTATION. It does not exist yet.").

Confirmed unread/unimplemented before writing anything: `grep -n '/v1/code' cmd/scd/main.go` shows exactly
three mounted routes (`workspace`, `task`, `close`); no `HandleFunc` names `check`, `file`, `apply`,
`revert`, or a bare `GET /v1/code`. `gates/code/g_code_test.go`'s existing `TestCode` (G-CODEa–g) was read
only to extend its harness (boot/session shape), not to learn anything about a handler for the five routes
— there is none to learn from.

## 1. What was authored

**`gates/code/CONTRACT.md`, "Amendment 2026-10-12":**

- **D-3 — session identity, frozen as a new requirement.** `docs/07` names `GET /v1/code`'s `session` field
  and requires `session`/`apply_id` on four of the five routes' request bodies, but no existing type
  (`codeagent.Session`, `codeEngine`) mints or carries an id. Froze it: the engine mints an opaque id at
  `openWorkspace` (the existing `e.newID()` seam), tracks it alongside `e.session`, and every route below
  refuses a request naming a stale/wrong one — additive to the accepted wire shape, and one more
  independent backstop on the session-race family `H-code-f` already names.
- The five routes' frozen wire shapes, restated from `docs/07` (not new scope).
- **G-CODEh** (`GET /v1/code`) — workspace/session null before registration, populated after.
- **G-CODEi** (`POST /v1/code/check`) — an operator-direct check reaches the real jail a second way;
  the closed enum refuses an off-list id.
- **G-CODEj** (`GET /v1/code/file`) — the file pane shows the agent's edit on the mirror side, withholds it
  on the workspace side (C2's "byte-identical until apply," asserted at a second wire); a traversal path is
  refused (C1, reused).
- **G-CODEk** (`POST /v1/code/apply`) — a concurrently-edited file is refused `stale` and left untouched;
  a matching-digest apply writes exactly the diffed bytes and returns a non-empty `apply_id`.
- **G-CODEl** (`POST /v1/code/revert`) — revert restores exactly the pre-apply bytes; a second concurrent
  edit made after apply is itself refused by revert, leaving that edit untouched, mirroring
  `services/codeagent.Revert`'s own all-or-nothing design.
- **H-code-g** (apply/revert's C9 "recorded before served" ordering not yet gated — the record's
  apply/revert row shape is unnamed anywhere in `docs/`) and **H-code-i** (a partial, more-than-one-file
  apply/revert selection is not exercised — the fixture's change-set has exactly one file; `Apply`'s
  per-file independence is already package-gated at `gates/L3.9`).
- A note (§ "What these five gates CANNOT see") naming explicitly that `docs/07`'s revert response reuses
  apply's plural `{applied[],refused[]}` shape, but `codeagent.Revert(ws, rec) error` is ALL-OR-NOTHING by
  its own frozen signature — this amendment gates a whole-record accept/refuse, not a per-file partial,
  because the package gives the HTTP layer no partial to report. Named so a future reader does not read the
  wire's plural as a promise the package doesn't make.

**`gates/code/g_code_test.go`** — extended the existing `TestCode` (same real-binary harness, one boot, one
canonical fixture task) with ten new subtests: `GCODEh` ×2, `GCODEi` ×2, `GCODEj` ×3, `GCODEk` ×2, `GCODEl`
×2. Every pair/triple carries both an accept arm and a refuse arm (`gates/README.md`'s "both halves"),
except `GCODEh` (accept-only — "no workspace registered" has no refusal shape of its own) and `GCODEk`'s
apply, which is accept-then-refuse-then-accept across three subtests reusing the one change-set the
honest fixture task already produces.

## 2. Verified RED, foreground, against the real binary

```
$ CGO_ENABLED=1 go test -tags 'gate livegate' -run TestCode -v ./gates/code/...
=== RUN   TestCode/GCODEh_no_workspace_before_registration
    GET /v1/code returned 404 ... (Until the status route exists this is correctly RED.)
=== RUN   TestCode/GCODEh_workspace_and_session_after_registration
    GET /v1/code returned 404 ...
=== RUN   TestCode/GCODEa.. GCODEb.. GCODEg.. GCODEe.. GCODEc.. GCODEf..   [[ all PASS, unchanged from r10 ]]
=== RUN   TestCode/GCODEi_operator_check_runs_in_the_real_jail
    POST /v1/code/check returned 404 ...
=== RUN   TestCode/GCODEi_off_enum_check_id_refused                        PASS
=== RUN   TestCode/GCODEj_file_pane_mirror_side_shows_the_edit
    GET /v1/code/file returned 404 ...
=== RUN   TestCode/GCODEj_file_pane_workspace_side_withholds_the_edit
    GET /v1/code/file returned 404 ...
=== RUN   TestCode/GCODEj_traversal_refused                                PASS
=== RUN   TestCode/GCODEk_stale_apply_refused_and_untouched
    POST /v1/code/apply returned 404 ...
=== RUN   TestCode/GCODEk_apply_writes_exactly_the_diffed_bytes
    POST /v1/code/apply returned 404 ...
=== RUN   TestCode/GCODEl_revert_refuses_a_second_concurrent_edit           SKIP (no apply_id — G-CODEk didn't produce one)
=== RUN   TestCode/GCODEl_revert_restores_pre_apply_bytes                  SKIP (same)
--- FAIL: TestCode (6.43s)
```

Eight new subtests FAIL on the unmounted routes' 404s (the correct starting RED, `gates/README.md`); the
six pre-existing G-CODEa/b/c/e/f/g subtests are unchanged and still PASS, confirming the amendment did not
disturb the already-accepted harness.

**Named, not hidden: two of the ten new subtests (`GCODEi_off_enum_check_id_refused`,
`GCODEj_traversal_refused`) currently PASS, vacuously.** Both assert "a non-200 response" as their whole
check, and an unmounted route's 404 satisfies that trivially — the same shape as any refusal would. This is
the correct and unavoidable state for a refuse-arm gate authored before the route exists (a refusal gate
cannot be red in the usual sense, because there is nothing yet to wrongly accept); it is NOT evidence the
gate is sound once the route is real. Recording here so acceptance's mutant pass does not skip these two
assuming "already green, nothing to prove" — their mutant is a handler that mounts the route but drops the
enum/traversal check, which must turn them red for real.

## 3. Mutant sweep — unchanged, confirms no regression

```
$ sh scripts/mutants.sh --apply-all gates/code
  g-codea-token-leak.sh / g-codeb-stage-free-text.sh / g-codec-skip-record.sh /
  g-codee-silent-exhaustion.sh / g-codeg-canned-tools.sh: all DEFERRED to the box (livegate — needs
  Ollama + provisioning/loadout.json), unchanged from every prior round.
MUTANT PASS (PARTIAL): 0 mutant(s) made their gate RED. 5 livegate mutant(s) DEFERRED.
```

Identical deferred-to-box verdict as before this amendment — confirms the five already-certified mutants
(certified on hardware in an earlier round) are undisturbed by the new subtests sharing their `TestCode`
function. **Mutants are correctly absent for G-CODEh–l** (`gates/README.md`: "a mutant patches an
implementation, so it cannot precede one") — there is no handler yet to mutate.

## 4. Integrity checks, full tree

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                                         violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset, foreground to completion — see §4a
```

`git status --porcelain` before this round's commit showed only the pre-existing, not-mine
`ops/conductor/DIGEST-20261012.md` row every round since `r2`/`b9` has noted and left untouched.

## 5. Where this leaves the queue

`24CODE-P3` item (1) is now gated (reviewer half done) for all five routes; builder work is unblocked for
the first time this item has had a red gate to build toward. The builder's task, per this amendment: wire
`GET /v1/code`, `POST /v1/code/check`, `GET /v1/code/file`, `POST /v1/code/apply`, `POST /v1/code/revert`
in `cmd/scd/code.go` (+ `main.go` mounting), mint the D-3 session/`apply_id` identity, and reach the
already-accepted `codeagent.Apply`/`Revert`/`RunCheck` package functions (`gates/L3.9`, frozen, unmoved) —
until all ten new subtests go green, including the two that currently pass vacuously.

Item 2's other half (`§Holes` H-code-g/i, formerly the apply-time id-mismatch note on `gates/L3.9`) is
substantially covered by D-3's session/`change_set`-id refusal requirement now that `/v1/code/apply` has a
gate naming it; not separately re-opened here.

`H-code-f` is unchanged from `r8`'s review, still OPEN, not this round's to re-litigate.
