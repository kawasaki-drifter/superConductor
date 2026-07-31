# AUDIT FINDINGS — prover pass 62 (out-of-loop), 2026-07-31

**HEAD audited:** `f603bde4` (builder r29 REPORT). **Fix under audit:** `27a42293` — `derivedDir`, `24SEC-6`
+ `24SEC-7` closed. **Previous prover pass:** 61 (`438f0cc5`).

**Work performed in disposable `/tmp/pv62` (a `git clone` at the committed HEAD) and `/tmp/pv62sh{,2,3}`.**
Every probe file was deleted before any tree-wide run; the clone was verified clean afterwards. The live tree
carries only this file and the appended `OPEN-FINDINGS.md` rows. No `gates/` file, no product file and no
existing row was touched.

**RUN, not READ.** Every number below is a captured command output.

---

## 0. §4b SELF-CHECK FIRST — my own summary had drifted, and here is how

§4b says the agent running the intent pass is the thing most subject to the drift it hunts, and that a
divergence between my working summary and the frozen file is itself the first finding. **`docs/00` was
re-read from the file this pass, in full, before any unit was judged.** It had not been read from the file
since pass 59.

**It had drifted, and the drift is one-directional and worth naming.** My entire compressed working state —
every line of the `CURRENT STATE` and `PRIOR` blocks — is *exam machinery*: row ids, mutant counts, ROT
counts, gate arm arithmetic, `just gates` verdict shapes. Re-reading `docs/00` the striking thing is what is
**absent from my summary entirely**: the three verbs (ANSWER / REPORT / COMPUTE), "every line is cited or says
`UNKNOWN`", "no terminal, ever", "that is a socket, this is meant to be a lamp", and the frozen **v1.0
completion set** (§6, 2026-07-27). I could have recited the mutation-rot rules for six units and could not
have recited the product's own definition of done.

**The word "symlink" does not appear in `docs/00`.** Neither does "path traversal", "ancestor" or
"containment". That is not an indictment of the security work — `docs/00` is a product definition and does not
name mechanisms — but it is the measurement that anchors §2 below.

**A hypothesis I formed and then falsified, recorded because §4b's failure mode is confident misjudgement.**
On first re-reading `docs/00` §6 I formed the reading *"the loop has walked away from the frozen 1.0 set — six
consecutive rounds on one file's path derivation while L5.1–L5.6 and Docling have no implementation."* I then
measured it and **it is wrong as stated**: `BUILD-QUEUE.md:113` assigns *"L5 (all units) + the app bundle /
packaging"* to **Track B, human-led sessions, not the unmanned loop**, with the explicit instruction *"Do not
scaffold SwiftUI, do not touch `v3/` or `app/`"*, cited to `docs/00` §6 2026-07-27. The loop's silence on L5
is **governed and correct**. Recorded in full because a prover who surfaced that reading as a finding would
have cost the operator a cycle defending a decision already made — which is exactly the §4b failure mode of
rationalising in the other direction.

What survives the falsification is narrower and is in §2.

---

## 1. FINDING — `24SEC-9`: the ancestor axis at the components the appliance *defaults*, below `<root>/manifests`

**MED.** Same adversary class, and therefore the same reach ceiling, as `24SEC-5`/`-6`/`-7`.

### Where

