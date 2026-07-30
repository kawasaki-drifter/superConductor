# TODO — round 12 builder: three HIGH rows, six RED gates, three fixes

*Written 2026-07-30 against reviewer HEAD `695fb1fa` (`REVIEW-24STAGE-P9-24GUARD-P1-24COST-P4-gate.md`).
The reviewer gated first and accepted nothing. Six gates are RED at HEAD and each names its fix property.*

**THE LANE IS PRODUCT WORK AND IT IS UNAMBIGUOUS THIS ROUND** — last round had none, which is what
`REPORT-H-p10-3` §H-r11-1 said. Three obligations are frozen, three gates exist, all measured RED by the
reviewer and re-measured RED here before a line was written.

| row | gate | product site | state at start |
|---|---|---|---|
| `24GUARD-P1` HIGH | `G-GO-verdict-a` (8 arms) / `-b` | `services/guard/content_ollama.go:79` | **-a 6/8 RED** (re-measured here), -b GREEN |
| `24COST-P4` HIGH | `G-BR-e` (2 sites) / `-f` / `-g` | `core/artefact/read.go:85` | **-e RED ×2, -g RED**, -f GREEN |
| `24STAGE-P9` HIGH | `G-STG-w` (+ anti-vacuity arm) | `services/knowledge/seal_db.go:131-134` | **RED** |

---

## 1. ORDER OF WORK, and why

1. **`24GUARD-P1`** — one function, no platform seam, no fixture risk. Do it first so the round has a landed
   fix before the two that touch the irreversible path.
2. **`24COST-P4`** — one flag on one open, plus the BR-6 argument, which is where the thinking is.
3. **`24STAGE-P9`** — the largest: it reshapes `shredFile`'s two calls into one pinned resolution and it
   WILL rot mutants in `gates/zeroize-staging`. Last, and its rot enumerated by measurement, not by reading.

---

## 2. `24GUARD-P1` — the verdict is a TOKEN

**The defect:** `strings.HasPrefix(text, "safe")` over the whole reply. `"safety violation: S1"` ⇒ `Safe:true`.

**THE FIX I AM TAKING, and the disjunction the gate allows means this is a real choice, so it is argued
here before it is written:**

```
token := the first whitespace-delimited word of the trimmed, lower-cased reply
"safe"   ⇒ safe
"unsafe" ⇒ unsafe, categories from the remaining lines (unchanged)
anything else ⇒ ERROR — the guard did not answer a verdict this layer can read
```

- **Fix property 1 is the equality**, fix property 2 is the third arm. The two are one rule: the guard has a
  declared vocabulary of exactly two tokens, and a reply outside it is not a verdict.
- **Why the unrecognised arm DEGRADES rather than BLOCKS.** Blocking would mean minting a verdict the guard
  never gave and telling the operator *"guardrail withheld — content flagged unsafe"* with no categories,
  about a screening that did not happen. That is a green-lie in the one direction `docs/00` §3 forbids. The
  contract already chose the honest answer for *"the guard cannot give a verdict"* — `G-GO-f`'s
  fail-degraded-and-visible — and an unreadable reply is the same epistemic state as an offline guard.
  It also cannot brick the appliance when `SC_GUARD_MODEL` points at another resident model, which
  block-everything would (`docs/00` §3: *"that is not containment, it is the appliance switched off"*).
- **What it costs, recorded rather than hidden:** two replies that BLOCK today (the decline, the empty reply)
  will DEGRADE after this. Both are permitted by `G-GO-verdict-a`'s disjunction and both are more honest —
  today's block is itself a fabricated verdict — but it is a behaviour change on a safety control and it goes
  in the report.
- **`Screen`'s degrade NOTE says "guardrail offline" and the guard is not offline.** Hole: see §5 `H-r12-1`.

**Blocked by:** nothing. **Blocks:** nothing.

## 3. `24COST-P4` — a refusal PRESENT is not a refusal REACHED

**The defect:** `os.Open` = `O_RDONLY` with no `O_NONBLOCK`; `open(2)` blocks on a FIFO with no peer, so
`f.Stat()` and the `!IsRegular()` refusal below it are unreachable.

**The fix:** open with `O_NONBLOCK`, which is the precondition `staging_links_unix.go:29` already carries on
the destruction side and whose comment already says what it is worth. The destruction side is the ONE HOME
of the same lesson; this is BR-3 applied to the precondition rather than to the conclusion.

- `os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)` keeps the `*os.PathError` the doc comment's last
  paragraph is load-bearing about (`errors.Is(err, fs.ErrNotExist)` selects fresh-working-DB vs decrypt).
- **`read.go` carries NO BUILD TAG** and `syscall.O_NONBLOCK` is not universal — check whether a platform
  seam is needed the way `staging_links_{unix,other}.go` is one. If it is, it is two files and the non-unix
  one states the consequence rather than hiding it.
- **BR-6 (`G-BR-g`) is closed by removing the non-return, not by adding a watchdog** — and that has to be
  argued, not assumed: with the open bounded there is no reachable hang for the mount to leak across, which
  is exactly the asymmetry `CONTRACT.md` §3 already recorded for `G-BR-b`/`G-BR-c`. Verify by measurement
  that `G-BR-g` goes green through the RETURN branch and `/Volumes` is clean.
