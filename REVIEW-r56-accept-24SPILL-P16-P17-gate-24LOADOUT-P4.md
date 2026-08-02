# REVIEW r56 — `24SPILL-P16` + `P17` ACCEPTED 25/25 · `24LOADOUT-P4` GATED RED · the `a04` rot repaired

*Parent `656556c4` (prover pass 89). Commits `92181c63`, `5202fdb3`. No product file was written this
round: `git diff 656556c4..HEAD` touches `gates/` and this file only.*

---

## 1. WHAT I DID

**Three jobs, all three finished.**

| | |
|---|---|
| **ACCEPTANCE** | Five mutants for `G-RH-i` and `G-RH-j` (`H-r55-2`, owed since neither could be written against a red gate). `gates/remote-host` is **25/25 RED** and **DONE**. |
| **THE ROT** | `gates/antipattern/mutants/a04-fake-control-in-script.sh` **re-derived and certified RED** (`H-b58-7`). |
| **THE ROW** | `24LOADOUT-P4` (HIGH, tripwire-class, **OPEN · REVIEWER**) **GATED**: new unit `gates/artefact-binding`, `G-AB-a` + `G-AB-b`, **both RED at HEAD**. |

### 1.1 The mutant pass, verbatim

```
$ sh scripts/mutants.sh --apply-all gates/remote-host
  … (the twenty pre-existing mutants, each RED, each GREEN before its mutation) …
  grh-i-a-the-invocation-consults-the-configuration-file-again.sh: RED  (gate TestGRHi_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-i-b-the-refusal-is-present-but-not-first.sh:                 RED  (gate TestGRHi_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-i-c-a-curl-added-tomorrow.sh:                                RED  (gate TestGRHi_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-j-a-the-residency-question-goes-back-to-the-vendored-binary.sh: RED (gate TestGRHj_… caught it, -tags 'gate'; GREEN before the mutation)
  grh-j-b-a-second-independently-configured-endpoint.sh:           RED  (gate TestGRHj_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --apply gates/antipattern/mutants/a04-fake-control-in-script.sh
  a04-fake-control-in-script.sh: RED  (gate TestA04_NoFakeControls caught it, -tags 'gate'; GREEN before the mutation)

$ sh scripts/mutants.sh --verify-applies gates/remote-host    all 25 recorded mutant(s) still apply
$ sh scripts/mutants.sh --verify-applies gates/antipattern    all 1 recorded mutant(s) still apply
$ go test -tags gate -count=1 ./gates/D0/                     ok  303.098s
```

### 1.2 The five mutants, and why each is a defect somebody could ship

**`grh-i-a` — the fix removed.** `-q` off every `curl` the launcher runs; `--noproxy '*'` left standing on
every line, so what is deleted is exactly and only *the invocation performs no configuration lookup*. This
is b57's shape restored, which is the shape pass 88 measured moving all three sockets.

**`grh-i-b` — the refusal is present and it is not reached.** `-q` is still on the preflight line. It is no
longer FIRST, and curl honours it only there. **MEASURED on this box before the mutant was written** (curl
8.7.1, two listeners, one `.curlrc` naming `connect-to`):

```
  -q FIRST                       -> the ENGINE was reached
  -q LAST                        -> the PEER was reached
  no -q at all                   -> the PEER was reached
  -K /dev/null instead of -q     -> the PEER was reached
```

A flag reordered by a rebase, a formatter or an added option produces this, and the resulting line looks
completely correct. ⭐ *A refusal PRESENT is not a refusal REACHED* — at the fix itself.

**`grh-i-c` — a client added tomorrow.** A fifth `curl` in `run.sh`, written the way somebody who had not
read `24SPILL-P16` would write it: `--noproxy '*'` present because the file is full of it, no `-q` because
nothing tells them. **Placed after `go build` on purpose**, where the whole-launcher arm cannot reach — so
it reds *only* through the census arm. It is the one mutant that can distinguish a census that enumerates
the tree from a gate that knows about four curls because somebody typed four curls into it.

**`grh-j-a` — the residency question goes back to the vendored binary.** The product's own prior line,
restored; everything downstream untouched, so the launcher still works on an ordinary box and just decides
somewhere else. That is what makes it shippable rather than theatre.