`services/inference/ollama_store.go:148` (`derivedDir` — guards exactly `<root>/blobs` and
`<root>/manifests`) × `:460` (`path := filepath.Join(manifestsDir, registry, namespace, name, version)` —
**four further components, none of them asked about**) × `:499` (`registry, namespace =
"registry.ollama.ai", "library"` — parseTag's own hard-coded constants) × `:313`
(`artefact.ReadWholeNoFollow`) × `core/artefact/read.go:173` (`O_NOFOLLOW` binds the **FINAL COMPONENT
ONLY**) × `REPORT-r27-dry-builder.md` `H-r27-4` (the declared exemption) × `REVIEW-24SEC-5-gate.md:192`
(*"must not resolve `H-r27-4` by widening below `<root>/manifests` — that is brick-the-boot"*).

### The property claimed

`derivedDir`'s own header, `:120`–`:123`: *"everything AT and ABOVE `<root>` is the OPERATOR'S OWN
CONFIGURATION and keeps working … **Everything the appliance DERIVES below the root is not the operator's to
redirect.**"*

The exemption that excludes the components below `<root>/manifests`, `:145`–`:147`: *"this says NOTHING about
the four components below `<root>/manifests`: **parseTag lets the TAG supply registry/namespace/name, so
those are operator-supplied names**, and the gate asserts neither direction about them (`H-r27-4`)."*

**The stated criterion and the stated exemption contradict each other for the shipped case, and that is the
finding.** Pass 59's law is *read a fix's own stated criterion as a specification and census the sites it
selects*; pass 61's is *test a declared exemption's SCOPE, not its conclusion*. The exemption's scope claim is
"operator-supplied". **Measured at `:499`: for a bare tag — `parseTag`'s `case 1`, which is the form the
loadout ships and the form `provision-loadout.sh`'s own usage line documents (`olmo3-instruct:7b`) —
`registry` and `namespace` are NOT supplied by the tag. They are hard-coded constants in the appliance,
`"registry.ollama.ai"` and `"library"`, exactly as appliance-derived as the string `"manifests"` is.** The
exemption is correct for a multi-part tag (`hf.co/ns/model`, `case 2`/`default`, where the tag genuinely does
supply them) and **false for the default case**. Two of the three intermediate components are on the wrong
side of the fix's own line.

### The effect measured

Real `OllamaStore`, shipped entry points, **at HEAD `f603bde4` with the r29 fix in place**, bare tag
`evil:latest`, **ordinary regular files and directories throughout** — no symlink at any component the
appliance opens, so `O_NOFOLLOW` on the final component is SATISFIED, not evaded. The `manifests` arm is the
**control** and shows the r29 fix working:

```
=== SWAP AT "manifests"  (the component r29 DOES guard) — CONTROL ===
  Available("evil:latest")      = false
  Resolve            =   err=inference: the store's manifests directory is not an ordinary directory (it is L---------)
  Open               = err=inference: the store's manifests directory is not an ordinary directory (it is L---------)
  VerifyArtefact(pin)= inference: the store's manifests directory is not an ordinary directory (it is L---------)

=== SWAP AT "registry"   (parseTag's own constant "registry.ollama.ai") ===
  Available("evil:latest")      = true
  Resolve            = sha256:73b3ca506535572cbc696ac24dd233a5803f22cd09d929b16f65cf65f3b2a0b4  err=<nil>
  Open               = 174 bytes: {"layers":[{"digest":"sha256:df200369a98451ee083450da447407fa11d2291fdb29ebf0af4a8ac0039c955b",...
  VerifyArtefact(pin)= <nil>

=== SWAP AT "namespace"  (parseTag's own constant "library") ===
  Available("evil:latest")      = true
  Resolve            = sha256:73b3ca506535572cbc696ac24dd233a5803f22cd09d929b16f65cf65f3b2a0b4  err=<nil>
  Open               = 174 bytes: {"layers":[...]}
  VerifyArtefact(pin)= <nil>

=== SWAP AT "name"       (tag-supplied — the exemption IS correct here) ===
  Available("evil:latest")      = true
  Resolve            = sha256:73b3ca506535572cbc696ac24dd233a5803f22cd09d929b16f65cf65f3b2a0b4  err=<nil>
  Open               = 174 bytes: {"layers":[...]}
  VerifyArtefact(pin)= <nil>
```

**All four arms of `24SEC-6`/`-7` reproduce byte-for-byte, one to three components deeper, against the fix
that closed them, on the day it landed.** `Available` true, `Resolve` returning the out-of-root file's own
sha256 as this artefact's IDENTITY, `Open` handing back its bytes through the seam `router.NewVerifying` is
wired with, and `VerifyArtefact` returning `<nil>` against its pin — over a manifest that was never under the
store root, while every blob it names resolves legitimately INSIDE the root.

**The control is what makes this a finding about the class rather than about my fixture:** the `manifests` arm
is refused with r29's own refusal text, so the route is genuinely uncovered by the fix rather than untested.

### Why the gate and its mutants both missed it

**Censused tree-wide this pass.** Every `os.Symlink` in the whole of `gates/STORE` targets one of exactly four
positions:

| site | position |
|---|---|
| `gstoren_blob_link_resolution_test.go:104` | a blob's **FINAL** component |
| `gstoreo_manifest_link_resolution_test.go:127`, `:493` | a manifest's **FINAL** component; the loadout file |
| `gstorep_derived_directory_ancestor_test.go:694`, `:747` | `<root>/blobs`, `<root>/manifests` |
| `gstorep_derived_directory_ancestor_test.go:798`, `:815` | **at or above** `<root>` (the anti-vacuity controls) |

**Not one fixture anywhere in `gates/` plants a symlink at a component BETWEEN `<root>/manifests` and the
final component.** The structural reason, and it is the same diagnostic shape pass 60 produced one level out:
**`G-STOREp`'s fixture design varies the two ENDS of the path — the derived directory at the top, the final
component at the bottom — and holds the MIDDLE constant.** Every mutant is anchored on `derivedDir`'s
`switch`, so every mutant perturbs the *top* end. A mutation cannot reach a component no fixture ever
constructs, so the middle is invisible to the gate and to all five of its mutants simultaneously. This is
`24STAGE-P8`'s diagnostic, and `G-STOREp` inherited it while closing the defect it was written for.

### Reachability / blast radius

**Precondition: write access inside the store root** — one `mv` plus one `ln -s` at
`<root>/manifests/registry.ollama.ai` or `.../library`. No crafted digest, no manifest control, no symlink at
any content-addressed name, **and no control over the tag** — the two vulnerable components are the ones the
appliance picks for itself, so the operator's own ordinary bare tag walks straight into them. That is
*strictly weaker* than `24SEC-7`'s precondition, which needed the same write access one component higher.

**PROVENANCE IS NOT LAUNDERED** and `docs/01` §3 tripwire 3 is intact: the manifest still hashes to whatever
pin is compared against it, so the tier stays bound to the bytes actually served. **The broken property is
containment** — `docs/01` §3 tripwire 5 — and it is broken identically to `24SEC-7`.

**What makes it worse than `24SEC-7` is §2 below**: the *provisioning* half of the chain follows the same
links, so pin and runtime AGREE on the out-of-root artefact and the whole chain closes green.

### The shape of the fix — a property for the reviewer, NOT code, and the boundary is the hard part

*The components of the manifest path that the APPLIANCE chose — not the ones the tag supplied — are subject to
the same question `derivedDir` already asks: what object is at this name at the moment of use.*

**I am explicitly NOT recommending "widen `derivedDir` below `<root>/manifests`", and
`REVIEW-24SEC-5-gate.md:192` is right that the naive widening is brick-the-boot.** The line this pass
measures is different and narrower than the one that was declined: **`parseTag` already knows which components
it defaulted and which the tag supplied** (`:494`–`:510` — `case 1` defaults both; `case 2` defaults registry
only; `default` defaults neither). That distinction is computed and then discarded. A fix that asks the
question only of the components `parseTag` DEFAULTED is not the widening `H-r27-4` declined, and it is exactly
the line `derivedDir`'s own header draws.

**The reviewer must rule on the residual I cannot:** under `case 2`/`default` the same components ARE
tag-supplied and the exemption holds, so the property is conditional on the parse — which is a more
interesting gate than either `24SEC-6` or `-7` needed, and is the reason this is filed as a row rather than as
a widening. **Anti-vacuity arm, load-bearing and already demonstrated by this pass's own fixtures:** on macOS
`t.TempDir()` sits under `/var`→`/private/var`, so a store beneath a symlinked ancestor must still be
available, resolve and verify — every probe above ran in exactly such a tree.

---

## 2. FINDING — `24SEC-10`: the store's tag→manifest derivation exists TWICE, and the second copy — the one that mints the attested pin — has none of the guards

**MED.**

### Where

`scripts/provision-loadout.sh:31` (`models="${OLLAMA_MODELS:-${HOME}/.ollama/models}"`) × `:34`–`:45` (a
second, independent implementation of `parseTag` + `manifestPath`, in shell) × `:47` (`[ ! -f "${manifest}" ]`
— `test -f` **dereferences**) × `:56`–`:61` (`open(sys.argv[1],"rb")` — follows) × `services/inference/
ollama_store.go:452` (`validateTag`, `24SEC-1`) × `:461`–`:463` (the containment check) × `:148`
(`derivedDir`, `24SEC-6`/`-7`) × `services/inference/loadout.go:12` (*"the REAL weights digest read from
~/.ollama/models (`scripts/provision-loadout.sh`) — never synthesised"*).

### The property claimed

`provision-loadout.sh:4`: *"**This is the ONE place the digest is produced**; it is never synthesised — the
gate (`gates/L1.3`) prints this exact command when its fixture is absent and refuses to invent one."*
`docs/00` §3: *"**The tier is bound to the weights, not the name.** A hash-verified loadout, fail-closed on
mismatch."*

**`manifestPath`'s own header, `:449`, claims: *"This is the single tag→filesystem-path derivation; every
public method reaches it through `loadManifest`, so guarding here closes the primitive for all of them."*
That sentence is true of the Go binary and false of the appliance.** There is a second derivation of the same
tag→path mapping, written in shell, and it is the one whose output is signed.

### The effect measured

**A) The same symlink `24SEC-9` measures is followed by the provisioning half too** — so pin and runtime agree
on an out-of-root artefact and the whole chain closes green:

```
$ ln -s /tmp/pv62sh/outside store/manifests/registry.ollama.ai
$ OLLAMA_MODELS=/tmp/pv62sh/store provision-loadout.sh evil:latest reason-model T1 gguf
      "digest": "40755fff56576fcb6bec1a1e79932c31cf6dccb7dd66a541ae97602a57274a95",
$ shasum -a 256 outside/library/evil/latest
40755fff56576fcb6bec1a1e79932c31cf6dccb7dd66a541ae97602a57274a95   <-- the OUT-OF-ROOT file
```

The operator gets a signed `T1` loadout entry attesting a manifest that was never in the store, and §1's
measurement shows the runtime then returns `VerifyArtefact == <nil>` for it.

**B) `24SEC-1`'s traversal — closed in Go on 2026-07-24 — is fully open in the shell derivation, with NO
symlink anywhere:**

