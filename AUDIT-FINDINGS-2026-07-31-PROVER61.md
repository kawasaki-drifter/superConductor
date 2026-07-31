# AUDIT FINDINGS — out-of-loop prover pass 61

**HEAD audited:** `f7529a1e` (builder r28 REPORT/TODO), product change at `dbbed4c6` (`24SEC-5` closed, shape B).
**Prior pass:** 60, at `974ca2da` / `d4fec4e1`.
**Method:** disposable `git clone` at the committed HEAD in `/tmp/pv61`, every probe deleted before any
tree-wide run, clone verified clean after each. Suite runs in the live tree (a `/tmp` clone is blind to ten
gates). RUN, not READ.

**One new row: `24SEC-8`.** Detail in §1. Corroboration of the queue-head row in §2. Cleared / could-not-break
in §3. Round-evidence re-verification in §4. Tripwires in §5. Probe classes in §6.

---

## 1. `24SEC-8` — the axis `O_NOFOLLOW` cannot see: a HARD LINK at the derived manifest path

### 1.1 Standing first, so this is not read as a discovery claim

**The reviewer DECLARED the hard-link variant, in writing, at `gates/STORE/CONTRACT.md:166`**, at the
`24SEC-3` acceptance:

> **THE HARD-LINK VARIANT IS DELIBERATELY UNGATED, in either direction, recorded so a later round does not
> read the omission as an oversight (`24STAGE-P4` is why it must be addressed at all). MEASURED at this
> acceptance: a hard link at a well-formed **blob** path gives `Available==true` and `VerifyArtefact==nil` —
> the same two effects.** But a hard link **IS** an object inside the **blob directory** (it has a directory
> entry there), so it does not violate this row's fix property … `link(2)` needs no read permission on the
> source, so it is a genuine read primitive of its own, and closing it means an `st_nlink`/ownership test,
> which is a different property and a different row.

**This row does not dispute that declaration.** It observes three things the declaration cannot have covered,
and adds the measurement:

1. **It is scoped throughout to the BLOB derivation** — *"a well-formed **blob** path"*, *"an object inside
   the **blob directory**"*, and the two effects it names are the only two the blob route yields.
   `ollama_store.go:147` carries the same scoping in the product: *"Closing it is a different question
   (st_nlink, ownership) belonging to a row that does not exist yet"* — inside `statBlob`'s doc comment.
2. **It predates the manifest having a no-follow property at all.** It was written at the `24SEC-3`
   acceptance. At that moment the manifest derivation still followed *symlinks* — that is `24SEC-5`, which
   only closed at `dbbed4c6`, today. A decision to leave the hard-link route open at the blob path was not,
   and could not have been, a decision about a site whose entry-type property did not yet exist.
3. **It asked for a row and never got one.** `OPEN-FINDINGS.md` — *"the only audit artefact the reviewer
   reads"* — carries **ZERO** rows for the store's hard-link variant. Censused this pass: four `hard link`
   mentions in the whole file, at lines 141 / 146 / 147 (`24STAGE-P4` / `-P6` / `-P7`, the knowledge unit) and
   line 190, where `24SEC-3`'s row cites *"`24STAGE-P4`'s hard-link lesson one axis over"* as an analogy for
   its own symlink finding. **A CONTRACT DECLARATION IS NOT ROUTING** — and `gates/STORE/CONTRACT.md:166` is
   the row that says so about itself, in the same paragraph: *"A CONTRACT declaration is not routing — the
   declaration is what made this cheap to route, and it is also why it waited."*

This is `24SEC-5`-from-`24SEC-3` and `24SEC-7`-from-`24SEC-6` for the third time: *a fix at one site is a
hypothesis about a CLASS*, with the class drawn one derivation too narrow.

### 1.2 What is new: the effects on the MANIFEST derivation are of a different KIND

The blob route's two effects are `Available==true` and `VerifyArtefact==nil`, and the declaration's reasoning
holds there — a blob's name is its content address, so a hard link whose bytes hash to that name *is* the
right bytes. **The manifest has no such binding.** MEASURED at `f7529a1e`, real `OllamaStore`, shipped entry
points, `ln` and not `ln -s`:

