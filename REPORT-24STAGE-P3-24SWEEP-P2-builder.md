# REPORT — `24STAGE-P3` (HIGH) and `24SWEEP-P2` (HIGH) built

**Builder pass, 2026-07-29. Base `d77b35e` → `64264a3`.** Both rows were handed over by
`REVIEW-24STAGE-accept.md` §8, gated RED with their anti-vacuity controls already green. Everything below
was RUN on this box; nothing here is inferred.

**Headline: five gates went RED→green, and FIVE REVIEWER MUTANTS ROTTED against the fix. I did not touch
them.** §4 diagnoses each precisely. They rotted **loudly** — every one exited 1 with an explicit
`FAILED TO APPLY` — which is the first time that gap has announced itself, and §4 says why.

---

## 1. What I built

### `24STAGE-P3` — `services/knowledge/staging_shred.go` (commit `6f974ce`)

`CONTRACT.md` §6's four frozen obligations. **The traversal stays SHARED and becomes CORRECT** —
`scanStagingDir` returns entries split by KIND (`plaintext` / `prunable` / `refusals` / `unknown`) instead
of a flat list, and the mode test is `info.Mode().IsRegular()`, not `!info.IsDir()`. That one word is the
finding. My argument for keeping one traversal rather than splitting it is in §5(a); it is a disagreement
with §6's framing, not with its obligations.

| obligation | what closes it |
|---|---|
| 1 · classify entries | `IsRegular` for plaintext; symlink → `classifyLink`; fifo/socket/device → refused, never opened. |
| 2 · a vanished LINK is not a vanished corpus | `resolveStagingRoot` never treats the configured path as an artefact, so there is nothing for the destruction to unlink out from under the observation. **Structural, not careful.** |
| 3 · bounded by `dir` | only REGULAR files reach `shredFile` — `shredFile` opens `O_WRONLY` and `open(2)` follows a link, which is how 83 bytes of the operator's notes got overwritten. Link entries are removed with `os.Remove`, which does not follow. |
| 4 · unsweepable path = REFUSAL, never a silent deletion | a root that resolves to a non-directory, or cannot be resolved, is an error naming the path; nothing removes it. |

**The decision I made, and it is contestable (§5(b)):** resolve the ROOT, refuse an INNER link that leaves
the bound. Obligation 4 allows either resolve or refuse; `G-STG-i` case 2 requires the abandoned corpus
behind a symlinked path to be destroyed if the daemon comes up, so resolving is what makes both cases pass
without bricking a legitimate configuration.

**GOTCHA, measured not assumed:** macOS `/var` → `/private/var` and `t.TempDir()` returns `/var/folders/…`,
so the bound is `EvalSymlinks`-resolved **even for an ordinary directory**. An unresolved bound reads every
inner link as escaping and the destruction refuses to do its job.

**A hang removed, and it is obligation 1's literal text rather than something I invented.** MEASURED:
`shredFile` on a named pipe with no reader **blocked >4s and would block forever** —
`os.OpenFile(p, O_WRONLY, 0)` waits for a reader. The pre-fix traversal handed it every non-directory entry,
so the product's one irreversible act had an unbounded hang on it with no timeout anywhere on the path.
Nothing gates this → `H-p3-2`.

### `24SWEEP-P2` — `services/knowledge/scratch_sweep_darwin.go` (commit `64264a3`)

The two defects the reviewer insists are separate — the VERB and the ENUMERATION — are both closed.

- **ENUMERATION:** `ramBackedDevices()` parses `hdiutil info` for images backed by `ram://`. The old
  `filepath.Glob("/Volumes/sc-*")` globbed MOUNT POINTS, and `diskutil unmount force` is what manufactures
  the attached-but-unmounted state, so the old sweep was a ratchet producing exactly what it could not see.
- **VERB:** `hdiutil detach -force <dev>`. `-force` unmounts on the way, so ONE verb serves the mounted and
  the unmounted class — which is the point of enumerating the layer the release verb acts on.
- **BOUNDED (`G-L23u`):** released only when RAM-backed **AND** carrying an `sc-` volume name read off the
  DEVICE via `diskutil info`, without mounting. A device whose ownership cannot be established is left
  attached and reported. `ram://` is load-bearing here: `diskutil info` says `Virtual: Yes` for every disk
  image including a mounted DMG, so filtering on "virtual" would put an operator's image named `sc-…` inside
  the blast radius.