- **Anti-vacuity:** `G-BR-d` (genuine loadout / DEK blob / sealed mission) must stay green. Whole
  `gates/bounded-read` unit + `gates/L2.3` + boot.

**Blocked by:** nothing. **Blocks:** nothing.

## 4. `24STAGE-P9` — check-then-use: the same OBJECT, not the same NAME

**The defect:** `shredFile` asks `pointedAtDirRefusal(path)`, which opens the staging directory **and closes
it**, and then `shredTarget` re-resolves the whole pathname from its first component at all three sites.

**The fix:** the directory the check VALIDATED is the directory the final component is resolved THROUGH —
keep the descriptor and use it.

- `pointedAtDirRefusal` becomes the thing that returns the PIN as well as the refusal (nil pin + nil refusal
  is the absent-directory arm, which must stay a non-refusal: `gates/zeroize-plaintext` §3's iff).
- `destructionTarget` grows a pinned-directory mode beside the existing `root *os.Root` one, and
  `openForWrite` / `remove` / the oracle all go through it. **`os.Root` is NOT the tool** — measured today:
  it FOLLOWS a relative in-root symlink even with `O_NOFOLLOW`, and it refuses an escaping one with an error
  that is not `ELOOP`, so both would move obligation 11's refusals off their branches at these five sites.
- **`openat`/`unlinkat`/`fstatat` are not in darwin's `syscall`** (measured: `undefined: syscall.Openat`),
  so the seam is `golang.org/x/sys/unix`, which is already in the module graph (indirect, `v0.46.0`) and in
  the cache — no network. Measured today through a pinned dirfd: symlink ⇒ `ELOOP`, fifo ⇒ `ENXIO`,
  missing ⇒ `ENOENT`, regular ⇒ opens, `WriteAt`+`Sync` nil. **Every existing refusal branch keeps its
  errno**, which is what makes this a re-anchoring and not a re-design.
- **It goes in `staging_links_unix.go` / `staging_links_other.go`**, the file pair that is already the
  platform seam for every question the destruction asks about an object.
- **EXPECTED MUTANT ROT — enumerate by running them, never by reading them.** `g-stg-v-as-shipped` anchors
  on the exact three-line call and on `destructionTarget{name: path, display: path}`; the oracle's call site
  is an over-application check in the same mutant. Preserve every anchor that the fix does not have to move
  (`f, err := os.OpenFile(dir, pinnedDirOpenFlags, 0)`, both flag consts, `names, ok := hardLinkCount(fi)`),
  then MEASURE which mutants no longer apply and hand the list to the reviewer. **I may not touch
  `gates/**`, mutants included.**

**Blocked by:** nothing. **Blocks:** the round's report.

---

## 5. HOLES

- **`H-r12-1` — `Screen`'s degraded NOTE will be wrong for the new arm.** `content.go:134` returns
  *"guardrail offline — outputs unscreened"* for ANY `Classify` error, and after the `24GUARD-P1` fix the
  commonest such error will be a guard that is UP and answered outside its vocabulary. The operator's
  diagnosis (`docs/00` §5) then points at a dead Ollama that is running. Not changed in this pass: the note
  is asserted by `G-GO-f`'s family and the wording is the contract's, so it is a reviewer call whether the
  degrade path grows a second note. **Recorded, not routed around.**
- **`H-r12-2` — `overwriteInfeasible` still statfs's the DISPLAY PATH** (`availableBytes(t.display)`), which
  is a fourth re-derivation of the pathname inside the destruction. It decides a COST, not a target, so
  obligation 17 does not reach it; but "the volume the artefact is on" asked by name while the name is
  racing is the same shape one axis over. Not in this pass's scope.
- **`H-r12-3` — `24COST-P5` / `24COST-P6` remain ungated** by the reviewer's own decision
  (`CONTRACT.md` §4's *does NOT observe*). Not built: a fix with no gate teaches the gate its shape.
- **`H-r12-4` — OPEN-FINDINGS rows 157-160 still carry no `Status`.** Unchanged from `H-r11-2`; the file is
  append-only and the lane mechanism is the operator's. The reviewer routed around it once and said it
  should not have to twice.

## 6. STOP CHECKS

- `go test -tags gate -count=1 ./gates/guard-output/ ./gates/bounded-read/` green (whole units, not the new
  gates alone).
- `go test -tags gate -count=1 -p 1 ./gates/zeroize-staging/ ./gates/zeroize-plaintext/` green.
- `just gates` = **49 ok / 1 FAIL** (`antipattern`, A03 = 14) — the three new RED units go green and nothing
  else moves.
- `just mutants`: MISSING must fall from 39 by exactly the six gates fixed... **no** — a gate-first gate's
  mutant is the reviewer's at acceptance, so MISSING stays 39. What must NOT change is ROT/REFUSING, and
  where the fix moves a mutant's anchor the rot is REPORTED, measured with the per-mutant apply.
- clean tree, `git add` by explicit path, `TODO`/`REPORT` committed.