```
CONTROL: valid manifest outside the root  -> regular file, NOT a symlink, ino=45703853 shared with the canary, st_nlink=2
CONTROL: non-JSON secret outside the root -> regular file, NOT a symlink, ino=45703854 shared with the canary, st_nlink=2
CONTROL: OVERSIZED file outside the root  -> regular file, NOT a symlink, ino=45703855 shared with the canary, st_nlink=2

Available("probe-hardlink-to-a-valid-manifest")             = true
Resolve(...).ManifestDigest = "sha256:86ae3789fd3f6e05339d82b0c80f083398c0bae8251017a29d7c8235d3eccb51"  err=<nil>
   the OUTSIDE file's own sha256 = sha256:86ae3789fd3f6e05339d82b0c80f083398c0bae8251017a29d7c8235d3eccb51
VerifyArtefact(..., <outside file's own hash>) = <nil>
Open(...) returned 241 bytes; byte-identical to the OUT-OF-ROOT file: true

ORACLE over a non-JSON secret outside the root:
    inference: Ollama manifest for "<ELIDED>" is not JSON: invalid character 'O' looking for beginning of value
ORACLE over an OVERSIZED file outside the root:
    inference: no Ollama manifest for "<ELIDED>" (looked in <ELIDED>): <ELIDED>: it claims 3000017 bytes and
    this read is bounded at 1048576, so reading it is not something this box can be asked to carry out and it
    was NOT read. ...
ORACLE over an ABSENT tag:
    ... open .../manifests/registry.ollama.ai/library/probe-absent-tag/latest: no such file or directory
```

**That is all four of `24SEC-5`'s arms, byte-for-byte, on the day `24SEC-5`'s fix landed** — the out-of-root
IDENTITY read (the manifest is the Merkle root `docs/01` §2.3 hangs the whole identity chain from), the
EXACT-SIZE oracle with **no precondition at all on the target's content**, the FIRST-BYTE oracle, and the
EXISTENCE oracle. **None of the last three exists on the blob route**: the blob route's oracle needs manifest
control to name the digest, where the size oracle here reports the apparent size of any path the box can
`link(2)`.

### 1.3 The control that makes this shape-independent

Every component the appliance opens, from the store root down, Lstat'd:

```
  component store/                        directory     nlink=4
  component manifests/                    directory     nlink=3
  component registry.ollama.ai/           directory     nlink=3
  component library/                      directory     nlink=4
  component hardlinked-manifest/          directory     nlink=3
  component latest/                       REGULAR FILE  nlink=2
```

**Not one component is a symbolic link, at any depth.** So no fix that constrains the entry TYPE of what the
appliance opens can observe this: not `O_NOFOLLOW` on the final component (shipped today), not an ancestor pin
(`24SEC-6`/`24SEC-7`, queued), not `openat` through a pinned dirfd. It is orthogonal to every shape in flight.

**MEASURED, not reasoned — the mutation, in a second clone:** `noFollowOpenFlag` set to `0` in
`core/artefact/open_unix.go` (i.e. `24SEC-3`'s and `24SEC-5`'s fix deleted outright), and **every line of the
measurement above is byte-identical.** There is no link to follow, so the flag that was added is invisible on
this route, and so is any mutant of it.

**The discriminating observable exists and the anti-vacuity direction is clean:**

```
ORDINARY manifest in the same store: nlink=1
HARD-LINKED manifest:                nlink=2
ANTI-VACUITY: ordinary manifest Available=true (must stay true)
THE DEFECT:   hardlinked manifest Available=true
```

### 1.4 Reach, measured, with the counterweight stated

The declaration's *"`link(2)` needs no read permission on the source"* is true on the shipping platform and
**stronger than it reads**. Measured on this box as unprivileged user `dave`:

```
$ ls -l /etc/master.passwd
-rw-------  1 root  wheel  10004 May 21 08:57 /etc/master.passwd
$ ln /etc/master.passwd /tmp/pv61-hltest
$ ls -li /tmp/pv61-hltest
17804 -rw-------  2 root  wheel  10004 May 21 08:57 /tmp/pv61-hltest
$ sysctl -a | grep -i hardlink
(no such knob on darwin)
```

A non-owner hard-linked a root-owned mode-0600 file. Darwin has no `fs.protected_hardlinks`. And the
same-volume constraint that bounds hard links is barely a constraint here: `/etc/master.passwd` and `~` are
both `/dev/disk3s5`, the single Data volume that also holds `/Users`, `/private/var` and `/Library`.

**THE COUNTERWEIGHT, WHICH IS WHY THIS IS MED AND NOT HIGHER, AND WHICH I OWE BECAUSE IT CUTS AGAINST MY OWN
ROW:** `packaging/launchagents/com.superconductor.superd.plist:6` states *"scd must never run as root and
SE/keychain custody wants the user session"* — a LaunchAgent in the user session. So in the shipped
configuration the appliance and whoever can write into the store are **the same uid**, and no privilege
boundary is crossed. The broken property is **containment**, exactly as `24SEC-3`/`-5`/`-6`/`-7` each state
for their own routes, and the adversary class is identical to all four: write access inside the store. It
takes the same grade for the same reason.

