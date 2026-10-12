# REVIEW-CODE-r9 — reopen `gates/L3.9` §C6: `ChangeSet.ID`, `G-L39-C6f` (`24CODE-P3` item 2)

**Tree:** `surface/code`. **Phase:** reviewer, round 9. **Starting point:** `REVIEW-CODE-r8.md`
(`86efc0ac5`) / `REPORT-CODE-b7.md` — `24CODE-P4`'s gate/mutant side fully closed, `H-code-f` reviewed
and left OPEN. Per the severity rule (`ops/conductor/ADDENDUM.md` §4), `24CODE-P3` (HIGH,
`OPEN-FINDINGS.md:398`) is the only actionable HIGH left in this tree's queue, so it is this round's
work. `24CODE-P3` names seven items; this round takes item **(2) the change-set id binds the bytes**,
the one package-level, self-contained, already-coupled-to-an-accepted-contract piece — see "Why this
item, and not the others" below.

## 1. What the finding actually names, read against the accepted code

`24CODE-P3` item 2: *"The change-set id binds the bytes (C6): `change_set.id` is derived from the
files' digests and diffs, never random, and an apply naming an id that is not the session's current
change-set is refused. Gate it — 'no gate observes it' is the hole, not a licence."*

Read `services/codeagent/changeset.go` (already-accepted code, C6 landed and mutant-certified in an
earlier round — reading it now is in scope, same as reading any earlier-accepted unit) and
`cmd/scd/code.go` (likewise accepted) before writing anything, to confirm the finding is live rather
than already moot:

- `ChangeSet` has **no `ID` method at all.** `ChangeSetView.ID` (the wire's `change_set.id`,
  `services/codeagent/envelope.go:39`) is populated at `cmd/scd/code.go`: `result.ChangeSet =
  &codeagent.ChangeSetView{ID: genID(), Files: files}` — `genID()` (`cmd/scd/verbs.go:1257`) is the
  SAME generic random-id helper every other verb stamps its envelope `id` with. `change_set.id` is
  exactly the "random, never derived from the bytes" shape the finding names, confirmed by reading the
  source, not inferred from an absence.
- `Apply` (`services/codeagent/changeset.go`) takes a `*ChangeSet` directly, never an id — there is no
  session-level "look up a change-set by id" surface anywhere, because `POST /v1/code/apply` does not
  exist (`24CODE-P3` item 1; `cmd/scd/main.go` mounts three of eight `docs/07` rev-3 routes). The
  "refuse a mismatched id" half of this item has no HTTP surface to attach to yet.

So the finding is live, and splits cleanly along the line the package/wire split already draws
everywhere else in this unit (`gates/L3.9` package-level vs. `gates/code` wire-level): the **derivation
property** (never random, a pure function of the bytes) is package-level and gateable today; the
**apply-time refusal** needs `/v1/code/apply` to exist first.

## 2. Why this item, and not the other six, this round

Read all seven against what each needs before it is gateable, not just in the order the finding lists
them:

- **(1) the five missing routes** — the largest item, and the one `BUILD-QUEUE.md`'s own text names as
  bounding `Q-L5.8`. Doing it honestly means a `gates/code/CONTRACT.md` amendment per route (apply,
  revert, check, file, the status shape) plus real-binary gates for each — multiple rounds' worth by
  this unit's own established pace (one gate landed per round, `r7`→`r8`). Starting it properly is next,
  not skippable, but not finishable honestly in one round.
- **(3) mirror root in boot sweep + zeroize** — `cmd/scd`'s boot-sweep and zeroize code is a surface
  this unit's own `§Holes` item 2 already named as undecided ("carried to `gates/code` ... or the
  dedicated wiring pass, whichever lands it — not decided here"); picking it up means reading and
  understanding that wiring for the first time this tree, a separate investigation from this item.
- **(4) registration refuses store path / app bundle path** — confirmed live by reading
  `cmd/scd/code.go`'s `applianceForbiddenPaths`, whose own comment already names the gap ("the store
  path and app bundle path are not reachable from this wiring seam today"). Real, but it is a
  `cmd/scd`-wiring item needing the same kind of real-binary gate as (1), not a quick package-level add.
- **(5) `/v1/status` truthfully reports apply** — depends on apply existing (item 1).
- **(6) `refs[]`/`checks[].check_id` carry real values** — needs reading `codeagent.Ref`/`CheckSummary`
  construction across both the tool handlers and `streamTask`; a second, separate investigation.
