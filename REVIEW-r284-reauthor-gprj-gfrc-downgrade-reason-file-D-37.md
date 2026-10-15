# REVIEW r284 — re-author `G-PRJ-w`/`G-PRJ-a`/`G-PRJ-d`/`G-FRC-w` against `downgrade_reason` (`D-30` bind 3, now applied); file `D-37` for `G-VCV-w`'s separate case

## Phase

Phase C-adjacent: not a brand-new unit, but a CONTRACT-first amendment to two already-ACCEPTED, now-regressed
units, exactly the `gates/grounding-frame-clause-boundary` (`24GROUND-P56`, `REVIEW-r281`/`r282`) pattern —
amend CONTRACT first, verify RED against the real (unbuilt) product, leave for the builder, mutant pass at
acceptance. This is the item `REPORT-20261013-round8-builder.md` named as the queue's actual bottleneck:
"`docs/07-APP-API.md` §4 rev 3 now specifies the `downgrade_reason` field... but no gate asserts the shape of
it yet... This is reviewer work (CONTRACT-first re-authoring of `G-PRJ-w`/`G-PRJ-a`/`G-FRC-w`), not builder's
to start." `docs/07` §8 rev 3's own change-log entry says the same thing in the committed spec itself: "the
reviewer re-authors `G-PRJ-w`/`G-PRJ-a`/`G-FRC-w` against it first, then the builder wires it."

## 1. What was amended

**`gates/grounding-projection/CONTRACT.md`** — new §2a (§2 itself untouched, per `D-30` bind 2's explicit
freeze). States the wire mechanism `docs/07` §4 rev 3 now names (`downgrade_reason`, closed set
`{frame,projection,adjunct}`, additive on a `class=ungrounded` claim that carried an attempted citation and
was downgraded by one of those rules; `servedOnly` no longer strips it). Amended the `w`/`a`/`d` arm rows in
§3 to require membership-in-the-set assertions (never a specific member — this unit's own §2 already declines
to name where the rule lives); added the same regression requirement (`downgrade_reason == ""`) to the
already-passing `b`/`c`/`e` floor rows' descriptions. Change-log entry #3.

**`gates/grounding-projection/g_prj_a_projection_is_not_a_citation_test.go`** — added `DowngradeReason` to the
local `wireClaim` mirror and a `validDowngradeReasons` set; extended `GPRJa`/`GPRJd`'s existing refuse-loops
with a membership check on the ungrounded witness; added regression checks (new `downgrade_reason == ""`
assertions) to `GPRJb`/`GPRJc`/`GPRJe`'s already-admitted floor claims. No existing assertion weakened or
removed — every addition is a new `if` block alongside the original.

**`gates/grounding-frame-class/CONTRACT.md`** — new §2a (references `G-PRJ`'s §2a rather than restating it;
§2 untouched). Amended the `G-FRC-w` row. Change-log entry #5.

**`gates/grounding-frame-class/g_frc_the_frame_is_a_class_not_a_word_list_test.go`** — same `DowngradeReason`
field + set; extended `servedArm`'s finding-side loop with the membership check and its floor-claims loop
(`standingText`/`floorText`) with the regression check.

**Scope correction, recorded plainly:** `G-PRJ-d` (door 2 — the product's own upgrade path, same witness, same
unit) is brought into this amendment alongside `w`/`a`, even though neither `D-30`'s own bind-1 text nor
`docs/07` §8 rev 3's change-log sentence names it. Independently re-ran `./gates/grounding-projection/...`
before touching anything: `GPRJd` fails on HEAD for the identical "claim entirely absent" reason as `GPRJw`/
`GPRJa`. `docs/07` §4's own field definition text covers both doors explicitly ("model-supplied or
product-upgrade-attached"), and this unit's own `PRJ-2` is exactly the "both doors, not one" property —
24GROUND-P12 existed because a fix reached one door and not the other once already. Treating this as a
textually-supported correction to an enumeration (the shape was already committed; the arm list undercounted
it) rather than inventing new wire shape, the same kind of correction `24CONF-P35` made once already to this
same ruling's blast radius (which is also how I found it: re-running the whole package rather than trusting
the two named `-run` targets, per that finding's own lesson).

## 2. Verified RED, not assumed

```
CGO_ENABLED=1 go vet -tags gate ./gates/grounding-projection/... ./gates/grounding-frame-class/...   -> clean
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-projection/... ./gates/grounding-frame-class/...
```