**MEASURED — the `ram://` census went `375` → `0`.** Four prover passes watched it climb 345 → 363 → 372 →
375; the fix discharged the entire backlog on its first run. That is the accumulated finding being
released, not a side effect I chose, and it is why the first sweep on a dirty box costs ~40s (374 ×
`diskutil info` at ~0.086s + 374 detaches at ~0.02s) and ~0.2s thereafter.

**GOTCHA:** plain `diskutil list` is one cheap call for the whole box and **TRUNCATES** volume names
(`sc-uat-mission-f187...`). It passes a prefix test and is useless for telling an operator what was
released, so it is not used. `diskutil info <dev>` gives the full name.

**The discard `G-L23t` names, wired.** `sealed_open.go`'s sweep carried the comment *"caller's logger wires
here"* and nothing wired it. `cmd/scd/main.go` now sweeps and LOGS at the boot seam that already has a
logger — **no new exported API**, so no new `A03` row. The pre-mount call stays, because it enforces the
invariant at the only moment that matters. Proven to fire rather than assumed:

```
$ # plant an attached-but-UNMOUNTED sc- orphan, then boot the real scd
scd: boot sweep released 1 orphaned mission scratch device(s) from a crashed predecessor:
     [/dev/disk10 (sc-bootlog-probe)]
```

---

## 2. The gates' state — every command RUN

```
$ go test -tags gate ./gates/zeroize-staging/ -count=1 -v
  9/9 PASS, NO SKIPS.  G-STG-g, G-STG-h, G-STG-i were RED at d77b35e; a..f stayed green.
  (G-STG-g and G-STG-h t.Skipf on a filesystem without symlinks — verified they did NOT skip.)

$ go test -tags gate ./gates/L2.3/ -count=1 -v
  22/22 PASS, NO SKIPS.  G-L23t RED -> green (24SWEEP-P2); G-L23q RED -> green (24SWEEP-P1, was
  pre-existing RED and live); G-L23u/g/r/s green throughout.
  G-L23t's fixture logged "Recoverability before the sweep: YES — the canary came back verbatim off the
  remounted device, without privilege", so its pass is not vacuous.

$ just gates          -> 50 ok, 1 FAIL: gates/antipattern only (A03)
$ A03 count            -> 14, UNCHANGED and itemised — the committed governance-precedes-consumer ledger.
                          My change adds no exported symbol.
$ just tripwire        -> EXIT 0, deterministic subset GREEN, every line printed its own OBSERVED count
$ just mutants         -> RED, 40 uncovered: 1·5·12·1·2·9·4·3·3 — EXACTLY the reviewer's §3(c) tally.
                          My five newly-green gates are uncovered BY DESIGN until the mutant pass.
$ go build ./... ; go vet ./...   -> clean
$ go test ./...                    -> all pass
$ golangci-lint (just lint)        -> 11 issues, NONE in a file I touched.
                          VERIFIED against a worktree at d77b35e: the baseline was ALREADY 11.
                          (The "baseline 10" note in my memory is STALE — corrected here, measured.)
$ gofmt -l                         -> services/knowledge/sealed_open.go, drift PRE-EXISTING at HEAD in a
                          struct field alignment far from my edit. H-stg-8: left alone.
$ /v1/status (real boot, real token) -> {"status":"exercised"}
$ hdiutil info | grep -c 'ram://'    -> 0   (was 375)
```

**Controls a fix must not red:** `zeroize-plaintext` `ok`, `zeroize-shred` `ok`, `provision-reopen` `ok`.

---

## 3. Proving my own fix bites, rather than trusting its green

`REVIEW-24STAGE-accept.md` credited *"disbelieving `G-STG-e`'s green"* last round, so the same discipline
here. Five properties the gates do NOT observe were measured directly, and they are kept as
`services/knowledge/staging_shred_entrytype_test.go` — **my own tests, which do not count as a gate**:

| probe | result |
|---|---|
| inner link INTO the dir | pruned; `ShredStagingDir`=nil, `Gone`=(true,nil) — **the zeroize can still complete** |
| inner link OUT of the dir | refused and named; operator's file **byte-identical**; the neighbour artefact still destroyed; `Gone`=(false,err) |
| a fifo | refused **without opening it**; pre-fix the same input blocked >4s and forever |
| root resolves to a regular file | configuration refusal; **the operator's path intact** |
| dangling root symlink | `nil`, nothing there, **the link itself not removed** |