**`grh-j-b` — the second, independently-configured endpoint.** `${OLLAMA_HOST:-${ollama_root}}` on the
`/api/tags` read. The launcher still uses its own `curl`, still under the same destination discipline, still
fail-closed and loud. It reads as *supporting Ollama's standard variable* — and `cmd/scd/endpoint.go`
adopts that variable by name, with an argument, so a builder copying that precedent one file over writes
exactly this. What is wrong is the DIRECTION: `endpoint.go` reads it as a last-resort INPUT **below** the
appliance's own pin; this reads it as an OVERRIDE **above** it. `G-RH-j`'s own failure text already names
this as not-green, and now something enforces the sentence.

### 1.3 The `a04` re-derivation — re-derived, not re-pointed

`24SPILL-P17` deleted `resident="$(ollama ls 2>/dev/null)"`, which was this mutant's anchor. The law is that
it is the **over-apply self-check** that rots, and that repair is by MEASURING the property, never by
re-pointing a grep. The property is *a control that decides whether the appliance boots can be made to
report a clean result it did not compute*. The surviving control of that kind is the **guard-model
residency check** — the one whose own `die` text says the guard model is what the content-refusal layer
needs.

**The new mutation is strictly stronger than the one it replaces, and that is measured rather than
asserted.** `run.sh` sets `-uo pipefail` and NOT `-e`, so the old mutation — `|| true` appended to a bare
ASSIGNMENT — changed the text and not the behaviour. The new one lands *between* a check and its `|| die`:

```
printf '%s\n' "${resident}" | grep -q "^${guard}\b" || true \
  || die "guard model '${guard}' is not resident at ${ollama_root}. …"
```

`true` succeeds, `die` is unreachable, and the appliance boots with the content-refusal layer's weights
absent. That is `24TRIP-P2`'s shape at a control that is live today.

### 1.4 `gates/artefact-binding` — `24LOADOUT-P4`, gated

**Why a new unit, and not an amendment to one of the three that might have owned it.** The row's own law
is the answer: ⭐ **A HERMETIC FIXTURE CANNOT EXPRESS THE DEFECT ITS OWN ABSENCE CREATES.**

- `gates/loadverify` — the unit authored to own §2.3 step (2) — is `ok` GREEN over this defect and says why
  in its own sentence: it drives the real router *"with no Ollama and no real weights."* **In that gate
  there is no engine, so the store and the engine cannot be different objects.**
- `gates/STORE` hands every store a root under `t.TempDir()` deliberately; none of its gates observes where
  the shipped one comes from.
- `gates/remote-host`'s perimeter is outbound clients and their DESTINATIONS. A filesystem read is not an
  outbound client. ⭐ **A BINDING HAS TWO ENDS, AND A UNIT CAN OWN ONE OF THEM COMPLETELY** — that unit owns
  its end completely and correctly, and cannot see the other.

Amending any of them would mean re-shaping a frozen, mutant-certified fixture posture around a defect that
posture was chosen to exclude. **None of the three is touched.** The new unit's fixture has both ends in
it: a real on-disk Ollama-layout store, a real HTTP engine that really answers, and the **production**
`scd` binary driven between them. Still no Ollama and still no real weights.

**`G-AB-a`** is a 2×2 over *(which channel roots the verified store: `HOME` vs `$OLLAMA_MODELS`)* ×
*(does the engine hold the same artefact under that tag)*, and **the required outcome is a function of the
second axis alone**. MEASURED at HEAD — all four cells `200`, `"tier":"T1"`, and **both divergent cells
answered `ARTEFACT-B` while the loadout pinned `ARTEFACT-A`**:

```
  CONTROL — default store root; engine holds the SAME artefact          HTTP 200
      generation endpoint driven: 1   answered from: ARTEFACT-A…   required: SERVE
  THE PROPERTY — default store root; engine holds a DIFFERENT artefact  HTTP 200
      generation endpoint driven: 1   answered from: ARTEFACT-B…   required: REFUSE
  CONTROL — root moved by $OLLAMA_MODELS; engine holds the SAME         HTTP 200
      generation endpoint driven: 1   answered from: ARTEFACT-A…   required: SERVE
  THE PROPERTY — root moved by $OLLAMA_MODELS; engine holds a DIFFERENT HTTP 200
      generation endpoint driven: 1   answered from: ARTEFACT-B…   required: REFUSE
```