Unchanged failure set and unchanged failure REASON from before this round's edit (confirmed by diffing the
`-v` output before and after): `GPRJw`, `GPRJa`, `GPRJd`, `GFRCw` still FAIL, each still on the pre-existing
vacuity guard ("no served claim carries the witness text") — because the product has not been touched and
`servedOnly` still strips the claim before any new assertion is ever reached. `GPRJb`/`GPRJc`/`GPRJe` and
`GFRCa`–`GFRCr` still PASS, including the new regression checks (the floor claims correctly carry no
`downgrade_reason` today, since nothing emits the field yet). This is the correct RED: the new assertions are
additive and unreached, not yet exercised, which is expected and recorded rather than claimed as coverage.

## 3. `24CONF-P34`/`24CONF-P35` (`OPEN-FINDINGS.md`)

Both rows carry a reviewer note this round recording the diff's application and the CONTRACT amendment, and
naming the scope correction (`G-PRJ-d`). Neither closed — they close at acceptance, after the builder wires
`wireClaim.DowngradeReason` and amends `servedOnly`, and the mutant pass runs.

## 4. `D-37` filed — `gates/grounding-veto-coverage`'s `G-VCV-w` is a sibling, not a fourth arm

Running the full affected-unit sweep (the `24CONF-P35` lesson: don't trust a named two/three-gate list,
re-run the neighborhood) turned up a FOURTH currently-red arm with the identical "claim stripped" symptom:
`gates/grounding-veto-coverage`'s `G-VCV-w`. Traced before filing, not assumed: its frozen witness
(`"...the appliance is never air-gapped and serves over the public internet."`, cited against a chunk stating
the opposite) is downgraded by the BASE CONTRADICTION veto (`gates/grounding-support`'s axis — content-token
mismatch, negation), never a frame/projection/adjunct rule; the unit's own test comment says the witness was
deliberately built as "a flat contradiction precisely so that no veto... could admit it." `D-30` bind 3 and
`docs/07` §4 rev 3's text both name exactly three rule families, never a contradiction axis — so `G-VCV-w`
will stay red FOREVER once the builder wires bind 3 exactly as specified, not merely until then. That is a
different problem than `D-36` just ruled on for `G-VSUB-a` (a corpus-absent-id citation, no real chunk to
show) — `G-VCV-w`'s witness cites a REAL, resolved chunk the product's own content veto refused, which is
textually closer to the frame/projection/adjunct cases `D-30` found worth preserving than to `G-VSUB-a`'s
"nothing real to show" case. Deciding whether that means a fourth `downgrade_reason` member or a correction to
this unit's own frozen §2 is a product-API judgment call `docs/07`'s header forbids this lane from making
directly, so it is filed as `D-37` in `DECISIONS-PENDING.md` (recommending option 1, extend the set, weakly)
rather than built or decided here. **`gates/grounding-veto-coverage` is NOT touched by this round's amendment**
— no file in that unit was edited.

## 5. The builder's `HOLES`

No open `REPORT-*.md` this round (`REPORT-20261013-round8-builder.md`: "no unblocked work" — correctly so,
confirmed independently; this round's amendment is exactly what unblocks the next one).

## 6. What the builder was right about

Round 8's own report correctly diagnosed the queue's actual bottleneck without being asked to — it traced
`downgrade_reason` through `docs/07`, confirmed by direct grep that it is neither built nor gated, named the
exact three gates, and explicitly declined to invent an ungated wire shape itself ("building `wireClaim`/
`servedOnly` to emit a field no gate asserts the shape of would be exactly the... pattern this project's own
ledger flags as a problem elsewhere"). That restraint is exactly right and is why this round had a precise,
unambiguous starting point instead of a guess.

## 7. My own errors, named

None caught this round against the product (nothing was built against these gates yet, so there is nothing
yet to have gotten wrong about the product). The one judgment call with real risk is the `G-PRJ-d` scope
widening (§1 above) — recorded plainly rather than silently folded in, specifically so a later pass that
disagrees has the reasoning to argue against rather than a `git blame` to decode.

## 8. Integrity checks

```
CGO_ENABLED=1 go build ./...            -> clean
sh scripts/citations.sh --check         -> CENSUS: cited=444 resolving=439 violations=0
sh scripts/lineage.sh --check           -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## Commits

This round's `gates/grounding-projection/`, `gates/grounding-frame-class/`, `OPEN-FINDINGS.md` and
`ops/conductor/DECISIONS-PENDING.md` (`D-37`) edits.