I also checked the two gates' independence rather than assuming the fix was one thing: `G-STG-g` alone
accepts a pure REFUSAL of a symlinked root (in-contract), so it is **`G-STG-i` case 2 that forces
resolution**. The pair is complementary and neither is redundant.

---

## 4. FIVE REVIEWER MUTANTS ROTTED — diagnosed, not touched

**This is the highest-value thing in this report.** The reviewer wrote in §2: *"Nothing re-runs a unit's
mutant pass when the product moves underneath it… That is not a mechanism, it is a favour."* So I re-ran
every mutant pass anchored in a file I edited. `grep -rln` over `gates/*/mutants/` for
`staging_shred|scratch_sweep_darwin|stagingArtefacts|SweepOrphanedScratch|sealed_open.go|cmd/scd/main.go`
gave the risk set; all of it was executed.

**Clean (no rot):** `zeroize-plaintext` 13/13 RED · `provision-reopen` 7/7 RED (including the re-anchored
`g-reopen-d`, `--apply-live`, real sealed boot) · `wire` 6/6 · `verbs` 3/3 · `worthalook` 3/3 · `L5` 5/5.

### (a) `gates/zeroize-staging` — 3 of 8 rotted

```
mutant g-stg-a: the traversal's append not found — the mutant has ROTTED against the source it targets
mutant g-stg-b: marker not present after mutation
mutant g-stg-d: the traversal's append not found in services/knowledge/staging_shred.go — ROTTED
  (g-stg-b2, g-stg-c, g-stg-c2, g-stg-e, g-stg-f: RED, GREEN before the mutation)
```

| mutant | anchor it looks for | where that went |
|---|---|---|
| `g-stg-a` | `'\t\tfound = append(found, p)'` | the traversal is `scanStagingDir` and the line is now `sc.plaintext = append(sc.plaintext, p)` inside a `switch` on the entry's mode. |
| `g-stg-b` | the 5-line block `for _, p := range artefacts { if err := shredFile(p); … } }` | `for _, p := range sc.plaintext {`. The loop body is otherwise identical, so **only the range expression moved.** |
| `g-stg-d` | **site 1** `'\t\tfound = append(found, p)'`; **site 2** `serr := ShredCorpusFile(plaintextCorpusPath)` | site 1 as `g-stg-a`. **Site 2 is INTACT** — I did not touch the reopen's defer. Only one of its two sites rotted, and the script exits on the first. |

All three are the *same* anchor class: the flat `found` slice that the classification replaced. **The
mutations they encode are all still meaningful defects against the new code** — a name list instead of the
directory, a discarded per-artefact error, and 24STAGE-P1-as-it-shipped are each still writable, and each
would still be caught. Nothing about the fix made them untestable; their anchors moved.

### (b) `gates/L2.3` — 2 of 12 rotted, and this one is a NEW CLASS

```
  g-l23r-detach-downgraded-to-unmount.sh: FAILED TO APPLY
  g-l23s-detach-downgraded-to-unmount.sh: FAILED TO APPLY
```

**Their mutation applies perfectly.** It targets `ramscratch_darwin.go`, which I never touched. What fails
is their final **over-application guard**, identical in both:

```sh
# The SWEEP is a different site and a different gate (G-L23q). Untouched.
if ! grep -qF 'exec.Command("diskutil", "unmount", "force", vol)' services/knowledge/scratch_sweep_darwin.go; then
    echo "over-applied — the sweep (G-L23q's subject) was disturbed." >&2
```

**That guard asserts the sweep still contains the defect `G-L23q` exists to remove.** It is the literal
`24SWEEP-P1` bug, load-bearing as a *precondition of an unrelated mutant*. So the moment `24SWEEP-P1` is
fixed — the thing the reviewer gated and handed to me as live builder work — both mutants report
`over-applied — the sweep was disturbed`, which is **a false statement**: nothing over-applied, and the
report names the wrong cause.