### 1.5 Why the gate and its mutants miss it

`G-STOREo`'s own header states its construction: *"Four probes, **all symlinks** at derived manifest paths,
differing ONLY in what lies at the other end."* Its single planting primitive is `gstoreoLinkManifest`, which
calls `os.Symlink`. **Censused tree-wide this pass: `os.Link` appears in ZERO files under `gates/STORE` and
`gates/bounded-read`.** The only gate files in the tree that plant a hard link at all are
`gates/zeroize-staging/g_stg_hard_link_test.go`, `gates/zeroize-plaintext/g_pt_no_follow_test.go` and two
`gates/provision-dek` mutant scripts — none of them touching the store.

The **three `G-STOREo` mutants the reviewer owes** (confirmed MISSING by name this pass, §4) will be written
against that symlink fixture, so no mutation of the fix can be RED on this route — which §1.3 measures
directly rather than predicting.

### 1.6 The tree already owns the instrument, and found this the same way, one unit over

This is not a fix that has to be invented. `gates/zeroize-plaintext/g_pt_no_follow_test.go:20` records the
identical discovery on the destruction side, in a table:

> `HARD LINK, Nlink=2  ->  <nil>, OVERWRITTEN   (no link to follow and no path to compare)`

and `gates/zeroize-staging/g_stg_identity_test.go:32`: *"swapped for a symlink gives ELOOP, swapped for a hard
link the fstat reports `nlink=2`. G-STG-h and G-STG-j own those."* The instrument is
`services/knowledge/staging_links_unix.go:180-191` — `hardLinkCount(fi)`, already written for both platforms
(*"`st.Nlink` is uint16 on darwin and uint64 on linux"*), already carrying the ok/not-established distinction
obligation 5 turns on. `24STAGE-P4` is the row, `G-STG-h`/`G-STG-j` are the gates, and both are green in this
tree. **`G-STG-h`/`G-STG-j` are the template to COPY rather than invent**, exactly as `24SEC-6`/`24SEC-7` say
of `G-STG-v`.

### 1.7 The caveat I owe because I did not measure it

**I have not verified Ollama's own on-disk behaviour** — Ollama does not run on this box and the store is the
operator's. If `ollama cp`, `ollama pull` or a future Ollama layout ever produces a manifest with `st_nlink>1`
legitimately, an `nlink==1` refusal would refuse a real artefact. What I can say: APFS `clonefile` (`cp -c`,
Finder duplicate) produces `nlink=1`, so copy-on-write cloning does not trip it, and the anti-vacuity control
above shows an ordinary written manifest is `nlink=1`. **The reviewer must establish the Ollama half before
freezing `nlink` as the mechanism** — and per `gates/zeroize-staging/CONTRACT.md` §7, the gate should observe
the EFFECT and say nothing about the mechanism, which leaves ownership/`st_dev` open as alternatives.

### 1.8 Fix property (REVIEWER, not code)

*The manifest the appliance reads is the object the appliance's own derivation put there — not bytes that
merely have a name in the store.* `O_NOFOLLOW` establishes that the final component is not a **pointer** to
somewhere else; it establishes nothing about whether the bytes at that component are **also** somewhere else.

**Gateable by effect** — a fifth probe in `G-STOREo`'s existing table, differing from the four only in `ln`
versus `ln -s`: a hard link at the derived manifest path to a canary outside the root; assert
`Available==false`, `Resolve!=nil`, `VerifyArtefact!=nil`, `Open` refuses, and the refusal carries neither the
target's SIZE nor a byte of its content. **ANTI-VACUITY, both directions and both load-bearing:** an ordinary
regular-file manifest in the same store must still be available, resolve, open and verify (`nlink=1`,
measured above); and — the `open_unix.go` brick-the-boot case — whatever is decided here must not be folded
into `OpenRegular`, or an operator's hard-linked loadout or pubkey on the boot path is refused and
`cmd/scd/verbs_prod.go:44` `log.Fatalf`s under launchd `KeepAlive`.

**SCOPE, STATED SO THE ROW IS NOT OVER-READ:** this row is the MANIFEST derivation only. The blob side is a
DECLARED exemption with a reason that survives on its own route, and widening it is a separate decision — see
§3.2 for what I measured there.

---

## 2. `24SEC-7` re-measured against the SHIPPED fix