```
$ printf 'OPERATOR SECRET — never part of any artefact\n' > /tmp/pv62sh3/secret/latest
$ OLLAMA_MODELS=/tmp/pv62sh3/store provision-loadout.sh '../../secret:latest' m T1 gguf
      "digest": "b13eb2090f704075c698f5501ac439f1d2558c6a969111a193f4eeb6d97f347c",
$ shasum -a 256 /tmp/pv62sh3/secret/latest
b13eb2090f704075c698f5501ac439f1d2558c6a969111a193f4eeb6d97f347c   <-- outside the store root entirely
```

**And the parity measurement, which is the point** — the same tag, the same box, the two derivations:

```
GO  manifestPath("../../secret:latest") -> err=inference: refusing tag "../../secret:latest": tag segment ".." is a path-traversal element
SHELL provision-loadout.sh '../../secret:latest'  -> hashed it and printed its sha256 into the loadout
```

The shell derivation reads and hashes an arbitrary operator-readable file anywhere on the box and prints its
sha256 into a signed artefact. There is no `validateTag`, no containment check, no `derivedDir`.

### Why the gate and its mutants both missed it

**`provision-loadout.sh` is used by `gates/` as a FIXTURE PRODUCER and is never a SUBJECT.** Measured:
`gates/L1.3/g13j_boot_seam_loadout_test.go:111` *invokes* it to build a sentinel loadout;
`g13_live_serving_test.go:49` prints it as operator instructions; `g13h_s6_false_refusal_test.go:73` skips
when its output is absent; `gates/provision/g_provision_refresh_dark_test.go:76` reproduces its output SHAPE
by hand. **A tool the gates depend on to construct their world cannot be falsified by them** — every gate that
touches it needs it to succeed, so no gate has any reason to hand it a hostile tag. The four `24SEC` rounds
all censused `services/inference/*.go` and none looked outside Go: `24SEC-6`'s and `24SEC-7`'s "the store
derives exactly two filesystem paths" is a census of **one file**, and `derivedDir`'s header says so in its own
words — *"the only two children of the store root **this file** derives"*. The scope qualifier is accurate and
it is exactly where the second derivation hides.