- **(2) the change-set id** — the only item whose full derivation-half fix is a single new method on an
  already-specified type (`ChangeSet`), couples to a CONTRACT section (`§C6`) already frozen and
  precedented twice this tree (`r4`'s `G-L39-C2f/g`, `r7`'s `G-L39-C13d` — "reopen a frozen section,
  measure RED against the accepted code, no mutant yet, record the reason"), and needs no new wiring
  investigation to confirm it is live. Scoped to finish in one round; the apply-refusal half is
  correctly deferred, not silently dropped (see §3).

Picking the most self-contained actionable HIGH-finding item, rather than starting the largest one and
leaving it half-authored, matches this unit's own established pace and the severity rule's own text
("actionable this arc").

## 3. What changed

`gates/L3.9/CONTRACT.md` §C6, reopened (same licence as `r4`/`r7` — "changing a frozen gate requires a
recorded reason," here `24CODE-P3` item 2, an operator-filed finding):

- Added `func (cs *ChangeSet) ID(m *Mirror) (string, error)` to the `ChangeSet` signature: derived from
  `Files(m)`'s own fields (Path/Op/BaseDigest/NewDigest/Diff, Files' own sort order), sha256, hex —
  recomputed fresh every call, never cached, never random/time/instance-scoped.
- Forbidden list amended: an `ID` mixing in `time.Now`/`math/rand`/`crypto/rand`/a counter/the
  `*ChangeSet` pointer's own address; an `ID` hashing anything not already in `Files(m)`'s fields; an
  `ID` memoized from the first call.
- **`G-L39-C6f`** added: `cs.ID(m)` is stable across repeat calls on the SAME instance (necessary but
  NOT sufficient — a cached-random id would also repeat); the discriminating assertion is that a
  SECOND, independently constructed `ChangeSet`/`Mirror` pair, built from byte-identical
  workspace/mirror content with the identical `Note` sequence, converges on the **identical** id to the
  first pair's; and a further edit to either changes its id.
- `§Holes` item 5 added: the apply-time "refuse a mismatched id" half is named and carried to whichever
  round lands `/v1/code/apply` (`24CODE-P3` item 1) — not gated here, not silently dropped.
- Change log row added (`r9`), citing `24CODE-P3` item 2 and the `ADDENDUM.md` §4 severity rule as the
  reason the amendment is legitimate this round.

`gates/L3.9/g_l39_c6_changeset_test.go`: added `identicalChangeSetFixture` (a second, independent
Workspace+Mirror+ChangeSet over the exact same paths/content/ops as `changeSetFixture`, in a fresh temp
tree — so the two instances never share memory) and `TestGL39C6f_IDDerivedFromBytesNeverRandom`.

## 4. Verified RED

`ChangeSet` has no `ID` method today, so the gate does not compile — the correct form of RED for a
signature gap (`gates/README.md`: "a signature drift means the gate does not compile, and that is
red"; same reasoning `REVIEW-CODE-r7.md` recorded for `G-L39-C13d`, one step earlier — that one was a
behavior gap against existing methods, red at runtime; this one is a gap against a method that does
not exist yet, red at compile time):

```
$ CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C6 ./gates/L3.9/...
gates/L3.9/g_l39_c6_changeset_test.go:291:19: cs1.ID undefined (type *codeagent.ChangeSet has no field or method ID)
gates/L3.9/g_l39_c6_changeset_test.go:295:19: cs1.ID undefined (type *codeagent.ChangeSet has no field or method ID)
gates/L3.9/g_l39_c6_changeset_test.go:309:18: cs2.ID undefined (type *codeagent.ChangeSet has no field or method ID)
gates/L3.9/g_l39_c6_changeset_test.go:327:19: cs1.ID undefined (type *codeagent.ChangeSet has no field or method ID)
FAIL	superconductor/gates/L3.9 [build failed]
```

No mutant written — same reasoning `r7` recorded for `G-L39-C13d`: a mutant patches an implementation,
and `ID` has none yet.

This compile failure is confined to `gates/L3.9`'s own test binary: `go build ./...` does not compile
`_test.go` files and stays clean; `just tripwire`'s deterministic subset names no `gates/L3.9` test
(`grep -n 'L3.9' justfile` — no match) so it is unaffected; the two integrity checks CLAUDE.md names
specifically (`gates/D0` `TestG09`, `scripts/citations.sh`/`scripts/lineage.sh`) touch neither
`gates/L3.9` nor `services/codeagent`.

## 5. Integrity checks, full tree

```
gofmt -l gates/L3.9/g_l39_c6_changeset_test.go           clean (no output)
CGO_ENABLED=1 go build ./...                             clean
sh scripts/citations.sh --check                          violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                             violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   ok
just tripwire                                             [see §6 below — ran to completion before commit]
```

## 6. `just tripwire`, verbatim

```
== TRIPWIRES — deterministic, executed this round (PROMPT-PROVE §3) ==
...
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
LIVE/unbuilt tripwires must be proven on the box (see 24TRIP-P1).
```

Confirms §4's claim mechanically: the `gates/L3.9` compile-red this round introduced is invisible to
`just tripwire` (it names no `gates/L3.9` test), and the deterministic subset — a DIFFERENT set of
units entirely — stays GREEN, unaffected.

## Where this leaves the queue

`G-L39-C6f` is gated (`r9`), RED, uncommitted-to-green — the builder's next round greens it (one new
`ChangeSet.ID` method, and swapping `cmd/scd/code.go`'s `genID()` call for it in the
`ChangeSetView.ID` assignment), then a future round's mutant pass accepts it. `24CODE-P3`'s other six
items are unchanged and remain open, in the priority this round's §2 argues: item (1) — the five
missing `docs/07` rev-3 routes — is the next and largest, followed by (4) (confirmed-live,
`cmd/scd`-wiring) and (3) (needs the boot-sweep/zeroize investigation `§Holes` item 2 already flagged
as undecided). `H-code-f` (`gates/code/CONTRACT.md`) is unchanged from `r8`'s review, still OPEN, still
not this round's to re-litigate.
