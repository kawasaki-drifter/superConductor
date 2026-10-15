# REVIEW r338 — accept `gates/grounding-fronted-lead` (`24GROUND-P53`, group D rows 34/62)

## Phase

Read state fresh (§1). Two live units from the `24GROUND-P53` campaign, both authored last round (r336/
r337, directory mtimes 14:08/14:38-14:40):

- `gates/grounding-fronted-lead` (`G-FRL`) — gate GREEN, `mutants/` EMPTY ⇒ **Phase A, ACCEPTANCE.**
- `gates/grounding-scope-purpose-noun` (`G-SPN`) — gate RED (3/3 admit rows: `admit-01`/`-13`/`-15` all
  want ADMITTED, got REFUSED) ⇒ **Phase D, builder mid-unit, nothing for the reviewer to do.** Confirmed
  by direct run, not assumed:

  ```
  $ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-scope-purpose-noun/...
  --- FAIL: TestGroundingScopePurposeNoun (0.00s)
      --- FAIL: TestGroundingScopePurposeNoun/admit (0.00s)
          admit-01/-13/-15: want ADMITTED, got REFUSED
  ```

  Builder is already fed (one gated, unbuilt unit waiting); nothing in `ADDENDUM.md` §4's "KEEP THE
  BUILDER FED" clause applies. This review does the acceptance phase only.

## A process hole, found before any gate work — persisted, not authored

At session start `git status` showed `api/grounding/support.go` STAGED (not committed) with a 77-line
diff implementing `G-FRL`'s own fix: `leadIsConcessive`, `concessivePrepositions`,
`concessivePrepositionPhrase`, and the `dropsFrontedAdjunct` carve-out the gate's `CONTRACT.md` §1 (`FRL-1`)
describes. `ops/conductor/DIGEST-20261015.md` shows why: arc 7's builder slot (15:39) ran and left
`dirty:2` with commit `none`, and the following adjudicator slot (15:40) also left it `none [dirty:2]`.
No `REPORT-*.md` or `TODO-*.md` for this work exists anywhere in the tree — the builder's own memory of
this round, including any `## HOLES` it may have hit, is gone. Flagging this rather than silently
absorbing it: whoever reads this should not assume a clean builder→reviewer handoff happened here.

Read the diff before touching anything (comments cite `CONTRACT.md` §0/§1 correctly, the function is the
one the gate's own header names, no arm-naming or internals exposed beyond what `CONTRACT.md` §3 already
sanctions). Verified independently before persisting it, not taken on faith: `CGO_ENABLED=1 go build
./...` clean, `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-fronted-lead/...` → `ok`,
`scripts/citations.sh --check` → `violations=0`, `scripts/lineage.sh --check` → `violations=0`.

Committed it (`1b4af9eac`, labelled `BUILDER:` since the code is the builder's, not this review's) for a
mechanical reason, not a stylistic one: `scripts/mutants.sh`'s own restore path checks out each changed
file from `${orig_head}` and copies a pre-mutation snapshot back over it — which restores WORKING-TREE
CONTENT correctly but drops the INDEX's staged/unstaged split. Measured directly: ran
`--apply gates/grounding-fronted-lead/mutants/g-frl-revert-concessive-check.sh` once against the staged-
but-uncommitted tree and got `TREE NOT RESTORED` even though `git diff` after the run was byte-identical
to before — only `git diff --cached` had gone empty (the staged change became an unstaged one). The
script's own `apply_one` comment names this exact failure mode: "commit your work before running a pass."
Re-staged (content unchanged, confirmed via `git diff --cached --stat` before commit) and committed; the
mutant pass below is the re-run against a clean tree.

## Acceptance — `gates/grounding-fronted-lead`

One mutant, matching `CONTRACT.md` §6's owed shape in its directly-effective form: deletes the `FRL-1`
carve-out entirely (the `if leadIsConcessive(sentence[:i]) { return false }` block), reverting
`dropsFrontedAdjunct` to the exact pre-fix behaviour `CONTRACT.md` §4 measured (`G-FRL-admit-34`/`-62`
FAIL). Verified against code via an exact-count `python3` replace (fails loud if the anchor isn't found
exactly once — the same discipline `gates/grounding-fronted-redundancy`'s sibling mutants use), with a
post-apply `grep` confirming both the mutation landed and the original call site is gone.

`CONTRACT.md` §6 also floats a second idea — widening the carve-out to treat *every* fronted lead as
inert, to prove the closed-class check (not an unrelated mechanism) is what keeps the two causal-inversion
control rows refused. Did not author that one: `CONTRACT.md` §0 already measured, by disabling
`dropsFrontedAdjunct` entirely, that both control rows (`ctl-c12-causal-inversion`,
`ctl-causal-inversion-62`) stay REFUSED regardless — the refusal is backend-level, independent of this
function. A widen-everything mutant would therefore be INCONCLUSIVE on the control arm (it provably
cannot flip them), not a second certified property; recording that here rather than writing a mutant that
looks like coverage but certifies nothing.

```
$ sh scripts/mutants.sh --apply-all gates/grounding-fronted-lead
  g-frl-revert-concessive-check.sh: RED  (gate TestGroundingFrontedLead caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Tree confirmed restored after the real pass (`git status --short` showed only the new, untracked
`mutants/` files — no stray diff on `support.go`). Re-ran the gate and the four integrity checks after
the sweep, all clean:

```
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-fronted-lead/...   ok
sh scripts/citations.sh --check                                               violations=0
sh scripts/lineage.sh --check                                                 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             ok
```

`gates/grounding-fronted-lead` is DONE. `24GROUND-P53` group D rows 34/62 close; the row's own bar
(41/46 + 8/8, per `ops/conductor/ADDENDUM.md` §4) stays far off — this is one more measured step on a
large campaign, not a closure of `24GROUND-P53` itself (see the unit's own `CONTRACT.md` §5 residuals:
rows 37/57/18/23/32/38/46/70/63 and groups A/B/E are explicitly out of scope here).

## Where the builder was right (nothing to add this round)

No sibling finding to weigh against here — the builder's diff for this unit is sound as written; the only
gap was procedural (no commit, no report), not in the code.

## Housekeeping, not acted on

An untracked `scratch_tripwire.txt` sits at repo root (mtime 15:39:55, output of a `just tripwire` run
killed by `SIGTERM`/signal 15 — unrelated to this review's unit). A separate, currently-running `just
tripwire` process (started 15:50, per `ps`) is NOT writing to that file (`lsof` confirms), so it is debris
from an earlier, already-dead run, not live output. Left it alone rather than deleting state produced by a
process this session didn't start and doesn't fully have context on; naming it here so the next session
doesn't mistake it for a current signal.