### Reachability / blast radius

**Higher-reach than §1 and it does NOT need write access to the store.** The `tag` is an argument, and a tag
is the thing that travels — off a model card, a README, a vendor's provisioning note, a copy-pasted command.
`gates/L1.3/g13_live_serving_test.go:49` prints this exact command line to the operator as the remediation
step, so pasting a supplied tag into it is the documented workflow. The operator running it is the trusted
principal (`docs/00` §3), so this is not a privilege boundary — **it is a provenance-integrity boundary**, and
`docs/00` §3 makes the loadout the root of the tier binding.

**Bounded, and I am saying so:** arm B produces a signed entry the *runtime* then refuses (`validateTag` fires
at `Resolve`), so it fails closed at serving — the damage is a content oracle (any readable file's sha256 into
an operator-facing artefact) plus a signed entry that can never load. **Arm A is the serious one**: it does
NOT fail closed at serving, because §1 shows the runtime follows the same links.

### The shape of the fix — a property for the reviewer, NOT code

*The appliance has ONE tag→manifest-path derivation, and the provisioning step and the runtime are both
subject to it.* The reviewer's genuine choice is between (a) making the script call the Go binary for the
derivation, so there is one home rather than two agreeing-by-inspection copies, and (b) gating the two copies
into agreement by effect. **`24SEC-2`'s "one home for the derivation, every caller inherits it" is the
principle already ratified in this unit; this is that principle crossing a language boundary.** The gateable
observation is a PARITY arm and needs no new machinery: for a set of hostile tags, *the script refuses exactly
when `manifestPath` refuses*.