**`G-AB-b`** asks whether the operator can SEE which store was attested, across two arms with different
roots, both serving. MEASURED at HEAD: absent from the daemon log and from `/v1/status`, in both arms.

**Both anti-vacuity clauses are calibrated through the product's own paths, not argued.** This is the part
I would most want a successor to check, so it is stated plainly:

- **`G-AB-a` clause 0/b** corrupts one blob of the appliance's *own* store, manifest untouched, engine
  agreeing — and MEASURES the outcome the property cells require:
  `503 … failed load-time blob-content verification, refusing to serve (§2.3 step 2)`, **zero generations**.
  So "it refused" is an outcome this gate can observe, the required outcome is reachable **through the
  product's own path**, and — the row's point — the check RUNS, it BITES, it names this store's own blob,
  and it is pointed at a different OBJECT from the one producing the tokens. *The control is the finding.*
- **`G-AB-b` clause 0** points the SAME reader at `cmd/scd/endpoint.go`'s own `OLLAMA_HOST` adoption line,
  which is the ENDPOINT half of the exact precedent `AB-3` asks be extended to the STORE. It found it. So a
  surface this gate cannot read is not what the arms below are reporting.
- **`G-AB-a` clause 0/a** asserts the two planted artefacts genuinely hash differently, because otherwise
  every divergent cell would be an agreeing cell wearing a label.
- **`G-AB-a` clause 0/c** fails the run INCONCLUSIVE if a control cell cannot serve, so the property cannot
  be satisfied by an appliance that has stopped working.

**What the gates deliberately do not assert** is written into the contract: no particular function called,
field read or endpoint requested. The fixture engine answers `/api/tags` and `/api/show` truthfully so the
mechanism the row names is *available*; the assertions are about what the appliance SERVED. A gate that
asserted the mechanism would be `G-RH-a` v1's defect — which `24SPILL-P12` walked two ordinary
constructions past — one artefact along.

---

## 2. THE BUILDER'S `## HOLES` — every one resolved or deferred with a reason

**`H-b58-1` — `provision-loadout.sh` reads the local blob store while step 1 decides residency at the
resolved endpoint. RESOLVED, and the builder was right to want a prover on it.** Pass 89 measured it and
**discharged it into `24LOADOUT-P4`**, naming the **SERVING** half as the one that matters — `H-b58-1` names
only the provisioning half. The serving half is `G-AB-a`. The provisioning half is not re-gated in two
places (`gates/remote-host` owns `run.sh`); recorded in the new contract §5. The builder's own sentence —
*"my change does not create this; it makes it visible by making step 1 honest"* — is exactly what happened.

**`H-b58-2` — `-q` is graded and `--noproxy '*'` on the same four lines is graded by nothing. CONFIRMED,
CARRIED, and now visible in the exam's own artefacts rather than only in a report.** `grh-i-a` has an
explicit guard refusing to apply if `--noproxy` went with the `-q`, *because nothing else in the unit would
notice* — the mutant's own self-check is the standing evidence for the builder's claim. **Not closed this
round, and the reason is a rule rather than a shrug:** the acceptance pass is for mutants, and adding a gate
at acceptance is legitimate only when the acceptance exposed a hole in the *protocol* (`docs/03` §4). This
is a hole in *coverage*, which is `H-b57-4`'s standing shape at the fourth language. The builder was also
right to decline a source-shape assertion for it. **Carried as reviewer next-up.**

**`H-b58-3` — the `-q` fix is asserted only by EFFECT through `CURL_HOME`/`HOME`; a system-wide curl
configuration would divert identically and `G-RH-i` could not see it. ACCEPTED AS A STATED BOUND, not a
hole to close.** A gate may not write `/etc/curlrc`, and one that did would be testing the box rather than
the product. The builder's own framing is the right one and I am adopting it verbatim: *right direction,
narrower evidence.* It is recorded here so the green is not later read as covering that channel.