Pass 60 measured `24SEC-7` against shape B **built in a throwaway clone**. The fix is now real, at `dbbed4c6`.
Re-measured at `f7529a1e` — `<root>/manifests` a symlink to an out-of-root directory, ordinary regular files
and directories throughout:

```
CONTROL: final component is a regular file (not a symlink): true
Available      = true
Resolve        = "sha256:b8f3d61154345d00b0a595f85040ab5c076ea4848355ad8ed6ac242cd5b494bd" err=<nil>
VerifyArtefact = <nil>
Open           = 174 bytes, byte-identical to the OUT-OF-ROOT manifest: true
```

**The prediction holds against the real tree.** `24SEC-7` is unaffected by the work that just landed and is
correctly at the head of the queue. No new row — this is corroboration of an existing one.

---

## 3. Cleared, and what I could not break

**3.1 `24SEC-5`'s own fix does what it says on its own axis.** `gates/STORE` green at HEAD in the live tree,
all four `G-STOREo` probes. I did not attempt to re-open the symlink route; it is closed by construction
(`O_NOFOLLOW` → `ELOOP` at the open, no `fstat` reached, no size to report).

**3.2 The blob-side hard link — the DECLARED exemption, measured rather than assumed.** A hard link at
`blobs/sha256-<hex>` to an out-of-root file:

```
blob entry at its content address: nlink=2 symlink=false
Available("blob-hardlinked-out-of-root")      = true
VerifyArtefact("blob-hardlinked-out-of-root") = <nil>          <- content DOES hash to its name
mismatched-content blob: Available(...)       = true
mismatched-content blob: VerifyArtefact(...)  = inference: artefact "...": named blob content mismatch:
    file hashes to sha256:edc2408072d38c64829e8ccff29ab7ecc807b1804c87555aade7d97717146eb9,
    manifest states sha256:abab...
```

The two effects the CONTRACT declared reproduce exactly, and the declaration's reasoning holds: the bytes
hash to the name, so the content-address binding is not broken. **One thing the declaration's stated reasoning
does not address, recorded and NOT filed as a row:** the mismatch refusal discloses the sha256 of the
out-of-root file — `G-STOREk`'s content oracle by the hard-link route. It is inside the declared exemption's
blast radius and it needs manifest control to reach, so I am recording it here for whoever takes `24SEC-8`
rather than splitting a fourth row off the same axis. **The routing question, left to the reviewer:
`24SEC-8` may well be a WIDENING of the CONTRACT's declared residual rather than a row of its own** — it is
filed separately only because the declaration is scoped to the blob path, sits in a CONTRACT, and the reviewer
reads rows.

**3.3 Could not break — `manifestPath`'s name derivation.** `validateTag` + `Clean`/`HasPrefix` (`24SEC-1`)
held against every traversal shape I put at it. The defect in this family has never been the NAME.

**3.4 Could not break — the bound.** `readWholeOpened` is genuinely shared by both entry points; there is one
copy of `fi.Size() > max` and one `LimitReader`. The `+1` overshoot detector is reached from
`ReadWholeNoFollow` identically to `ReadWhole`. BR-3's one-home claim survives the second entry point.

**3.5 Could not break — provenance, on the new route.** See §5, tripwire 3.

---

## 4. The round's own evidence, re-verified independently

| Claim (builder r28 / reviewer r28) | Measured this pass | Verdict |
|---|---|---|
| `just gates` 52 ok / 1 FAIL / 0 skips, twice quiescent | 52 ok / 1 FAIL package (`gates/antipattern`) / **0** skips, run twice | **CONFIRMED** |
| A03 = 14, entry-for-entry | 14 entries, enumerated and identical | **CONFIRMED** |
| `just mutants` 451 swept / 53 units | 441 across 52 "all still apply" units + `gates/bounded-read`'s 10 = **451 / 53** | **CONFIRMED** |
| exactly 1 ROT, `g-br-a`, **predicted before the code** | `g-br-a-the-loadout-is-read-unbounded.sh: ROTTED` — the only one | **CONFIRMED** |
| 44 → 45 MISSING | **45** MISSING, and the delta named: the three `TestGStoreO_*` plus `TestG_BR_a` | **CONFIRMED** |

The three owed mutants confirmed MISSING **by name**:
`TestGStoreO_ASymlinkedManifestIsNotReadThroughToOutsideTheRoot`,
`TestGStoreO_TheBoundStillNamesWhatItRefusedInsideTheRoot`,
`TestGStoreO_AnOperatorNamedArtefactMayStillBeASymlink`.

**Nothing in the round's arithmetic is overstated.** The builder predicted its one casualty before writing the
code and measured it after, which is the pattern working.