---

## 3. §4b — OPERATOR-LANE QUESTION FOR DAVE (a question, not a lane, not a gate)

**The `24SEC` family has no termination condition that I can find, and I am the sixth consecutive pass to
extend it.**

**Measured lineage.** `24SEC-3`, `-5`, `-6`, `-7`, `-8`, and now `-9`/`-10` were **all filed on 2026-07-31** —
one day — together with builder/reviewer rounds r24–r29 and prover passes 58–62. Every row was generated by
the same move: take the previous row's axis and apply it to an adjacent site. Blob final component
(`24SEC-3`) → manifest final component (`24SEC-5`) → blob ancestor (`24SEC-6`) → manifest ancestor
(`24SEC-7`) → same ancestor, different primitive (`24SEC-8`, hard link) → **manifest ancestor one component
deeper (`24SEC-9`, mine)**. Measured over the last 20 commits: the loop's entire product-code output is
`services/inference/ollama_store.go` (2 commits) plus `core/artefact/{read,open_other}.go` (1 each);
everything else is gate and mutant files.

**This is a generator, not a backlog.** Each fix creates the adjacent site that produces the next row. It will
yield a row per pass indefinitely, each honestly measured, each MED, each costing a full reviewer+builder
round.

**The `docs/00` justification chain, shown as §4b requires.** `24SEC-9` → `24SEC-7` exists → `24SEC-6` exists
→ … → `docs/01` §3 tripwire 5 (no unauthenticated file read; the tag→path derivation stays confined). Tripwire
5 is a `docs/01` construct. Reaching `docs/00` from it goes via §3 *"The tier is bound to the weights, not the
name. A hash-verified loadout, fail-closed on mismatch"* and §1 *"It can be captured; that is a design input,
not an edge case."* **Both reach — so this is not drift in the sense of an ungrounded unit.**