**The class, stated generally, because I think it generalises past these two scripts:** a mutant's
anti-over-application guard must be anchored on something INVARIANT. Anchoring it on a **defect that a live
OPEN row is scheduled to remove** guarantees the mutant rots the moment its own project succeeds. The guard
was written to be careful — it is the "guard over-application POSITIONALLY" discipline from the 24SEAL
round — and carefulness pointed at the wrong referent. The honest anchor is *"the sweep still releases
devices by some verb"*, or a check on `ramscratch_darwin.go` alone, which is the file the mutation actually
edits.

### (c) The rot was LOUD, and that is new

Every one of the five exited **1** with an explicit `FAILED TO APPLY … That is a bug in the mutant (it
misread the source), not in the code`, and `--apply-all` reported `MUTANT PASS FAILED`. Contrast
`g-reopen-d` last round: **exit 0 in both directions, silent.**

The difference is mechanical and writable: these five carry an **anchor pre-check** (`grep -qF` before the
`perl`) and a **marker post-check** (`grep -qF 'MUTANT …'` after). `g-reopen-d` rotted silently because it
DELETED a call, and the absence of a deletion looks exactly like a successful one. **So the reviewer's
proposed mechanical fix — `just mutants` running `--apply-all` rather than only `--verify-coverage` — would
have caught all five of these today, and would still not have caught `g-reopen-d`.** A deletion mutant needs
its own post-check that the deleted thing is *gone*, which is the shape `g-stg-a`'s `grep -qxF` leftover
guard already has. That is a reviewer conclusion and I am handing it back rather than acting on it.

---

## 5. What I think is wrong in the frozen documents, with the argument

**(a) `gates/zeroize-staging/CONTRACT.md` §6 blames the SHARING; I think it should blame the
CLASSIFICATION.** §6 says the shared traversal *"is exactly what makes the two agree on a WRONG answer"* and
that the property was *"bought at the exact price of the independence §3 demands."* The obligations that
follow are right and I built to all four. But the diagnosis, taken literally, prescribes duplicating the
walk — and two subtly different traversals is a worse defect in the same family, because then an artefact
really can be shredded but not looked for. **Two observers agreeing is only a defect when they agree about
a class they BOTH misclassify.** The independence that matters is temporal — `Gone` re-reads the filesystem
AFTER `Destroy`, so it can still disagree about anything the destruction failed to do — not structural. I
kept one traversal and made the classification correct; `G-STG-g`'s independence half passes. **If the
reviewer intended structural duplication, this is a disagreement to settle, and the gates as written do not
distinguish the two readings.**

**(b) `G-STG-h` does not observe what happens to the LINK, so both my choice and its opposite pass.** It
asserts the outside file is byte-identical and that the neighbour is destroyed-or-named. It says nothing
about whether the link entry survives, or whether the refusal is required at all. I chose **refuse**:
if the ingestion program wrote the corpus THROUGH that link, mission plaintext is on durable storage where
the zeroize cannot reach, and answering `nil` is `24STAGE-P1` verbatim. The opposite choice — remove the
link, report clean — is defensible if the product owns the directory exclusively, **which is precisely the
reviewer's carried HOLE FOR DAVE.** So this gate's silence is coupled to an unresolved operator question,
and the cost of my choice is `H-p3-1`.

**(c) `G-L23t`'s naming assertion uses `strings.Contains(d, devNode)`.** `/dev/disk38` is a substring of
`/dev/disk385`. The same file's own `deviceAttached` helper matches on the FIRST FIELD exactly and says so
in a comment — *"so /dev/disk37 cannot be mistaken for /dev/disk372"* — and then the `named` check three
functions down does not. It can only produce a false PASS of a soft `t.Errorf`, so it is minor, but it is
the same mistake the file was written to avoid.

**(d) `CONTRACT.md` §6 cites `staging_shred.go:29-32`.** Those line numbers are stale after this commit.
Flagged, not edited — the change log is the exam's provenance.

---

## 6. `## HOLES`

- **`H-p3-1` — an out-of-bound inner symlink makes the zeroize UNCOMPLETABLE until the operator removes
  it.** `ShredStagingDir` refuses, `Gone` returns `(false, err)`, so `/v1/operator/zeroize` answers 500
  naming the path. I believe this is right (fail-closed; the alternative is `{"zeroized":true}` over
  reachable mission plaintext) but it IS a trade and the contract does not make it. It is decided by the
  same unresolved question as §5(b): the `--provision-staging-dir` **exclusivity clause** that
  `REVIEW-24STAGE-accept.md` §7 carries as HOLE FOR DAVE. If the product owns the directory exclusively, an
  inner link out is a violation and refusing is unambiguously correct.
