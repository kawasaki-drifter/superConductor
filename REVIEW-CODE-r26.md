# REVIEW-CODE-r26 — `24CODE-P16`'s three rulings, plus `24CODE-P3` item 2, gated (Amendment round 9)

**Tree:** `surface/code`. **Phase:** reviewer, round 26. **Starting point:** `78fad0768` (b23, "no new
work") at `HEAD`.

## 1. Phase

D (builder mid-round, nothing for it to build) does not apply here: `b23` found `24CODE-P16`'s three
rulings fully ungated — "None of the three gates exist yet" — which is squarely **§4, GATE THE NEXT
UNIT** (an amendment to an already-gated unit, same discipline every prior `gates/code` amendment in
this file has used). `24CODE-P3` item 2 (change-set id binding, C6) is also taken up in the same round:
`b23`'s report said it "needs a `D-item` framing that does not exist yet," but on inspection the
property it names is already fully specified — `docs/design` C6 and the finding's own text both state
it unambiguously ("an apply naming an id that is not the session's current change-set is refused") —
so no actual adjudication was outstanding, only a gate nobody had written yet. Gated directly rather
than routed through `ops/conductor/DECISIONS-PENDING.md`, since that channel is for genuine scope
readings or trades with no frozen answer, not a stand-in for "nobody got to it."

## 2. What I did

Read `24CODE-P16`'s own ruling text (`OPEN-FINDINGS.md`) and the `docs/07`/`ops/conductor/CODE-TREE.md`
amendments the same commit (`b414d5093`) carries — the record shape ruling 2 needed, already named by
the operator, not invented here. Read `cmd/scd/code.go`'s CURRENT `apply`/`revert`/`streamTask` at HEAD
to confirm each ruling's starting state (this is an amendment to an existing, already-built unit — not
a not-yet-built one — so reading the current shipped handler is the same discipline every prior
`gates/code` amendment round in this file already uses, never reading a FIX that doesn't exist yet).

Confirmed directly against the code (not assumed from the ruling's own prose):
- `revert`'s session recheck (added for `24CODE-P14`/`G-CODEt`) is released (`e.mu.Unlock()`) BEFORE
  `codeagent.Revert(ws, capp.rec)` runs — the exact "recheck released before the write it guards"
  shape ruling 1 names, still present after `r25`'s acceptance of the OLD (now-superseded) `G-CODEt`.
- `apply` never calls `record(...)` anywhere, and neither does `revert` — ruling 2's "no record append
  at all" is literal, not a simplification.
- `handleCodeApply` decodes `req.ChangeSet` off the wire and then never passes it to
  `codeEngine.apply(req.Session, req.Files)` — unrelated to `24CODE-P16`'s three rulings, but the
  exact shape `24CODE-P3` item 2 names, and gated in the same round (§1 above, `G-CODEy` below).
- `codeagent.Result` (`services/codeagent/envelope.go`) has no field for the operator's task text and
  no per-tool-call record (name/path/digest/outcome) — ruling 3's gap, confirmed by reading the struct,
  not inferred from the served wire shape alone.

**Four gates, one amendment (`gates/code/CONTRACT.md` Amendment round 9):**

- **G-CODEt TIGHTENED** (ruling 1) — the branch `r24`/`r25` accepted ("supersession answers, revert
  then refuses") is removed as a pass; a reopen that answers while the revert sits paused is now
  itself the failure. `gates/README.md` + this role's §4 both permit amending a frozen gate when the
  amendment is a recorded, reasoned reaction to new information (here, the operator's own ruling that
  the accepted branch is wrong) — not a weakening.
- **G-CODEv** (ruling 1, apply's symmetric half) — the SAME D-4 read-pause lever already wraps apply's
  own capture-after-write read (a different call site, not a different mechanism), so no new
  product-code seam was needed to author this gate. Control-first, same discipline G-CODEt's own
  control already established.
- **G-CODEw** (ruling 2, `H-code-g` discharge) — apply and revert each append one linked `computation`
  record row, per the record shape `docs/07` now names (same commit as the ruling). A fresh
  apply/revert pair is driven (re-applying the main task's own noted change-set) so this gate owns its
  own `apply_id` end to end rather than reusing `GCODEk`/`GCODEl`'s already-consumed one.
- **G-CODEx** (ruling 3) — C9's full list, checked in once: the recorded row also carries the
  operator's task text (`"gate code probe"`, verbatim) and each tool call (`edit`, `run_check`) by
  name/path/digest/outcome, using the SAME content-digest convention `refs[]`/`checks[]` already
  establish (named explicitly, so a future reader does not invent a second one).
- **G-CODEy** (`24CODE-P3` item 2, a separate item, same round) — an apply naming a change-set id
  that is NOT the session's actual current one must not apply the named file. Positioned to run AFTER
  `GCODEl`'s own revert, not before `GCODEk`'s first apply, specifically so a reproduction here (today,
  an unintended REAL write, since the current handler ignores the field) cannot perturb `GCODEn`'s
  own already-accepted `never-fired`-before-any-real-apply precondition check — caught by running the
  full suite after a first draft placed it earlier and broke that check (§7 below). The file is
  force-restored on exit regardless of this gate's own pass/fail, so `G-CODEw`'s own fresh
  apply/revert cycle right after it starts from the same known state either way.

**Verified RED against the real, unfixed handler**, foreground, to completion:

```
CGO_ENABLED=1 go vet -tags "gate livegate" ./gates/code/...                clean
CGO_ENABLED=1 go test -tags "gate livegate" -count=1 -run 'TestCode$' -v ./gates/code/...
  GCODEt_revert_never_writes_after_its_session_is_superseded   FAIL (reopen completes mid-pause — correct RED)
  GCODEv_apply_never_races_a_concurrent_workspace_reopen        FAIL (same shape, apply's own call site)
  GCODEw_apply_and_revert_are_recorded_before_served            FAIL (no computation row at all — correct RED)
  GCODEx_task_text_and_tool_calls_are_recorded                  FAIL (task field decodes empty — correct RED)
  GCODEy_apply_refuses_a_mismatched_change_set_id               FAIL (applied a.py anyway — correct RED)
  26/26 pre-existing subtests                                   PASS — no rot
```

No mutants written this round — nothing is built yet to mutate against the tightened/new properties,
the same reasoning every first-round amendment in this file uses (`G-CODEr`'s first round, r20). The
pre-existing `g-codet-revert-never-rechecks.sh` mutant (certified RED under the OLD, now-superseded
`G-CODEt` contract at `r25`) is left in place as historical acceptance evidence for that closed round —
not re-certified against the tightened gate, and not deleted; a fresh mutant for the tightened property
("release the lock before the write," `24CODE-P16`'s own suggested shape) is acceptance-round work once
the builder's shared lock (D-6) lands.

**Recorded two new holes**, both reasoned rather than guessed:
- **`H-code-k`** — `streamTask`'s own re-check-to-record window stays unobservable by this harness.
  Not my own finding: ruling 1 says so itself ("no gate can pause there"), and I checked that this
  harness's fixture composition indeed has no lever inside that specific window without a
  product-code synchronization seam — the same shape `H-code-d`/`H-code-f` already carry for this unit.
- **`H-code-l`** — `G-CODEw`'s fault-injection half ("an act whose append fails is undone before the
  error is answered") has no committed mechanism. Identical gap to `H-code-b`'s own treatment of the
  task route; G-CODEw asserts the always-achievable half (row exists, linked, after a successful call)
  and names the rest as a hole rather than faking a fault-injection lever that doesn't exist.

## 3. `24CODE-P16`'s ruling 3 names `domain` as the carrier — checked, it exists, and I chose not to use it

Ruling 3's own text (`OPEN-FINDINGS.md`) says the task text and tool-call list "ride in the recorded
envelope's `domain`." Checked directly, not assumed: `envelope.Envelope` (`api/envelope/envelope.go:108`)
DOES carry a real `Domain map[string]json.RawMessage` field — "opaque to the core... carried verbatim...
inspected only by the pack that owns its key" (the package doc, lines 8–12/98–99). My first pass read
both files too quickly and concluded no such field existed anywhere; it exists, on the CORE envelope
type, and the ruling's citation was correct. Corrected before this round's gate was finalized, not after.

Having found it, I did NOT route `G-CODEx` through it, for a reason recorded here rather than silently
switched: `envelope.New(id, t, kind, class, producer, body)` — the package's own "only door" (its doc
comment: "same reasoning as core/capability") — has no `domain` parameter, and `codeagent.NewEnvelope`
calls exactly that constructor. Populating `Domain` would mean either (a) widening `envelope.New`'s
signature, a CORE-package change touching every Kind (Ask/Report/Computation, not just Code) for one
verb's own two fields, or (b) constructing `envelope.Envelope{}` as a struct literal instead of through
`New`, bypassing the one validation door the package doc calls out by name. Both are materially bigger,
higher-blast-radius changes than this amendment's own two new fields on `codeagent.Result` — which
ALREADY flows wholesale into `env.Body` via `json.Marshal(r)` (`NewEnvelope`'s own first line), so
`task`/`tool_calls[]` land in the SAME recorded row through the SAME existing marshal call, no
constructor change needed anywhere. The property ruling 3 asks for (task text + tool-call list ARE
recorded) is satisfied either way; the exact carrier is this role's call per "own the contract, not
just the assertion" (the same latitude D-3/D-4/D-5 already used for their own field names) — recorded
as a deliberate deviation from the ruling's suggested vehicle, not an oversight, so a future reader
does not re-derive the same two options and wonder why `Domain` was passed over.

## 4. Verified green (full integrity set, this round)

```
CGO_ENABLED=1 go build ./...                                        clean
sh scripts/citations.sh --check                                     violations=0 (cited=413 resolving=408, unchanged)
sh scripts/lineage.sh --check                                       violations=0 (files=420, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire (foreground, to completion)                           deterministic subset GREEN
```

`just tripwire`'s one non-green line (`seal-fails-closed EPHEMERAL twins`, UNREACHABLE-THIS-ROUND, "the
screen is LOCKED") is the pre-existing hardware-screen-lock caveat `r23`/`r24`/`r25` already recorded —
unrelated unit (`L2.3`), unrelated tree-scope, not a regression from this round's work.

## 5. `OPEN-FINDINGS.md`

Appended only (this tree's own rows, per `ops/conductor/ADDENDUM.md` §0's naming/scope rule):
- `24CODE-P16`'s Status cell updated from bare `OPEN` to "gates authored... Builder work next: the
  shared lock (D-6) and the apply/revert record append" — the row stays OPEN (nothing is built yet).
- `24CODE-P3`'s Status cell updated to record item 2's gate (`G-CODEy`) and to note that items 3–6 are
  each separately closed per their own citing rows and item 1 is the only sub-item still fully open
  (carried forward as `24CODE-P16`'s own continuation) — the row itself stays OPEN.

## 6. The builder was right about

`b23`'s gap analysis (§1 of that report) correctly named all three of `24CODE-P16`'s obligations as
fully ungated and correctly declined to invent a gate itself — "a gate is authored RED before any of
this is builder work. Neither `24CODE-P16`'s three rulings nor item 2 has one." Its own citation of
`gates/code/CONTRACT.md`'s text still describing the branch `24CODE-P16` ruled out was the exact
starting point for this round's work.

## 7. My own errors, named

First draft of `G-CODEw`'s subtest reused `GCODEk`/`GCODEl`'s already-consumed `applyID` before
noticing that `GCODEl_revert_restores_pre_apply_bytes` (the subtest immediately before it) already
deletes that id from `e.applies` on a successful revert — a second revert naming it would correctly
fail with "no open apply named", which would have made `G-CODEw` RED for the WRONG reason (a stale id)
rather than the reason it exists to prove (no record append exists). Caught before running the test,
by re-reading `revert`'s own `delete(e.applies, applyID)` line; rewritten to drive a FRESH apply/revert
pair (re-applying the same still-live `change_set.ID`) that this subtest owns end to end.

First draft of `G-CODEy` was placed BEFORE `GCODEk`'s own first apply (reusing `workspaceRoot`/
`sessionID`/`changeSet` while `a.py` still held its pristine bytes). Running the full suite surfaced a
real regression I introduced: against the current (unfixed) handler, `G-CODEy`'s own mismatched-id
apply call SUCCEEDS (it applies `a.py` anyway, which is exactly the defect it exists to prove) — and a
real successful apply legitimately marks the `apply` capability exercised, so `GCODEn_apply_not_
exercised_by_an_all_refused_call`'s own already-accepted precondition ("never-fired before this point")
broke, FAILING a gate that had nothing to do with this round's work. Caught by re-running the full
`TestCode` suite (not by reasoning about it in advance) and fixed by moving `G-CODEy` to run AFTER
`GCODEl`'s revert, where the capability transition has already been asserted, plus a `defer` that
force-restores `a.py`'s pristine bytes regardless of outcome so `G-CODEw`'s own fresh cycle right
after it is unaffected either way. Also initially misread `ruling 3`'s own cited field name (`domain`)
as nonexistent before finding it IS a real field (§3 above) — corrected before finalizing, not after.

## 8. Next actionable work (named, not started this round)

- **Builder**: wire D-6 (the shared lock spanning session-check to last-effect for `apply`/`revert`,
  with `openWorkspace`/`closeSession` blocking on it), the apply/revert record append (D-7's shape),
  and the change-set id check (`G-CODEy`) to green all five new/tightened gates. `TODO-L5.8.md` stays
  the fallback per this tree's addendum §0 if no gated L3.9 work is available in a given round — it is
  not; this amendment supplies gated work.
- **Reviewer**: once the builder's fix lands, the acceptance mutant pass for all five gates
  (`g-codet`'s existing mutant needs re-authoring against the tightened property, not reuse). After
  that, `24CODE-P3`'s own row has only item 1 (apply/revert end-to-end, now carried by `24CODE-P16`)
  left fully open.