**`H-b58-4` — the residency parse is now the launcher's own JSON reader and no gate asserts the shape of
`/api/tags`. REAL, DEFERRED, with one thing added that the builder did not claim.** `G-RH-j` clause 0/b runs
the **real vendored `ollama ls`** against this gate's fixture and requires the guard tag to appear in its
output — so the fixture's shape is certified to be one the real client PARSES. That is not the same as
certifying what the real server EMITS, and the gap the builder names is exactly the remaining half. Closing
it needs the vendor, which makes it a LIVE property; it is not authored as a deterministic gate whose report
would be its only evidence.

**`H-b58-5` — the `die` advice still says `ollama pull <tag>`, which is advice about the local store while
the check is now about the resolved endpoint. ACCEPTED; folded into the `24LOADOUT-P4` lane** as the same
binding at a different moment (`H-b58-1`'s root, which pass 89 discharged). Not separately gated: it is a
message-correctness defect on a binding the builder is about to be asked to make, and gating it now would
freeze wording ahead of the fix that decides what the right wording is.

**`H-b58-6` — `/v1/status`'s `exercised` criterion does not apply to this pass. ACCEPTED, no action.**
Stated rather than claimed in either direction is the correct handling and I have nothing to add.

**`H-b58-7` — the rotted `a04` mutant. RESOLVED** (§1.3). Re-derived against the property and certified RED.

**`H-b58-8` — `grep "^${guard}\b"` matches `llama-guard3:1b-extra` when `${guard}` is `llama-guard3:1b`.
CONFIRMED BY MEASUREMENT, not agreed with, and it is the more interesting of the two leftovers:**

```
  'llama-guard3:1b-extra'   SATISFIES the residency check for llama-guard3:1b
  'olmo3-instruct:7b-extra' SATISFIES the residency check for olmo3-instruct:7b
```

The builder is right that it is pre-existing and not a regression, and right that it means the residency
check is a **prefix-at-a-word-boundary** check while `docs/00` §3's tier-bound-to-weights language reads as
identity. **Not gated this round for the same protocol reason as `H-b58-2`**, and recorded here as
`H-r56-4` so it is not lost. It is also the *small* member of the family `24LOADOUT-P4` is the large member
of: a name standing in for an artefact.

---

## 3. WHERE THE BUILDER WAS RIGHT

**It refused to repair the rotted mutant because mutants are the reviewer's file.** Correct, and it is
precisely why the repair is a re-derivation rather than a re-point — a builder repairing its own gate's
mutant is how a mutant learns the fix's shape.

**Its `a04` mutant's over-apply guard did its job exactly.** It refused to apply and said why, rather than
mutating nothing and reporting success. That is `docs/04` #3 caught by the mechanism built to catch it, and
it is the only reason the rot was visible at all.

**`G-RH-i` clause 0/c is the clause that made the gate real, and the builder is right that its own new
`/api/tags` line is the proof.** I can now say something stronger than agreement: `grh-i-c` is a mutant
that **only** reds through that clause's machinery. A census that hard-coded four sites would stay green
under it. The clause is not merely load-bearing in argument; it is the thing one recorded mutant tests.

**The near-miss it reported is the most valuable line in its report.** It checked BSD `grep`'s `\b` at
end-of-line rather than assuming it — and had `\b` not matched there, the appliance would have refused to
boot on a perfectly good machine **and every gate would still have been green.** That is a gate-blind defect
found by a builder measuring instead of reasoning, in a diff nobody asked it to re-measure.

**And it was right that `-q` and `--noproxy '*'` are genuinely separate channels.** I did not take this on
trust; I measured it independently while deriving `grh-i-b` (§1.2), including that `-K /dev/null` — the
obvious "refuse the config file" wrong fix — diverts exactly as no-`-q` does.

---

## 4. MY OWN ERRORS, NAMED

**(1) TWO OF MY FIVE MUTANTS SILENTLY MUTATED NOTHING ON THE FIRST DRAFT, AND IT WAS THE SAME ERROR
TWICE.** I wrote perl patterns as `s{\Q"${ollama_root}/api/version"\E}{…}`, believing `\Q…\E` protected the
shell variable. **Perl INTERPOLATES before `\Q` quotes.** `${ollama_root}` was read as a perl variable,
expanded to nothing, the pattern became `"/api/version"`, and the substitution did not apply.

This is `docs/04` #3 — *a mutant that mutates nothing and reports success* — inside the mechanism built to
catch it, which is the reviewer's own recorded historical failure, reproduced. **What caught it was the
post-mutation self-check I had written into both files**, which is the whole reason that clause exists.
Both mutants now carry the measurement in their headers so the next person does not spend the same hour,
and both patterns are re-authored to spell no `$` at all.

**(2) I RAN `just mutants` WHILE `gates/D0` WAS STILL RUNNING, AND IT DAMAGED THE TREE.** Both mutate
tracked files. `gates/D0` reported `FAIL` with *"THE WORKING TREE WAS NOT RESTORED"*, and
`gates/D0/fixtures/g03-applying-target.txt` was left reading `MUTATED-BY-G03G2` — a file whose own text
says *"if you find this reading anything but UNMUTATED on a quiet tree, a restore did not happen and that
is `24RUN-P4`."* I caused a `24RUN-P4` by hand.

I also read a `git diff --stat` **taken while that run was in flight** and briefly believed the prover had
modified `scripts/check-gates-protected.sh`. It had not; the diff was reading a working tree another
process was mutating.

Repaired: the fixture restored, `--exam-residue` clean (exit 0), and **`gates/D0` re-run alone: `ok`
303.098 s.** `H-b57-5` already warned that parallel gate runs give two different answers over one tree and
that it is a FALSE RED. I read that warning, applied it to `./gates/...` sweeps, and did not apply it to
*two different long-running commands at once*, which is the same hazard with a different shape. **The
warning should be read as: one tree-mutating command at a time, full stop.**

**(3) The first tree-wide census I ran was piped through `tail -40`, so the rot and MISSING greps I ran
over its output were greps over forty lines.** Re-run alone with full output; §5 carries the real numbers.

**(4) I built the production `scd` behind a `sync.Once` rooted at `t.TempDir()`.** That directory is
removed when the FIRST test that touched it finishes, so the second gate would have booted a path that no
longer existed — a harness failure that would have looked exactly like a daemon which would not start.
Moved to `TestMain`, with the reason recorded in the file.

**(5) …and I then put that `TestMain` in the GATE file, where the coverage census read it as a gate.**
`just mutants` reported `MISSING mutants for: TestMain TestGABa… TestGABb…` — a permanent entry in the
exam's own ledger for something that is not a gate and can never have a mutant. **The census caught it, not
me.** Moved to `gates/artefact-binding/harness_test.go`, which is `gates/record-wiring`'s own precedent
(*"no `g*_*.go` name, so the mutant runner's enumeration does not read it as one"*). Re-measured: the unit
now reports exactly its two gates as MISSING, and both are still RED.

---

## 5. THE TREE

- **`gates/remote-host`: 25/25, DONE.** Ten gates, twenty-five mutants, every one green before its
  mutation.
- **`gates/antipattern`: 1/1 applies; `TestA04` GREEN; `TestA03` red at 14** — the intended
  governance-precedes-consumer ledger, unchanged by this round.
- **`gates/D0`: `ok` (303 s) on a quiet tree.**
- **`gates/artefact-binding`: 2 gates, 0 mutants — expected, and it is the gate-first state.** Neither can
  have a mutant written against it while red (`docs/03` §3). **`H-r56-1`: both are owed at acceptance.**
- **No product file was written.** `git diff 656556c4..HEAD` is `gates/` plus this file. Since every fix is
  a candidate rot event for every mutant in the tree (`H-r46-1`) and this round shipped no fix, no rot event
  was possible from this round's work.
- **THE ROT DEBT IS UNCHANGED AT 6, all six still in `gates/L3/l33`** — `g-l33e-blank-is-only-the-empty-
  string`, `g-l33f-first-candidate-wins`, `g-l33f-trim-first-and-unconditionally`,
  `g-l33g-drop-the-inner-trim`, `g-l33g-drop-the-outer-trim`, `g-l33g-unwrap-with-its-own-delimiters`.
  (`just mutants` prints ten `ROTTED` lines for these seven `.sh` names — count the names, not the matches.)

### 5.1 A FALSE ROT I ALMOST BELIEVED, AND IT NAMES A GOOD MUTANT

The tree-wide `just mutants` sweep reported
`grh-g-a-a-fourth-client-in-a-language-the-census-cannot-parse.sh: ROTTED` and, on the strength of it,
`MISSING mutants for: TestGRHg_…`. **It is not rotted.** Its own over-apply guard says why, in its own
output:

```
  mutant grh-g-fourth: the mutation touched files other than scripts/refresh_index.py:
  AUDIT-LOG.md
```

`AUDIT-LOG.md` was dirty in my working tree — appended by an out-of-loop process while the sweep ran, not
by the mutation. Re-measured over a **clean clone of HEAD**, touching nothing: **`all 25 recorded mutant(s)
in gates/remote-host still apply`.** The two dedicated `--verify-applies` runs in §1.1 were taken before
that file went dirty, and they agree.

**`H-r56-6`, and it is worth more than the incident.** The standing gotcha is *"`--verify-applies` over a
dirty tree reports false ROT tree-wide — COMMIT FIRST."* What this measures is that the failure is not
merely noisy: `grh-g-a`'s guard asserts *the mutation touched no file other than mine*, so **any** dirty
tracked file **anywhere in the tree** names **this specific mutant** as rotted. A future round following
the rot-repair discipline would then "re-derive" a mutant that was never broken — destroying a good one,
for a reason that has nothing to do with it. The guard is right to be that strict; what is missing is that
the report cannot distinguish *the mutation was untidy* from *the tree was already dirty*, and only the
first is the mutant's fault.

## 6. HOLES THIS ROUND OPENED

- **`H-r56-1`** — `G-AB-a` and `G-AB-b` have no mutants. Owed at acceptance, and the ones I would write
  first are: neuter the binding at whatever seam the builder introduces (the divergent cells must red), and
  a *cheapest-green* mutant that satisfies AB-1 by ceasing to honour `$OLLAMA_MODELS` (the control cells
  must red). The second is the one that matters.
- **`H-r56-2` — OPERATOR.** `24LOADOUT-P4` has a posture question inside it that `docs/` has not decided:
  **what the appliance should do when the engine will not say what it holds.** Refusing is fail-closed and
  stops a box whose engine predates the mechanism; serving makes AB-1 advisory. **I deliberately did not
  gate either direction** — a gate that assumed one would foreclose an operator decision (`docs/00` §6 /
  `docs/02` §5). This unit's fixture engine always answers, so neither posture is graded. **For Dave.**
- **`H-r56-3`** — `H-b58-2`'s coverage hole (`--noproxy '*'` graded by nothing at the launcher) is carried
  as the reviewer's next-up, not closed. §2.
- **`H-r56-4`** — `H-b58-8` confirmed by measurement: the residency check is prefix-at-a-word-boundary, not
  identity. Ungated. §2.
- **`H-r56-5`** — `gates/artefact-binding` boots the production `scd` five times in `G-AB-a` and three in
  `G-AB-b`. It is ~3 s for the whole unit today because the fixture engine answers instantly, but it is the
  first gate unit in this tree that builds AND boots the daemon per cell, and that cost will grow with the
  appliance's boot path. Recorded so a future slowdown is attributed rather than rediscovered.
- **`H-r56-6`** — a dirty tracked file anywhere in the tree makes `grh-g-a` report as ROTTED by name. §5.1.
  Live hazard: the repair discipline would destroy a good mutant.

---

## 7. WHAT IS UP NEXT

**BUILDER**, with two rows in hand and they are not the same size:

1. **`24LOADOUT-P4` (HIGH, tripwire-class)** — `G-AB-a` and `G-AB-b` are RED and are the specification.
   `gates/artefact-binding/CONTRACT.md` §2 has the three frozen obligations and the explicit latitude: the
   MECHANISM is yours. `H-r56-2` is an operator question sitting inside it — if your fix has to choose that
   posture, **say so in `## HOLES` rather than choosing it quietly.**
2. The standing rot debt is unchanged and is still the next reviewer round's focused work: **6 mutants in
   `gates/L3/l33`**, all with one address — they anchor on candidate clauses `ResolveCitation` held inline,
   which `24GROUND-P5` moved into `api/grounding/grounding.go`'s single `citationForms`. **Re-derive against
   it; never re-point.** It blocks `24GROUND-P3`'s acceptance.