**The question is about the ADVERSARY, and it is a real one.** Every row from `24SEC-3` onward shares one
precondition: **an attacker with write access inside the store root** (`~/.ollama/models`, the operator's own
home directory, on a running box). Re-reading `docs/00` §3 from the file, the adversaries it posits are: a
**captured** box — answer, the SE seal, *"sealed, not readable"*; a **poisoned corpus** — answer, always-on
injection defence; a **mismatched loadout** — answer, fail-closed hash verification. An attacker with live
write access to the operator's home directory on a single-operator appliance is **past the SE seal and past
the operator account** — a position `docs/00` does not posit and, on my reading, does not claim to defend
against.

**So the question for Dave, and I am framing it as a question because §4b says a compressed agent will
confidently misjudge exactly this:** *the `24SEC` generator produces honest, reproducible, defence-in-depth
findings indefinitely, all against the weakest adversary in the design, and it has consumed six consecutive
loop rounds in one day. Is that the right allocation of the loop's attention — or should the family get a
stated termination condition (a declared boundary: "the appliance does not defend the store root against a
local writer; the SE seal is that boundary"), so the rows stop being generated rather than being closed one at
a time?*

**I must disclose that this indicts my own two findings this pass.** `24SEC-9` is the sixth application of
the move; if Dave draws the boundary, it should be closed as declared-out-of-scope rather than built.
**`24SEC-10` is the one I would keep regardless** — it is not on the generator's axis (it is a
two-implementations-of-one-derivation defect, not an adjacent-site defect), and arm B needs no store write
access at all.

**Countervailing, stated fairly so this is not a one-sided case:** `docs/00` §1 says the box *"can be
captured; that is a design input, not an edge case"*, and a captured box handed back is precisely a box whose
store root an adversary has written to. Under that reading the `24SEC` family is squarely in scope and the
generator is doing exactly what it should. **I cannot adjudicate between those two readings — that is why it
is here and not in a lane.**

---

## 4. TRIPWIRES (§3) — checked this pass

| # | Property | Verdict |
|---|---|---|
| 1 | **The seal fails closed** | **GREEN** on its deterministic arms — `gates/provision-dek`, `gates/provision-reopen`, `gates/zeroize-plaintext`, `gates/zeroize-shred` all `ok` in this pass's own suite run. **SE arm unreachable-by-prover** (no SE custody on this box). |
| 2 | **The sandbox denies network by enforcement** | **UNREACHABLE-BY-PROVER — 21st consecutive pass.** Requires LIVE hardware. Last genuinely proven: the L1.2 spike, `docs/00` §6 2026-07-23. **This is itself a standing finding** and is already on the operator's calendar as a hardware day (`BUILD-QUEUE.md:75`). Twenty-one passes is long enough that I restate it rather than let it decay into routine. |
| 3 | **Provenance never launders** | **GREEN, and measured on this pass's own new route.** §1's out-of-root manifest still hashes to the pin compared against it — the tier stays bound to the bytes actually served. No tier promotion by any path I could construct. `gates/verb-cite`, `gates/verbs-substance`, `gates/worthalook`, `gates/guard-output` all `ok`. |
| 4 | **The record is append-only** | **GREEN** — `gates/retraction`, `gates/operator` `ok`. |
| 5 | **No unauthenticated file read on the loopback API** | **PARTIAL — and this pass moves the line.** The tag→path derivation is confined **by NAME** at both derivations (`24SEC-1` held against every traversal shape I threw at the Go side). The **object-resolution** half is closed for symlinks at both final components and at both appliance-derived directories, and **OPEN on four measured routes**: `24SEC-8` (hard link, filed pass 61), and now `24SEC-9`'s three intermediate components. **`24SEC-10` additionally shows the confinement is absent entirely in the provisioning derivation.** |

---

## 5. CLEARED — what I could NOT break

Recorded so the next prover does not re-run these blind, and so "nothing found here" is distinguishable from
"never looked".

- **The blob side has no intermediate-component analogue.** `blobPath` (`:180`–`:187`) joins `blobsDir` with a
  single component (`sha256-<hex>`), so there is no middle for §1's defect to live in. `derivedDir("blobs")`
  plus the `HasPrefix` guard plus `statBlob`'s `Lstat`+`IsRegular` plus `verifyBlob`'s `OpenRegularNoFollow`
  cover the whole path. **§1 is manifest-side only, and that asymmetry is structural, not an untested gap.**
