# TODO — `24SEC-3` (builder, round 25)

*Unit: `gates/STORE` / **G-STOREn**, gated gate-first by the reviewer at `9d7cbff9`
(`REVIEW-24SEC-2-accept.md` §4). RED at HEAD — measured, not assumed, before a line was written.*

**Fix property (the reviewer's words, not mine):** *a named blob must be read from an OBJECT inside the
store's blob directory, not merely from a NAME that spells one* — containment must survive **resolution**,
not only **construction**.

---

## 0. Baseline, measured at HEAD before any edit

```
$ go test -tags gate -count=1 -run 'TestGStoreN' ./gates/STORE/
--- FAIL: TestGStoreN_ASymlinkedBlobIsNotReadThroughToOutsideTheRoot
  :147 Available("olmo3-symlinked-mismatched")==true
  :156 VerifyArtefact refusal DISCLOSED the canary's sha256 (…6045d06c…)
  :171 Available("olmo3-symlinked-matched")==true
  :174 VerifyArtefact("olmo3-symlinked-matched") returned NIL
```

All four effects reproduce. Four assertions red, one gate.

---

## 1. The two sites, and why they are two and not one

`blobPath` is the ONE HOME of the **derivation** and it is not the defect: the derived name is spotless.
The defect is that two *different acts* then resolve that name, and both follow a link:

| site | act | how it asks today | how it must ask |
|---|---|---|---|
| `Available:422` | presence oracle, per routing decision, **holds no descriptor** | `os.Stat` — follows | `os.Lstat` + the entry must BE a regular file |
| `verifyBlob:295` | the load-time act, **opens and streams** | `artefact.OpenRegular` → `os.OpenFile`, no `O_NOFOLLOW` | the open itself refuses the link |

**They must NOT be collapsed into one check.** An `lstat`-then-open in `verifyBlob` is check-then-use on a
NAME — `24STAGE-P6`/`-P9` and `gates/zeroize-staging/g_stg_identity_halves_test.go` are the whole of why that
is forbidden. Each act asks the kernel **once**, in the form its own syscall allows. The *rule* has one home
(stated once, in `blobPath`'s neighbourhood and in the new `core/artefact` seam); the *asking* is per-act by
necessity.

## 2. Where the no-follow open lives — and why not in `entryTypeOpenFlags`

`core/artefact/open_unix.go:41-45` already **records a decision** not to put `O_NOFOLLOW` in
`entryTypeOpenFlags`: *"three of these nine sites are on the boot path where an operator's symlinked loadout
or pubkey is their own configuration — refusing it would stop the appliance booting for no confidentiality
gain."* That decision is still right for those sites and I am not overturning it.

So: **an opt-in sibling in the same one home.** `OpenRegularNoFollow` routes through the same `openDecided`
— BR-3/BR-7's one home for the entry-type decision is preserved, and the link question is a
direction-of-travel flag the CALLER chooses, exactly as `OpenRegular`/`OpenAppend` already choose theirs.

*(See `## HOLES` H-24SEC-3-1: that recorded decision's stated reason — "a read has nothing to destroy" —
is the thing `24SEC-3` measures to be a category error. It is a note for the reviewer, not a change I make.)*

## 3. Plan, in order

- [x] **P0** — measure the gate RED at HEAD (§0). *Done.*
- [x] **P1** — `core/artefact/open_unix.go`: `const noFollowOpenFlag = syscall.O_NOFOLLOW`, **beside**
      `entryTypeOpenFlags`, never merged into it.
- [x] **P2** — `core/artefact/open_other.go`: `const noFollowOpenFlag = 0`, with the hole stated in that
      file's existing voice (it is a hole with a name, not a silence).
- [x] **P3** — `core/artefact/open.go`: `OpenRegularNoFollow` → `openDecided(path,
      os.O_RDONLY|noFollowOpenFlag, 0, "read")`.
- [x] **P4** — `services/inference/ollama_store.go`: `verifyBlob` takes it. *(This is the line that costs
      four bounded-read mutants — §4.)*
- [x] **P5** — `services/inference/ollama_store.go`: `statBlob` (derive → `os.Lstat` → refuse a
      non-regular entry) and `Available` asks through it.
- [x] **P6** — gates STORE / bounded-read / loadverify **ok**; `go test ./...` clean. Plus a throwaway
      six-entry-kind probe through the shipped entry points (REPORT §3) — the green was tried before it
      was trusted.
- [x] **P7** — committed at `6b1085f4`, then `just gates` on a CLEAN tree:
      **52 ok / 1 FAIL, A03 = 14, 0 skips, tree clean after.** Identical to the reviewer's own
      pre-`G-STOREn` baseline; the intended gate-first RED is the only thing that moved.
- [x] **P8** — `--verify-applies` TREE-WIDE. **Six predicted, six measured, the same six, in the same two
      units.** Every other unit: all still apply. *(And it cost me an incident — REPORT §5(a): a
      SIGTERM'd sweep left a mutation in the tree and the next sweep reported 24 false rots. A rot count
      is not evidence until `git status` is clean.)*
- [x] **P9** — `REPORT-24SEC-3-builder.md`.

## 4. PREDICTED MUTANT CASUALTIES — written BEFORE the edit, measured after

*(`builder r19`'s law: predict a fix's mutant casualties in the PLAN, measure them after. `builder r23`'s
correction: scope the prediction TREE-WIDE, not to the unit's own `mutants/` — scoping it to the unit was
the error last round and it was one step too late to be a prediction.)*

**Prediction: SIX mutants rot, across TWO units, and EVERY ONE rots LOUDLY** (each is caught by a
pre-check or an over-application check that prints and exits 1 — none is the silent kind that only
`--verify-applies` sees).

| mutant | unit | anchor it loses | how it announces |
|---|---|---|---|
| `g-br-h-the-streaming-read-opts-out-of-the-one-home` | bounded-read | pre-check `grep -cxF '\tf, _, err := artefact.OpenRegular(path)' == 1` | *"ROTTED against the source it targets; re-author it"* |
| `g-br-i-o-nonblock-alone-is-not-a-decision` | bounded-read | same pre-check | same |
| `g-br-j-the-append-opts-out-of-the-one-home` | bounded-read | over-application check `grep -qF 'f, _, err := artefact.OpenRegular(path)' services/inference/ollama_store.go` | *"over-applied"* |
| `g-br-f-nothing-asks-what-it-opened` | bounded-read | same over-application check (line 132) | *"over-applied"* |
| `gstoreh-revert-size-guard` | STORE | `s/info, err := os\.Stat\(path\)\n…/` — `Available` no longer names `os.Stat` | post-check `grep -q '_, err = os.Stat(path)'` fails |
| `gstored-hash-inside-available` | STORE | the five-line contiguous block from `path, err := s.blobPath(b.Digest)` through the size guard | post-check `grep -q 'if err := s.verifyBlob(b.Digest); err != nil {'` fails |

**Predicted SURVIVORS that the shape was chosen to keep alive** — this is the r21 law applied
deliberately (*guard BESIDE the line, not INSTEAD of it*), and it is why `Available` keeps
`if err != nil || info.Size() == 0 {` byte-identical rather than folding `!IsRegular()` into it:

| mutant | unit | why it still applies AND still reds |
|---|---|---|
| `gstoree-available-skips-presence` | STORE | anchors the guard LINE only. And it still reds **for its own reason**: under `if false && (…)` Go short-circuits, so the nil `FileInfo` from a missing blob is never dereferenced — no panic standing in for the property. |
| `glvb-per-request-blob-hash-in-available` | loadverify | inserts AFTER that block; the block is unchanged |
| `gstorek` / `gstorel` / `gstorem` | STORE | `blobPath` and `validateDigest` are untouched — the derivation is not the defect |
| `gstorea`/`b`/`c`/`f`/`g`/`i`/`j` | STORE | untouched sites |

Folding the link test into the size guard line would have cost **four** STORE/loadverify mutants instead of
two. Splitting it out into `statBlob` costs two. I record the count because the choice was made on it.

## 5. What I am deliberately NOT building

- **The hard-link variant.** `O_NOFOLLOW` and `Lstat`+`IsRegular` both ADMIT a hard link, and the reviewer
  measured that and ruled it out of this row in either direction (`REVIEW-24SEC-2-accept.md` §4:
  *"asserting refusal would make G-STOREn unpassable by any sound fix"*). Admitting it is the behaviour the
  gate was written to allow, not an oversight.
- **A pinned blob-directory descriptor** (`24STAGE-P9`'s obligation 17 / `pinnedDir`). `O_NOFOLLOW`
  constrains only the FINAL component, so a `blobs/` directory swapped for a symlink mid-flight is still a
  route. That is the **TIME** axis; this row is the **OBJECT** axis, no gate asks for it, and the
  intermediate components are the operator's own store root — refusing an operator's symlinked
  `~/.ollama/models` would break real provisioning for no gain this row identifies. **Recorded as a residual
  (H-24SEC-3-2), not implied away.** `24STAGE-P9` is the precedent for a recorded residual becoming the next
  finding, so it is written as a row candidate, not as a comment.

---

## HOLES

**`H-24SEC-3-1` — the recorded decision I am building beside is wrong in its stated REASON, and `24SEC-3`
is the measurement of that.** `core/artefact/open_unix.go:41-45` justifies omitting `O_NOFOLLOW` from the
shared flag with *"A read has nothing to destroy"*. `24SEC-3` measures that a read has something to
**disclose**: `verifyBlob` opened, read and hashed a file outside the root and printed its sha256 to the
operator. Destruction and disclosure are different harms and the comment collapses them. The **conclusion**
(don't put it in the shared flag) survives — the boot-path loadout/pubkey sites are genuinely the operator's
own configuration — but it survives for a *narrower* reason than the one written down, and that comment is
what a future round will read when it decides whether a new read site needs the flag. **I have not edited
that comment beyond adding the sibling constant beside it**: re-writing a recorded decision's rationale is
a judgement about the exam's own provenance and it is the reviewer's pen, not mine. Flagged for the row.

**`H-24SEC-3-2` — the residual this fix does not close, stated as a row candidate rather than a comment.**
`O_NOFOLLOW` binds the FINAL component only; `Lstat` answers about the final component only. If
`<root>/blobs` is itself replaced by a symlink (or swapped between the derivation and the open), every blob
name resolves elsewhere and both new checks pass. `24STAGE-P8`/`-P9` are exactly this, one component up, on
the destruction side, and the product already owns the instrument (`pinnedDirOpenFlags`, `pinnedDir`,
`unix.Openat`). I did not build it because (a) no gate asks for it, (b) it would refuse an operator's
legitimately symlinked store root, which is a behaviour change nothing authorised, and (c) `24SEC-2`'s own
round established that I do not get to widen the row I was handed. **The reviewer's own §4 reasoning about
the hard link is the precedent for recording it here instead.**

**`H-24SEC-3-3` — the refusal on the symlink route is worded by the KERNEL, not by the appliance.**
`O_NOFOLLOW` on a link gives `ELOOP`, which `openDecided` returns UNWRAPPED (a deliberate compatibility
obligation — `errors.Is(err, fs.ErrNotExist)` callers), so the operator sees *"named blob sha256:… cannot be
hashed: open <path>: too many levels of symbolic links"*. It is fail-closed, it discloses nothing, and it
names the path — but it does not say *"a blob must be an object, not a name for one"*, which is what every
other refusal in this file says in the appliance's own voice. Translating `ELOOP` would mean either a
platform-seam `errors.Is` in the shared home (a branch in `openDecided` that `g-br-e`/`f` assert the shape
of) or a wrap at the call site. **I have not done it**: it is a message-quality change inside the one home
whose shape four frozen mutants assert, and the gate does not ask for it. If the reviewer wants it, it is
one function and it should land with its own mutant.

**`H-24SEC-3-4` — `Available` now refuses a DIRECTORY at a blob path, which is a behaviour change beyond
the symlink and I am naming it rather than letting it be discovered.** Today `os.Stat` on a directory
planted at `blobs/sha256-<hex>` returns `Size()>0`, so `Available` reports **true** while `VerifyArtefact`
refuses it — `docs/04` #6 and a violation of 23STORE-F1/F2's *whatever is Available is Openable*. `Lstat`
+ `IsRegular` closes that as a side effect of asking the right question. It is strictly a tightening, it
brings the two halves into agreement, and no gate asserts the old behaviour (measured: no fixture in
`gates/` plants a directory or a fifo at a blob path and asserts `Available==true`). **But no gate asserts
the new behaviour either** — it is an un-observed improvement riding on an observed one, which is the
shape `24MUT-P10` warns about. If the reviewer wants it gated it is an arm on `G-STOREn`, not a new gate.

**`H-24SEC-3-5` — the `!unix` platform does not get this fix, exactly as it does not get `O_NONBLOCK`.**
`noFollowOpenFlag = 0` there, so `verifyBlob` follows the link on that platform and only `Available`'s
`Lstat` holds — i.e. the presence oracle closes and the content oracle does not. `open_other.go` already
carries this hole for BR-5 and states that it costs nothing because that platform cannot provision a
mission at all (`newRAMScratch` needs `/dev/shm`). I have extended that file's statement rather than
started a second one. **Unverified by me**: I have not cross-compiled for a `!unix` target this round.