- **`H-p3-2` — nothing gates the fifo hang.** The classification removed an unbounded hang from the one
  irreversible act in the product, as a consequence of obligation 1 rather than because anything asked. If
  it is worth keeping it needs a gate, and I may not write one. My own probe is in
  `staging_shred_entrytype_test.go` and does not count.
- **`H-p3-3` — the sweep's ownership test is a NAME.** `sc-` prefix on a volume an operator can create by
  hand; nothing on a mission scratch is cryptographically ours. Structurally the same gap as the reviewer's
  own "product-written marker file" idea for the staging dir, one subsystem over — and the two probably want
  the same answer.
- **`H-p3-4` — the 375 leaked devices were the BOX's state, not the repo's.** Now 0. `G-L23s` is a delta so
  it neither passed because of them nor hid a leak behind them, but any future measurement of "the census"
  is starting from a different place than the four prover passes did.
- **`H-p3-5` — the pre-mount sweep's notes are still unreported between boot and provision.** `main.go` logs
  at the boot seam; `OpenSealed`'s call (which is the one that ENFORCES the invariant) still discards, because
  the `knowledge` package has no logger and does no logging anywhere. An orphan that becomes stuck AFTER boot
  and BEFORE provisioning is released-or-reported by nothing. Closing it properly needs new exported API
  (e.g. sweep notes on `SealedStore`) — **a shape decision the reviewer owns**, so I wired the boot seam,
  which needed none, and named the residual in the code rather than papering it over.
- **`H-p3-6` — five rotted mutants are OWED, and one is a class not an instance.** §4. `g-stg-a`, `g-stg-b`,
  `g-stg-d` (site 1) need re-anchoring onto `scanStagingDir`; `g-l23r`/`g-l23s` need their over-application
  guard moved off a defect that no longer exists. **The mutations all still encode real defects** — this is
  anchor rot, not obsolescence.
- **`H-p3-7` — `--apply-all` in `just mutants` would catch 5 of these 5 and still miss `g-reopen-d`.**
  §4(c). A deletion mutant needs a post-check that the deleted thing is gone; an anchor pre-check cannot
  see a deletion that already happened.
- **`H-p3-8` — 35 gates in the standing backlog still have no recorded mutant**, and 5 more are now
  coverable (`G-STG-g/h/i`, `G-L23t/u`) that were not before. Reviewer's, per §3(c) and §7.
- **`H-p3-9` — `24SWEEP-P1` and `24SWEEP-P2` are both closed by one commit, and I cannot mark either done.**
  `G-L23q` and `G-L23t` are both green and both un-mutated. The reviewer's mutant pass is what makes that
  sufficient.

---

## 7. State handed over

| | |
|---|---|
| `d77b35e` → `2dcd8b1` (TODO) → `6f974ce` (24STAGE-P3) → `64264a3` (24SWEEP-P2) | working tree clean |
| `go test -tags gate ./gates/zeroize-staging/` | **9/9 PASS, no skips** (g/h/i were RED) |
| `go test -tags gate ./gates/L2.3/` | **22/22 PASS, no skips** (q and t were RED) |
| `just gates` | 50 ok, **A03 only** — the expected ledger, count **14**, unchanged |
| `just tripwire` | **EXIT 0**, green |
| `just mutants` | RED, **40 uncovered** — unchanged, tally matches the reviewer's exactly |
| mutant re-runs | zeroize-plaintext 13/13 · provision-reopen 7/7 · wire 6/6 · verbs 3/3 · worthalook 3/3 · L5 5/5 · **zeroize-staging 5/8 (3 ROTTED)** · **L2.3 10/12 (2 ROTTED)** |
| `/v1/status` | `{"status":"exercised"}` |
| `hdiutil info \| grep -c 'ram://'` | **0** (handed over at 375) |
| lint | 11, **baseline was already 11 at `d77b35e`** (verified in a worktree) |
| untracked `drive-unmanned-*.log`, `memory/` | not mine, not touched |

**I cannot declare either row done.** Nine gates green plus five rotted mutants handed back is what this
pass produced; the reviewer's mutant pass over `G-STG-g/h/i` and `G-L23t/u` is what would make it
sufficient.