- **`validateTag` held against every traversal shape** — `..`, absolute, leading slash, NUL, separator abuse —
  in the Go derivation. `24SEC-1` is sound where it applies.
- **The r29 fix does what it says.** The `manifests` and `blobs` control arms are refused with `derivedDir`'s
  own refusal text; the at-and-above-root arms still serve. Both directions measured, not assumed.
- **The `case 2` / `default` parse branches genuinely ARE tag-supplied**, so `H-r27-4`'s exemption is correct
  for them. The exemption is *partly* right, which is why §1 is scoped to the defaulted components rather than
  filed as "the exemption is wrong".
- **Tree baseline re-verified independently of the round's own claims:** `just gates` → **52 ok / 1 FAIL**,
  the FAIL being `gates/antipattern` (the expected A03 governance ledger). Consistent with builder r29's
  reported figure.

---

## 6. PROBE CLASSES RUN THIS PASS (§2 — the guard on my own blind spot)

1. **Census a fix's own stated criterion as a specification** (pass 59's law) — applied to `derivedDir`'s
   header. Produced §1.
2. **Test a declared exemption's SCOPE, not its conclusion** (pass 61's law) — applied to `H-r27-4`'s
   "operator-supplied" claim. **This is the probe that found §1**, and it found it by reading the exemption's
   *reason* against `parseTag`'s actual branches rather than arguing with its verdict.
3. **Apply the row's axis to the other members of the census the row itself states** (pass 60's law) — the
   manifest path has five components; the fix visited one.
4. **Count the derivations, not the call sites — ACROSS LANGUAGE BOUNDARIES** (r25's law, extended). The
   four-round census was scoped to Go. Produced §2. **This is the class I would flag as newly productive:
   every prior `24SEC` census stopped at `*.go`.**
5. **Probe the seam between two units owned by neither** (§1 of my brief) — provisioning ↔ runtime. Produced
   §2 arm A and the end-to-end chain.
6. **Fixture-position census of the gate that just landed** — where does every `os.Symlink` in `gates/`
   actually point? Produced the structural "why the gate missed it".
7. **Anti-vacuity control first** — the `manifests` arm was run before the three defect arms, so a refusal
   would read as a verdict rather than a broken fixture.
8. **§4b intent pass, `docs/00` re-read from the file** — including one hypothesis formed and then falsified
   by measurement (§0), and the generator observation (§3).

**NOT RUN, named so the gap is visible rather than silent:**

- `--apply-all` tree-wide mutation sweep. This pass filed rows and did not re-certify the mutant corpus;
  builder r29's own figures (455 swept / 53 units / 1 ROT / 47 MISSING) were **not independently
  re-verified this pass** — I checked the `just gates` baseline only. A prover pass that files two rows is not
  a substitute for the acceptance round's arithmetic check.
- The LIVE arms of tripwires 1 and 2.
- **Ollama's real on-disk `st_nlink` for manifests** — still unverified (Ollama does not run on this box).
  This is a **precondition for `24SEC-8`** and is carried forward for the third pass running; the reviewer
  must close it by measurement before freezing `nlink` as a mechanism.
- `24SCRATCH-P1`'s cross-uid step — **twentieth** consecutive pass. A missing capability, not a to-do.
- **The `case 2`/`default` tag branches under §1's symlink** — I measured the bare-tag case because it is the
  shipped one; the multi-part-tag behaviour is presumably identical but is **reasoned, not measured**, and I
  am flagging it as such rather than stating it.

---

## 7. PROCESS

Two rows appended to `OPEN-FINDINGS.md`, both `OPEN · REVIEWER lane` — routing only; closure is Dave's. One
`OPERATOR` row (§3) framed as a question, per §4b, carrying no lane and no gate. No `Status` set, no existing
row touched, no `gates/` file and no product file written. Work in disposable `/tmp/pv62`, `/tmp/pv62sh`,
`/tmp/pv62sh2`, `/tmp/pv62sh3`; every probe file deleted and the clone verified clean before the tree-wide
`just gates` run.