---

## 5. Tripwires

1. **The seal fails closed.** Deterministic arms GREEN (`gates/loadverify`, `gates/provision-reopen`,
   `gates/superd-resolve`, `gates/zeroize-*` all `ok` in both suite runs). The SE/keychain arm is
   **unreachable-by-prover** (LIVE hardware).
2. **The sandbox denies network by enforcement.** **UNREACHABLE-BY-PROVER — 20th consecutive pass.** Last
   genuinely proven on real hardware at the `24LOADOUT-P3` live verification. This is now a load-bearing
   property no automated pass can see, and it belongs in front of Dave as a standing item, not as a to-do.
3. **Provenance never launders.** GREEN, and **measured on this pass's own new route** rather than asserted:
   an out-of-root manifest hard-linked at a derived path, verified against the ATTESTED artefact's pin —
   `inference: manifest identity for "substituted" is b83edb2e… , loadout pinned 386238c0… — not the pinned
   artefact`, while the attested tag returns `<nil>`. Containment breaks on this route; attestation does not.
   `docs/01` §3 tripwire 3 intact.
4. **The record is append-only.** GREEN (`gates/retraction`, `gates/wire` `ok`).
5. **No unauthenticated file read on the loopback API.** **PARTIAL, and this is the tripwire `24SEC-8`
   bears on.** The tag→path derivation stays confined by NAME (`24SEC-1`, green). The object-resolution half
   is now closed for symlinks at the manifest (`G-STOREo`, green at HEAD) and at the blob (`G-STOREn`), and
   **open on three measured routes: the ancestor (`24SEC-6`, `24SEC-7`) and the hard link (`24SEC-8`)**. As
   with `24SEC-5`, `Open()` is a read primitive at the API boundary rather than operator-visible
   exfiltration — the router hashes and compares — but the SIZE and FIRST-BYTE oracles reach the operator.

---

## 6. Probe classes run this pass

**NEW this pass:**
- **RE-RUN THE CLOSED ROW'S OWN EXPLOIT WITH A DIFFERENT PRIMITIVE ON THE SAME AXIS** — the fix was `ln -s`
  shaped, so run it with `ln`. This is the pass's whole yield.
- **MEASURE THE MUTATION OF THE FIX AGAINST YOUR OWN PROBE** — deleting `noFollowOpenFlag` left the
  measurement byte-identical, which is the strongest possible statement of "the gate's mutant cannot see
  this", and it is measured, not argued.
- **TEST A DECLARED EXEMPTION'S SCOPE, NOT ITS CONCLUSION** — the CONTRACT declared hard links out of scope
  *at the blob path*, and the declaration predates the site it is now being read as covering.
- **MEASURE THE PLATFORM'S OWN PERMISSION MODEL, INCLUDING WHAT CUTS AGAINST THE ROW** — Darwin has no
  `protected_hardlinks` (strengthens reach); `superd.plist` says never-root (weakens it, and is why the grade
  did not move).

**REPEATED:** disposable clone at a committed HEAD, clean after every probe · re-measure my own prior pass's
row against the fix that actually shipped (§2) · anti-vacuity control in the same run · the control that makes
a finding shape-independent (§1.3) · independent re-derivation of the round's counts rather than reading them
(§4) · `just gates` quiescent and twice · record what could not be broken (§3).

**NOT RUN, named:** `--apply-all` tree-wide (the sweep this pass ran asserts APPLY, and only the units the
round touched got a RED check — by design, but easy to misread as full certification) · the LIVE arms of
tripwires 1 and 2 · Ollama's real on-disk manifest layout (§1.7, the caveat the reviewer must close) ·
`24SCRATCH-P1`'s cross-uid step, **NINETEENTH** consecutive pass, a missing capability not a to-do.

**§4b — NOT RUN THIS PASS, AND THAT IS A SCHEDULING CLAIM.** §4b says *"every few passes, or when a whole tier
lands"*. Pass 59 ran it in full against `docs/00` read from the file; pass 60 re-measured only its numbers and
declined to re-judge. Two passes on, nothing has landed but one security fix inside a unit whose intent was
never in question, and re-running an intent judgement that depends on my own compressed context would produce
the same answer for the same reason. **I am naming pass 62 or 63 as the one that owes a full §4b re-read, so
this does not become a permanent deferral by increments.** `24PLAN-P1` and `24PLAN-P2` already carry the live
questions for Dave.

**Process:** one row appended to `OPEN-FINDINGS.md`, `OPEN · REVIEWER lane` — routing only; closure is Dave's.
No `gates/` file, no product file and no existing row touched.
