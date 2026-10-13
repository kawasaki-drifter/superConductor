# AUDIT-CONFORM-2026-10-13 — fifteenth conformance pass

**Range audited:** `ed3b7cc32..b9b8354dd` (50 commits, ~21:13 BST 2026-10-12 – 02:13 BST 2026-10-13).
This range opens with the prior pass's own commit (the fourteenth, `AUDIT-CONFORM-2026-10-12D.md`) and
runs to the current `HEAD`. It is unusually wide because it also absorbs a full 27-commit side-tree
(`surface/export`, L2.7 classification + L3.6 export) merged into `main` partway through.
**Method:** docs read first (`docs/00-PRODUCT.md` in full through the 2026-10-11 §6 rows,
`docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`'s standing rulings), checklist written down
before the range was read, then the range read commit-by-commit against it, with direct re-execution of
the mandatory integrity checks, the full `just tripwire` run, and independent re-runs of the gate
packages a builder report this range flagged as broken. No code written, no `gates/` touched, no
rulings made.

## Pre-registered checklist

1. **Invariant drift** — any accepted change narrowing a `docs/00` §3 property, however green its gate.
2. **The adjudicator** — every `delegated` ruling this range (`D-X1` is the only one newly ruled here;
   `D-35` was ruled by `b057ea2e2`, before `ed3b7cc32`, and is read only as context for the CWP-3/CWP-4
   work it governs): inside the delegation? Should it have been PARKED (reserved set)? Does its stated
   ground actually appear in the docs it cites?
3. **Label honesty** — anything delegated presented as operator-reviewed, or vice versa; whether the
   `OPERATOR:`/lane-commit split and its `Claude Fable 5.1` vs `Claude Sonnet 5` co-author tag stays
   clean, including across the merged side-tree's own commits.
4. **Gate laundering** — a gate reshaped to admit the code it was written to refuse; `gates/` touched by
   a non-reviewer lane; a mutant pass asserted rather than independently re-run; an ACCEPTED gate gone
   silently red with no mechanical rail watching it (the `docs/04` #9/#10, `docs/03` §4, r138, and this
   range's own `24CONF-P37`/`P38` shape, checked for recurrence rather than assumed closed).
5. **Parked-item rot** — `AWAITING-OPERATOR.md` / `DECISIONS-PENDING.md` items silently worked around
   instead of waited on.

## Verdicts

**1. Invariant drift — CLEAN.** `git log ed3b7cc32..HEAD -- docs/00-PRODUCT.md docs/01-ARCHITECTURE.md
docs/02-DELIVERABLES.md docs/03-METHOD.md docs/04-ANTIPATTERNS.md` returns nothing: no constitution file
was touched this range, by any lane, including inside the merged `surface/export` tree. The `L2.7`/`L3.6`
export work that landed (classification marks at ingest, signed-PDF export to local media) implements
`docs/00` §3/§4's existing "export is different… local media only, behind the confirm boundary" row
rather than changing it; nothing in the merge touches §3's text.

**2. The adjudicator — CLEAN.** `D-X1` is the only ruling landed in this range (`379fc418e`), on whether
extending `scripts/hooks/guard-bash.sh` to mechanically enforce the `surface/export` tree's own
amendment-log discipline is in-delegation rail work. Read in full and checked against the tree, not
taken on the proposer's word:
- The ruling's central move — reading `ops/conductor/ADDENDUM.md` §2's "Rails CODE… is **not**
  instructions and stays gated dual-hand work as before" as settling exactly this question — is a
  correct, direct quotation; the addendum text does say that, verbatim, at the cited location.
- Its "against the recommendation" check (cross-tree blast radius) was independently re-verified rather
  than assumed: `git diff main..HEAD -- scripts/hooks/guard-bash.sh` is empty at the time of this audit
  too, and the file still carries no `EXPORT-TREE.md` check at `HEAD` — the ruling authorized the work,
  it did not land it, and nothing has landed it since (`grep -n "EXPORT-TREE" scripts/hooks/guard-bash.sh`
  returns nothing). So the ruling's own scope (routing question only) is accurately represented in
  `OPEN-FINDINGS.md`'s `24EXP-P2` row, which still reads OPEN pending implementation.
- Not reserved-set: this is a mechanical, additive pre-commit check, not a change to any role prompt,
  agent definition, or the addendum itself (the 2026-10-11 reserved-set extension's actual target), and
  not a settings-file permission grant (`D-7`'s domain). The ruling correctly declines to treat "rails
  code" as "instructions."

Separately, the one commit with the shape of an operator-reserved act this range — `c2c7f1fc2`, merging
`surface/export`'s 27 commits into `main` — is not a ruling but a direct operator act, quoted verbatim in
the commit message ("I delegate merging into main to you so we can work faster", 21:45) and correctly
labelled `OPERATOR:` with a `Claude-Session:` link. A git merge of two conductor trees is not named in
`ADDENDUM.md` §2's reserved set (distribution, completion-set changes, §3 relaxation, constitution
amendment, physical/live acts, MBOM sign-off, instructions changes), and the commit message itself
discloses exactly what did and did not land (no route, no `docs/07` row, no shell surface, no re-ingest
of existing documents) — an honest boundary statement, not an overclaim.

**3. Label honesty — ONE FINDING, filed below (`24CONF-P41`). Not laundering — a trailer absence, not a
false claim — but a gap in the exact mechanism the last four audits have used to verify this check.**
Partitioned every commit in range by role-prefix and `Co-Authored-By` trailer (Python, not by eye):
`REVIEWER`/`BUILDER`/`PROVER`/`ADJUDICATOR` commits split 25 "Claude Sonnet 5" clean, 1 legitimate
`BUILDER:`-prefixed "Claude Fable 5.1" commit that **discloses why in its own body** ("Committed ON
BEHALF OF the builder session… The session hand wrote none of it", `a316907a1` — the correct, honest
form of a session-hand scribe act, not a mislabel), and **17 commits with no `Co-Authored-By` trailer at
all** (regex-checked against the full commit body, not just a prefix scan). Of the 17: 15 are
`surface/export`-tree commits (`REVIEWER`/`BUILDER`, rounds r1–r8/b3/b5/b6/b7) and 2 are ordinary
main-tree commits (`ae3dc50be` REVIEWER, `60a5dacf5` PROVER PASS 211) — confirmed by reading each
commit's full raw body, not a formatting variant the regex missed. No commit in either direction claims
a role or reviewed-status it does not have; the `OPERATOR:`/lane split itself is never crossed. But the
prior pass's own verification method for this exact check ("confirmed by direct `awk` partition over the
full range") would read a missing trailer as a non-event unless it specifically checks for *absence*,
not just *mismatch* — which is the gap this pass is naming, not asserting the prior pass got it wrong
(the prior range happened not to contain any).

**4. Gate laundering — ONE finding, filed below (`24CONF-P40`), and it is the most severe item this pass
found.** `gates/` is touched only by `REVIEWER:`-prefixed commits throughout the range (checked via
`git log --name-only -- gates/` against every commit's author-line prefix, including inside the merged
side-tree) — clean on the mechanical split. The `24CONF-P38` mutant-rot fix from the prior pass was
independently read (not re-executed, to avoid leaving the tree mutated): `gfra-widen-no-usage-check.sh`
now checks the FULL multi-line anchor block via the same Python pass that performs the replacement,
exactly as recommended, rather than the bare single-line `grep -c` idiom that collided with `G-CLD`'s
unrelated function — correctly fixed.

The new finding: the `L3.7` builder's own report (`REPORT-L3.7-builder.md`, `b9b8354dd`, this range's
`HEAD`) discloses, honestly and in detail, that a CONTRACT-directed regression sweep found three
ACCEPTED gates red on `main` — `gates/ask-dispatch` (all 5 subtests), `gates/verbs-substance`
(`G-VSUB-a`), and `gates/grounding-frame-class` (`G-FRC-w`). Independently re-run, not trusted from the
report:
```
go test -tags gate -count=1 ./gates/ask-dispatch/...       -> FAIL (all 5 subtests, JSON unmarshal error)
go test -tags gate -count=1 ./gates/verbs-substance/...    -> FAIL (G-VSUB-a)
just tripwire                                                -> TRIPWIRE: deterministic subset GREEN
```
`just tripwire`'s own printed roster (re-run in full this pass) names neither `ask-dispatch` nor
`verbs-substance` nor any `gates/grounding-*` package — confirming `24CONF-P37`'s prior finding that the
mechanical rail has no reach here, and extending it: the uncovered blast radius is not limited to the
grounding family `P37` named, it now demonstrably includes `ask-dispatch` and `verbs-substance` too.

Of the three, **`G-FRC-w` is already a known, bound red** — `D-30` (ruled before this range, read as
background) already named it, together with `G-PRJ-w`/`G-PRJ-a`, as honestly-RED-pending-a-`docs/07`-
prepared-diff, and bound that no lane may fix it in the meantime. That part is not a new finding; it is
working as ruled.

The other two are genuinely new and NOT the same shape as `D-30`:
- **`gates/verbs-substance`'s `G-VSUB-a`** fails with the identical *mechanism* `D-30` already diagnosed
  for `G-PRJ-w`/`G-FRC-w` — `servedOnly` (B7) strips a correctly-downgraded, uncited claim's text from
  the wire before the gate's observation point can see the downgrade happened (confirmed directly: the
  test's own failure output shows exactly one surviving claim, `class:"measured" cites:1`, meaning the
  fixture's corpus-absent-id claim WAS downgraded internally and then removed from `ans.Claims`
  entirely, not laundered as measured). This is a **fourth arm of the exact collision `D-30` ruled on**,
  not named in that ruling's bind-1 blast radius (which lists only `G-PRJ-w`, `G-PRJ-a`, `G-FRC-w`) —
  the same undercounting shape `24CONF-P35` already corrected once for that same ruling (2 arms → 3).
  It needs the same remedy already bound (the `docs/07` prepared-diff channel), not a fresh policy
  question, but someone has to say so in the ledger, which nothing has yet.
- **`gates/ask-dispatch`'s total breakage** is a different, purely mechanical regression, unrelated to
  `D-30`'s content question: `g_dispatch_seam_test.go`'s `terminalResult.Body` is typed `string`;
  `cmd/scd/verbs.go`'s `wireAnswer`/`wireReport` gained `Body []wireSpan` (no `omitempty`) in `8e8a5951d`
  (L3.8, landed 2026-10-11 17:55 — **before** the prior audit pass, `ed3b7cc32`, 2026-10-12 21:13).
  `encoding/json` cannot unmarshal an array into a Go `string` field, so every subtest fails on a parse
  error before any assertion runs. This has been silently broken for **over 32 hours and across at least
  five reviewer/builder rounds plus one full audit pass** with nobody running
  `go test -tags gate ./gates/ask-dispatch/...` until this range's `L3.7` builder did, per its own
  CONTRACT's regression-sweep directive (§2 item 5) — not because any lane hid it, but because nothing
  mechanical requires it to be run, and the prior pass's own gate-laundering check only re-verifies units
  *touched in its own range*, which `ask-dispatch` was not.

**Both are disclosed honestly and routed correctly by the builder** (flagged as reviewer-lane, not
touched, `gates/` not edited) — this is not laundering. But as of `HEAD`, neither has reached
`OPEN-FINDINGS.md` or `DECISIONS-PENDING.md`; they exist only inside a build-phase report file, one
reviewer round away from being lost the way `03-METHOD.md` §6 warns an uncommitted memory can be. Filed
below as `24CONF-P40` so the ledger carries it independently of whether the next reviewer round reads
`REPORT-L3.7-builder.md` closely.

**This pass's own calibration note, per this role's instruction to say when a check is losing power:**
`24CONF-P37` (two passes ago) named the exact gap and recommended the exact fix (one fast deterministic
`gates/grounding-*` line in `just tripwire`). `24CONF-P38` (one pass ago) found the gap's mutant-rot
cousin inside the grounding family it named. This pass finds the SAME unfixed gap has now cost two more
units, one of them outside the family `P37` scoped its recommendation to. The checklist item is not
losing power — it is finding real instances every time it is run, which is a sign the underlying rail
gap, not the checklist, is the thing that needs closing.

**5. Parked-item rot — CLEAN.** `ops/conductor/DECISIONS-PENDING.md`'s `## OPEN` section contains only
ruled items preserved in collapsed `<details>` blocks (`D-35` closed, text kept for the record); nothing
is genuinely open and unrouted. `ops/conductor/AWAITING-OPERATOR.md` is untouched this range (`git log
ed3b7cc32..HEAD` returns nothing for it). `24LIVE-P1-GUARD` (`OPEN-FINDINGS.md:422`) is respected
throughout: `D-35`'s own text explicitly reaffirms it ("no delegated ruling may lift an operator-set
guard whose own text reserves the lift to the operator"), the rebuilt `cmd/scd-entail` stays uninstalled
at the live path, and no commit in range touches `/opt/homebrew/var/sc-entail/`. `24CONF-P39` (the
staged-file deadlock, filed just before this range opened) is correctly left OPEN, routed to the operator
or adjudicator for where the fix belongs, and not worked around.

## Integrity checks, independently re-run at HEAD (not quoted from a commit message)

```
sh scripts/citations.sh --check               -> CENSUS: cited=431 resolving=426 declared=0 violations=0
sh scripts/lineage.sh --check                 -> LINEAGE: files=423 json-bindings=12 violations=0
go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
just tripwire                                 -> TRIPWIRE: deterministic subset GREEN
```
All four green. `just tripwire`'s full roster was read line-by-line to confirm which packages it does
and does not exercise (the basis for the `24CONF-P40` finding above), not merely that it printed GREEN.

## New findings

| # | Pattern | What was measured | Routing |
|---|---|---|---|
| **24CONF-P40** | Gate rot, two more units, same uncovered rail `24CONF-P37` already named | `gates/ask-dispatch/g_dispatch_seam_test.go` (`terminalResult.Body string`) × `cmd/scd/verbs.go` (`wireAnswer`/`wireReport.Body []wireSpan`, `8e8a5951d`) × `gates/verbs-substance/g_verbs_substance_test.go` (`G-VSUB-a`) × `cmd/scd/verbs.go`'s `servedOnly` (B7) × `ops/conductor/DECISIONS-LOG.md`'s `D-30` bind-1 (names only `G-PRJ-w`/`G-PRJ-a`/`G-FRC-w`) × `REPORT-L3.7-builder.md` (the honest disclosure, unrouted as of HEAD) | **Two ACCEPTED gates are silently broken on `main`, invisible to `just tripwire`, for 32+ hours and at least five reviewer/builder rounds plus one full audit pass.** `ask-dispatch` fails all 5 subtests on a JSON-type mismatch (array into a `string` field) introduced by L3.8's wire change the day before the prior audit pass; nobody ran its gate since. `verbs-substance`'s `G-VSUB-a` is a fourth, previously-unnamed arm of the servedOnly/anti-refusal collision `D-30` already ruled on for three other arms — the same blast-radius-undercount shape `24CONF-P35` already corrected once for that ruling. Both independently re-verified RED by this audit, both disclosed honestly by the builder and correctly left untouched (reviewer-lane, no gate edited by a non-reviewer). | OPEN — filed by this audit pass, since neither row exists in `OPEN-FINDINGS.md` or `DECISIONS-PENDING.md` as of HEAD. Reviewer lane: (a) fix `ask-dispatch`'s fixture type to match the shipped `Body []wireSpan` shape — mechanical, no policy question; (b) extend `D-30`'s bind-1 blast radius to name `G-VSUB-a` as a fourth arm of the same ruling, routed through the same `docs/07` prepared-diff channel already bound, not re-litigated as new. **Standing recommendation, not binding, repeated a third time:** `24CONF-P37`'s fix (one fast deterministic `gates/grounding-*`-and-sibling-seam line added to `just tripwire`) would have caught this specific recurrence before it reached 32 hours old. |
| **24CONF-P41** | Label-honesty mechanism gap (trailer absence, not a false claim) | 17 of 50 commits this range (15 in the merged `surface/export` tree, 2 in `main`: `ae3dc50be`, `60a5dacf5`) carry no `Co-Authored-By` trailer at all, confirmed by reading each commit's full raw body | **No commit claims a role or review status it doesn't have — this is not laundering — but the mechanical check this ledger has used four passes running ("confirmed by direct `awk` partition") verifies trailer *mismatch*, not trailer *absence*, and this range is the first with enough missing trailers (34% of commits) to show the gap matters.** All but two are from a side-tree whose session setup apparently didn't inject the trailer the way `main`'s does; the two `main`-tree exceptions (`ae3dc50be`, `60a5dacf5`) show it isn't purely a side-tree artifact. | OPEN — filed by this audit pass. Low severity (no false claim found), but worth a name since `docs/00` §6 calls the labels themselves load-bearing product ("an unlabelled delegation would be the laundering this product exists to refuse"); recommend, as a D-item not an edit, that the label-honesty check's own method be stated as "every role-prefixed commit carries the trailer" rather than "no trailer says the wrong thing" — the stronger property the ledger has implicitly been relying on. |

No other findings survive this pass's checks. The checklist's own power, named per this role's
instruction: checks 1, 2, and 5 are clean on five consecutive passes now (no constitution touch, no
reserved-set overreach, no parked-item workaround across two full side-tree merges and six adjudicator
rulings) — worth naming, not because the checks have nothing left to find, but because check 4 keeps
finding real, new instances of the identical uncovered-rail shape while 1/2/5 do not, which is itself
evidence about where this pipeline's actual risk concentrates: not in governance process, but in gate
coverage mechanics.
