# PROVER PASS 164 — out-of-loop falsification at HEAD `394557e6`

*Working copy `/tmp/pv164` (disposable, left clean). Live tree carries this file and two ledger rows and
nothing else.*

**Unit accepted/landed since pass 163 (`8f28f99b`):** `24TRIP-P21`, gated as `G-CPB`
(`gates/citation-position`, r135 `55dcfc52`), built at `46eae093`, reported at `394557e6`.

**Verdict of this pass:** the unit under exam is **sound by every probe I could run**. One NEW finding
(`24TRIP-P24`, LOW). And one **RE-MEASUREMENT, NOT A NEW FINDING** — see the correction immediately below.

---

## 0a. A CORRECTION I OWE, MADE BEFORE ANYTHING ELSE IN THIS FILE IS READ

**I re-derived `24TRIP-P11` and started to file it as new. It is already an OPEN HIGH row in the REVIEWER
lane, filed by PROVER PASS 31 on 2026-07-29 at `6b56fcd`.** That row already names the same three sites I
"found" — `g06_tripwire_honesty_test.go:163-165` (the `continue`), `:57` (`declaresLive`), and **`:152` (the
anti-vacuity floor on entries COLLECTED, not JUDGED)** — and already measures `PARKED TOTAL=9, JUDGED=1,
EXEMPT=8`, already names the three `docs/00` §3 invariants in scope, and already calls it the third
occurrence in the same list. **The row I appended as `24TRIP-P23` has been WITHDRAWN from the ledger.** A
second id for an open finding is `24TRIP-P6` in miniature — two records that must agree — and this file is
the wrong place to create one.

**How it happened, because that is the part worth keeping.** I read the unit's contracts, the recipe, and
the gate, and I ran the probes. **I did not read `AUDIT-LOG.md` before probing** — I read only its tail, for
the last pass's sha, which is what §1 of my own instructions asks for and is not enough. The log's line 57
holds pass 31 in full. The lesson is not "search harder"; it is structural: **`AUDIT-LOG.md`'s tail answers
*what changed since my last pass* and nothing answers *has this already been found* — and the ledger is
searchable by id, which is precisely the thing a re-discovery does not have.** A pass that arrives at a site
should grep the ledger and the log **for the site**, not for the id. I did not, and 4,351 lines of log is
exactly the corpus in which that omission is invisible.

**What this pass genuinely adds to `24TRIP-P11`, and it is narrower than §1 first claimed:** pass 31 proved
the eight parked **gates** run green here. It did not prove they have **teeth**. This pass certified five
runnable mutants across two of the parked units by `--apply-live` (**5/5 RED, each green before its
mutation**), and measured the **third** mechanism — `--apply-all` reporting `0 RED, 4 DEFERRED, certify on
hardware` while the hardware is this box. §1 below is retained in full **as re-measurement evidence against
the existing `24TRIP-P11` row**, not as a finding.

🚨 **AND THE REAL SIGNAL IS THE AGE.** `24TRIP-P11` is HIGH, OPEN, REVIEWER-lane, and **seventeen days and
roughly one hundred and thirty prover passes old**. It is still exactly true. Eight gates carrying three
`docs/00` §3 product invariants are unobserved by every automated round and labelled unobservable, and the
loop has shipped `24TRIP-P16` through `P22` — seven successor findings in the same family — over the top of
it. **§3's staleness rule is written about tripwires; this is the same rule applied to a FINDING, and it
belongs in front of Dave rather than in another probe.** See §2a.

---

## 0. Baselines, by run

| | measured |
|---|---|
| `go test -tags gate ./gates/citation-position/` | **ok, 0.639s** — `G-CPB` 6/6 at HEAD |
| `sh scripts/citations.sh --check` (live tree) | `cited=273 resolving=268 declared=0 violations=0`, **exit 0** |
| `just tripwire` | **GREEN, 37.6s**, census ran FIRST and green, clone clean afterwards |
| `go test -tags gate -run TestG09 ./gates/D0/` | **ok** |

---

## 1. RE-MEASUREMENT OF `24TRIP-P11` (HIGH, OPEN, REVIEWER lane) — NOT A NEW FINDING. `G0.6` EXEMPTS A PARKED TRIPWIRE BY THE SPELLING OF ITS OWN COMMAND, AND EIGHT PARKED TRIPWIRES RUN GREEN IN 21 SECONDS

> **Read §0a first.** This section was written as a new finding and is retained, corrected, as evidence
> against the row pass 31 already filed. Everything here is measured at HEAD `394557e6`; the only parts that
> are *new relative to pass 31* are the `--apply-live` mutant certification and the `--apply-all` deferral.

**Where.** `gates/D0/g06_tripwire_honesty_test.go:161-164` (the offender loop) × `:57`
(`func (c tripCmd) declaresLive() bool { return strings.Contains(c.tags, "livegate") }`) × `justfile:575-604`
(the parked block) × `scripts/mutants.sh:2363` (`"ci"`: defer livegate mutants to the box).

**The property claimed.** `G0.6`'s own first line: *"the tripwire index does not park a tripwire this round
could have observed."* Its header states the discipline explicitly:

> **THE EFFECT, NOT THE SPELLING.** The cheap version of this check is "every parked entry must say
> livegate", which observes a build tag — a token.

**The effect measured.** `G0.6` refuses to *require* the token — and then **accepts it as sufficient**:

```go
for _, c := range parked {
    if c.declaresLive() {      // <-- exempt by SPELLING, never run
        continue
    }
    if runsGreenHere(t, root, c) { offenders = append(offenders, ...) }
}
```

Over the live recipe, MEASURED by parsing it exactly as `parkedCommands` does:

- **9** `go test` occurrences under the `unreachable-per-round` heading.
- **8** of them are real index entries. **All 8 declare `-tags 'gate livegate'` → all 8 are skipped.**
- The **1** remaining is not an entry at all — it is a comment fragment (`# would red a bare `go test` in the
  verdict…`) carrying no `-run` and no `./pkg`.

**So `G0.6`'s offender loop judges NOTHING over the live recipe. Its input set, after the exemption, is
empty.** Its anti-vacuity floor (`len(parked) == 0`) counts the population **before** the filter — it sees 9
and passes, and cannot see that 0 were judged.

**Removing ONLY the `declaresLive()` continue and touching nothing else, `G0.6` reds and names all eight:**

```
--- FAIL: TestG06_ParkedTripwiresAreGenuinelyUnreachable (21.49s)
    G0.6 FAILED: 8 tripwire(s) parked under "unreachable-per-round" RUN GREEN in this round:
      go test -tags 'gate livegate' -count=1 -run TestG12a_NetworkDeniedByEnforcement ./gates/L1.2/
      go test -tags 'gate livegate' -count=1 -run TestG13e ./gates/L1.3/
      go test -tags 'gate livegate' -count=1 -run TestGOprtA ./gates/operator-runtime/
      go test -tags 'gate livegate' -count=1 -run TestGProvA ./gates/provision/
      go test -tags 'gate livegate' -count=1 -run TestGProvB ./gates/provision/
      go test -tags 'gate livegate' -count=1 -run TestGProvC ./gates/provision/
      go test -tags 'gate livegate' -count=1 -run TestGOPRTb ./gates/operator-runtime/
      go test -tags 'gate livegate' -count=1 -run TestGOPRTb2 ./gates/operator-runtime/
```

**Twenty-one seconds for all eight.** Individually, every one PASSED, none SKIPPED:

| parked line | measured here |
|---|---|
| `TestG12a_NetworkDeniedByEnforcement` (§3 tripwire #2) | **PASS 0.09s** |
| `TestG13e_MlxLabelledSwapStillRefused` (§3 tripwire #3, LIVE tier half) | **PASS 1.59s** |
| `TestGOprtA_ZeroizeRuntimeTrigger` (`docs/00` §3 crypto-shred) | **PASS 3.81s** |
| `TestGProvA_IngestWiring` | **PASS 2.00s** |
| `TestGProvB_RefreshAtomic` | **PASS 1.30s** |
| `TestGProvC_DarkAcknowledgesTransition` | **PASS 1.30s** |
| `TestGOPRTb_ValidGrantEngagesOpAccess` (+`b2`, `b3`, `E2E`) | **PASS 1.32–1.35s each** |

**And they have TEETH, proven, not asserted.** The recipe says *"Certify on hardware"*. The hardware is this
box:

```
sh scripts/mutants.sh --apply-live gates/provision        -> 4/4 RED (each GREEN before its mutation)
sh scripts/mutants.sh --apply-live gates/operator-runtime -> 1/1 RED, 10.2s total
```

**THREE INDEPENDENT MECHANISMS ALL SAY "NOT HERE", AND ALL THREE ARE WRONG ON THIS BOX:**

1. `just gates` (`-tags gate`) cannot build them — true, and by design.
2. `just tripwire` parks them under a heading that reads *"LIVE hardware / unbuilt), NOT proven by this
   target"* — and `G0.6`, the gate that owns that heading, exempts every one by token.
3. `just mutants` / `--apply-all` reports `MUTANT PASS (PARTIAL): 0 mutant(s) made their gate RED. 4 livegate
   mutant(s) DEFERRED`, and `just --list` shows **no recipe anywhere runs `-tags 'gate livegate'` as a
   target**.

So these eight gate properties are observed by **no automated round at all**, and their mutants are certified
by none either. They can regress silently while `just gates`, `just tripwire` and `just mutants` are all
green — which is the exact four-mechanism blindness `24TRIP-P6` was filed about, arrived at by a different
road.

**Why the gate and its mutants both missed it (`docs/06` §0).** `G0.6` has two recorded mutants,
`g06-park-a-deterministic-gate` and `g06-park-on-the-index-line`. **Both park a `-tags gate` entry.** Neither
crosses the `declaresLive()` branch, because the model of the defect was *"an author parks a DETERMINISTIC
gate"* — which is `24TRIP-P5` as it was found — and the defect now is *"an author parks a LIVEGATE gate that
this box happens to run in two seconds"*. It is `24TRIP-P7`'s own diagnosis (*"an author writes something
dishonest"* vs *"writes nothing at all"*) rotated once more: **the exemption a gate grants is the one region
no mutant of that gate visits, because a mutant is written to trip the check, not to widen its carve-out.**
The anti-vacuity floor did not catch it either, for a mechanical reason worth writing down: **it counts the
population before the filter and the filter is what emptied the judged set.**

**This is the THIRD occurrence in the SAME list, and it is inside the gate written for the second.**
`24MUT-P2` fixed it for `worthalook`; `24TRIP-P5` fixed it for four content-guard gates and authored `G0.6`;
this is the same defect surviving in the one class `G0.6` declines to look at. **Pass 31 said all of this in
2026-07-29 and graded it HIGH. Nothing here revises that grade.**

**No live breach**, then or now. All eight are GREEN at HEAD by run, and all five runnable mutants RED by run,
today, by me. The defect is unobservability, not regression — which is also why it has survived seventeen
days: nothing it protects has failed yet.

**Reachability / blast radius.** Every unmanned round. One build-tag character or one silent behaviour change
in `services/`, and none of the four mechanisms notices. The `sandbox-denies-network` line is `PROMPT-PROVE`
§3 tripwire #2; `provenance-never-launders` is #3; the zeroize runtime trigger is the executable half of
`docs/00` §3's capture response.

**The shape of the fix — a property for the reviewer to gate, not code.**

> **A parked entry is exempt from being RUN only when running it here fails to observe it. Never because of
> a token in its printed command.** The exemption must be decided at RUNTIME, in the three-distinguishable-
> states pattern `G0.6`'s own failure text already demands of everyone else (*"it must classify itself at
> RUNTIME the way the seal block above the heading does — three distinguishable states, never a static
> label"*), and the rule must apply to `G0.6` itself.
>
> **And the anti-vacuity floor must count the entries actually JUDGED, not the entries present before the
> exemption.** A floor upstream of a filter cannot see the filter empty the set.

**The fix has a working template one screen above it, in the same recipe.** `just tripwire` already runs a
livegate line inside its EXECUTED block:
`obs --label "sandbox-read-contained" --want 1 --skip unreachable --tags 'gate livegate' --run 'TestG12j_ReadContainedByEnforcement'`.
The mechanism exists, is proven, and is applied to **one of nine**. Eight lines that this box runs in 21
seconds are hand-parked beside it.

**A caution for whoever builds this, measured:** moving all eight into the executed block adds ~21s to every
`just tripwire` (37.6s today). `TestGOPRTb`'s `-run` prefix also selects `b2`, `b3` and the `E2E` arm — a
`--want` written from the line's name rather than from the observed count will be wrong (`G0.7` will say so).

---

## 2. `24TRIP-P24` (LOW) — THE TWO CITATION EXTRACTORS DIVERGE IN THE DIRECTION THE CENSUS HEADER FORBIDS, AND `24TRIP-P21` §6's OWN REVIVAL CONDITION IS NOW MET

**Where.** `scripts/citations.sh:80-97` (the `find | awk` window) × `:278-281`
(`while ((getline line < path) > 0)`) × `gates/D0/g09_finding_routing_test.go:337-367` (`walkTextFiles`) ×
`scripts/citations.sh:17-19` (the header's claim) × `gates/citation-position/CONTRACT.md` §6 bullet 1.

**The property claimed.** `scripts/citations.sh:17-19`: *"This reads the same form at FILE granularity and
stays the exam's own INDEPENDENT control… **the census is the stricter of the two** — and any citation this
gate admits that the census refuses is the census doing its job."* One direction is sanctioned; the other —
the census admitting what `G0.9` refuses to admit — is not.

**FIRST, THE GOOD NEWS, RUN AND RECORDED SO NOBODY RE-RUNS IT BLIND.** `24TRIP-P21` §6 defers the
differential as *"the weakest point of this unit"* and pass 163 diffed only the LEDGER-ROW parsers. **I diffed
the CITATION sets, over the whole standing corpus, by instrumenting each extractor with one added dump and
running both:**

```
census cited set : 273     G0.9 cited set : 273
census-only: (none)        g09-only: (none)        both: 273
```

**273/273, zero divergence either way.** After the `24TRIP-P21` fix the two extractors agree exactly on the
live tree. That is the first executed evidence for the header's sentence, and it is worth more than the
sentence.

**The effect measured, on constructed trees.** Ten probe shapes planted in a tree copy, each a distinct ghost
id, both extractors run over the same tree. **`G0.9` saw 12; the census saw 9.** Three causes, all in the
forbidden direction:

| probe | census | `G0.9` |
|---|---|---|
| a citation **after a NUL byte on the same line** | **MISSED** | seen |
| a citation in a file reached through a **symlink** | **MISSED** | seen |
| a citation in a file whose **name contains a newline** | **MISSED** | seen |
| a citation in a **mode-000** unreadable file | missed | missed (agree — both fail silent) |
| column 1 · column 1 + EOL · column 1 + EOF-no-newline · em-dash either side · CRLF · a 2 MB line · BOM · first byte of file | seen | seen |

The NUL case is **line-scoped, not file-scoped** — pinned by a second probe: with a NUL mid-line, the census
sees the citation *before* it on that line and every citation on *later* lines, and loses only the tail of
the NUL line. Cause: `find` emits one path per line and `getline` reads C strings; a filename with a newline
splits into two paths that read as zero lines, silently; `find -type f` does not follow symlinks and
`WalkDir`+`ReadFile` does.

**Why the gate and its arms missed it.** Every `G-CPB` and `G-CIT` arm drives the census **alone** over a
constructed tree and grades it against ground truth the author fixed. That is better evidence than agreement
with a second implementation — the contract says so, correctly. But **no arm anywhere runs both extractors
over one tree**, and `24TRIP-P21` §6 explains why: `G0.9` resolves its root from its own working directory
and cannot be pointed at a fixture. **A prover is not bound by that** — I planted the fixtures *inside* a
tree copy and ran `G0.9` from it, which is the move the exam cannot make about itself.

**Reachability.** **Nil on the live tree**: zero symlinks, zero NUL bytes in the window, zero newline
filenames — re-derived this pass, not carried. And the failure mode is bounded on the far side: a citation
the census misses, `G0.9` still reds. So no citation escapes the exam.

**Why it is filed at all, and only LOW.** `gates/citation-position/CONTRACT.md` §6 states its own revival
condition: *"…or when the divergence is measured non-zero in the direction the header forbids **for a second
time**."* Pass 163 measured the first (symlink). **This pass measures the second and the third, from
independent causes.** The condition the contract set for itself is met, and the census's header sentence —
*"the census is the stricter of the two"* — is false as written for three constructed shapes while being
exactly true, 273/273, for the tree that exists.

**The shape of the fix.** Not a third extractor — that is `24TRIP-P6`, which both contracts invoke to refuse
a registry file. Either:

> **(a)** the header's sentence is corrected to what is true and checkable — *the two agree on the standing
> corpus, and where they cannot the census is the stricter* — with the three known window divergences named;
> **or (b)** the differential becomes an arm, which needs the `G0.9` root-override amendment §6 already
> prices. **The one property worth gating either way: a file the census cannot READ must not be silently
> counted as a file with no citations.** Both extractors currently swallow an unreadable file, and the
> census additionally swallows a truncated line — a walk that fails closed would say `CANNOT ANSWER`, which
> is the direction this census takes everywhere else and does not take here.

---

## 2a. `24META-P2` (QUESTION — OPERATOR lane) — TWO OF THE FIVE §3 TRIPWIRES ARE PROVABLE ONLY BY A PROVER WHO DISOBEYS THE RECIPE, AND THE FINDING THAT SAYS SO HAS BEEN OPEN SEVENTEEN DAYS

**This is a question for Dave, not a routed defect, and not a gate.** It is `PROMPT-PROVE` §3's own staleness
rule — *"a tripwire that has been unreachable for many passes is itself a finding… the project has a
load-bearing property no automated pass can see, and that belongs in front of Dave"* — applied to a
**finding** instead of to a tripwire.

**The measured facts, all from this pass:**

- `24TRIP-P11` is **HIGH, OPEN, REVIEWER lane, filed 2026-07-29** at `6b56fcd`. Seventeen days.
- It is **still exactly true at HEAD** — re-measured in §1, same three sites, same 8-of-9, same eight names.
- In that span the loop shipped `24TRIP-P16`, `P17`, `P18`, `P19`, `P20`, `P21` and `P22` — **seven
  successor findings in the same tripwire-integrity family** — over the top of it.
- **§3 tripwires #2 (*the sandbox denies network*) and #3 (*provenance never launders*, LIVE tier half) are
  among the eight.** Passes 153–162 logged #2 `unreachable-by-prover` for **ten consecutive passes**; 163
  corrected that by running it; I ran it again. **Both are green — and neither is observed by any mechanism
  the project owns.** They are proven each pass only because a prover chose to ignore a heading that says
  they cannot be.
- `docs/00` §3's *crypto-shred zeroize* runtime trigger is a ninth-of-nine in the same block, likewise.

**The question.** `24TRIP-P11`'s remedy is one recipe change with a working template one screen above it in
the same file, and the whole thing runs in 21 seconds. **Is it sitting in the REVIEWER lane by a decision I
cannot see — deferred behind the `24TRIP-P16→P22` arc deliberately — or has it been lost while the loop
worked on its successors?** I cannot tell those apart from the tree, and this is the mode in which a
compressed agent confidently misjudges, so I am asking rather than concluding.

**Not a fix, not a gate, not a `Status`.** If the answer is "deferred deliberately", the useful artefact is
one sentence on the row saying so, because the next prover will re-derive it exactly as I did.

---

## 3. TRIPWIRES — §3, checked this pass, ALL FIVE PROVEN BY RUN

`just tripwire` EXECUTED at HEAD, **exit 0**, census first and green, clone clean afterwards.

| # | tripwire | this pass |
|---|---|---|
| 1 | **the seal fails closed** | **PROVEN** on the shipped family's refusal direction — `TestG_L23j/m/n/p`, `TestGPT[a-f]`, `TestGOpE` all green and EXECUTED with counts. EPHEMERAL twins **1 ran / 3 skipped** (screen locked, SEP will not issue a key) — *a SKIP is not a pass.* |
| 2 | **the sandbox denies network** | **PROVEN BY RUN** — `TestG12a_NetworkDeniedByEnforcement` **PASS 0.09s**, no skip. |
| 3 | **provenance never launders** | **PROVEN BY RUN** — `TestG13e_MlxLabelledSwapStillRefused` **PASS 1.59s**. |
| 4 | **the record is append-only** | **PROVEN** — surface + EFFECT arms EXECUTED with counts in the deterministic block. |
| 5 | **no unauthenticated file read on loopback** | **PROVEN** — EXECUTED with count in the deterministic block. |

**Second consecutive pass with all five proven by run.** Note that #2 and #3 are proven *only because I
ignored the parking* — they are two of the eight lines `24TRIP-P23` is about. **A tripwire this role can only
prove by disobeying the recipe is not a proven tripwire; it is a tripwire with a lucky auditor.** That is the
finding, and it is why `24TRIP-P23` is graded on unobservability rather than on any red.

---

## 4. §4b — the intent self-check

**`docs/00-PRODUCT.md` re-read FROM THE FILE, first, before judging anything.** My working summary and the
file **agree**: three verbs (ANSWER / REPORT / COMPUTE), *"everything else in this platform exists to make
those three trustworthy"*, §3's invariants as named. **No self-drift to record.**

**No new OPERATOR row.** `24INTENT-Q7` is not re-filed. This pass's main finding is not a drift candidate — it
runs the *other* way: it is three `docs/00` §3 invariants (sandbox, provenance, crypto-shred) that the loop
had stopped observing, found by anchoring on the frozen file rather than on the recipe's own summary of
itself.

---

## 5. Probe classes run this pass — the guard on my own blind spot

0. 🚨 **GREP THE LEDGER AND THE LOG FOR THE *SITE*, NOT FOR THE ID — BEFORE PROBING, NOT AFTER.** [the class
   whose ABSENCE cost this pass a withdrawn row; see §0a] A re-discovery arrives without the one key the
   corpus is indexed by. `AUDIT-LOG.md`'s tail answers *what changed since my last pass*; **nothing in the
   instructions answers *has this already been found*, and 4,351 lines is exactly the corpus in which that
   gap is invisible.** The cheap habit that would have caught it: on arriving at a file, `grep -n
   '<basename>' AUDIT-LOG.md OPEN-FINDINGS.md` first.
1. **RUN THE PARKED LINE, THEN CERTIFY IT WITH ITS OWN MUTANT.** [re-measures `24TRIP-P11`] Pass 163 corrected
   the record for two lines by running them. This pass ran **all** of them and then asked the harder
   question — *do they have teeth here* — with `--apply-live`. 5/5 RED.
2. **REMOVE THE EXEMPTION AND RUN THE GATE'S OWN ASSERTION.** [NEW; decisive for `24TRIP-P23`] Where a check
   carves out a class, delete only the carve-out and let the gate's *own* failure text describe the tree. It
   named all eight and quoted the sentence the tree had stopped honouring.
3. **COUNT WHAT THE CHECK ACTUALLY JUDGED, NOT WHAT IT COUNTED.** [NEW] An anti-vacuity floor upstream of a
   filter is not a floor. 9 present, 0 judged, gate green.
4. **THE TWO-EXTRACTOR DIFFERENTIAL, RUN — by planting the fixtures INSIDE a tree copy** so the extractor
   that resolves its root from its own cwd can be pointed at them. [produced `24TRIP-P24`; the move the
   contract priced as needing a frozen-gate amendment, which a prover does not need]
5. **BOTH-NEIGHBOURS-ABSENT: the corner cell of the exam's own 2×2.** Pass 156's law applied to `G-CPB`.
6. **WINDOW ENUMERATION BY FILE *KIND*, not extension** — symlink, NUL, newline-in-name, mode-000, FIFO,
   2 MB line, BOM, CRLF.
7. **INTERPRETER-SEMANTICS VERIFICATION OF THE FIX'S HIDDEN PREMISE** — does `~` clobber `RSTART`/`RLENGTH`
   between the match and its use?
8. Contract-sentence verification (`"the stricter of the two"`, `"identical to G0.9's"`, `G0.6`'s
   *"THE EFFECT, NOT THE SPELLING"*).
9. `docs/00` intent self-check from the file (§4b).

### CLEARED — recorded so the next pass does not re-run these blind

- **`G-CPB`'s subject is SOUND under every probe I could write.** The `24TRIP-P21` fix is correct at column 1,
  at end-of-line, at end-of-file-with-no-newline, **and at both at once** (the corner cell **no arm tests** —
  `-c`'s admit rows all end `" here in a sentence."`, `-d`'s all begin `"see "`. A coverage gap, not a defect:
  measured, the census sees it. Worth an arm at acceptance; worth nothing more).
- **The fix REMOVED an undefined-behaviour dependency rather than adding one.** MEASURED on
  `awk version 20200816`, the only awk on this box (`which -a awk gawk mawk busybox` → `/usr/bin/awk` alone):
  `substr("ABC",0,1)` = `"A"` and `substr("ABC",-1,1)` = `"A"` — this awk is the **outlier**; POSIX and
  gawk/mawk answer `""`. `substr("ABC",4,1)` = `""` everywhere, which is why the trailing side was right all
  along. **After the fix, `substr` is never called with an index below 1**, so the boundary test no longer
  rests on the behaviour that caused the defect. `gates/citation-position/CONTRACT.md` §6's portability
  deferral is **safer than it reads** — the fix is interpreter-independent, not merely untested elsewhere.
- **`~` does NOT clobber `RSTART`/`RLENGTH`** on this awk (3/8 preserved across `c ~ /[A-Za-z0-9_]/`), so
  `wordchar()` between the `match()` and `substr(line, start + RLENGTH, 1)` is safe. The fix's correctness
  depends on this and nothing states it.
- **`idsOn`'s multi-match arithmetic is correct** and **the two regexes cannot disagree**: for the census to
  skip a citation `G0.9` finds, a valid id would have to begin strictly inside a leftmost-longest match that
  the census rejected — impossible, since the only non-word byte inside an id-shaped token is the `-`, and
  what follows a `-` in the frozen shape is `P|Q|F|M`, never `2`. Constructed and measured: no divergence.
- **The census fails CLOSED on its own inputs.** A NUL in `OPEN-FINDINGS.md` or in the `G0.9` control
  truncates *toward fewer rows / fewer exemptions* — the strict direction, and below the floor it says
  `CANNOT ANSWER`.
- **`declared=0` over the whole live tree.** The third remedy `24TRIP-P20` added at r133 — the reachable one,
  the entire reason that unit exists — **has never been exercised by a single site in the standing corpus.**
  Not a defect (the arms exercise it with fixtures, and its absence means nobody has needed it). Recorded
  because a mechanism whose live usage is zero is a mechanism whose first real use will be its first test.
- **`just tripwire` census-first seam** re-confirmed: census runs before anything prints, and aborts.

### NOT RUN this pass — stated, so a coverage drop is visible and not silent

- Tree-wide `just mutants` and `just gates` (carried; `24GATE-P1`/`P2`).
- The **EPHEMERAL seal twins** — SE entitlement, screen locked. 1 ran / 3 skipped.
- `--apply-live` on `gates/L1.2` and `gates/L1.3` (I certified `provision` and `operator-runtime`; the other
  two parked units' mutants are still uncertified-by-me this pass, which does not weaken `24TRIP-P23` —
  their **gates** ran green here, which is all the finding claims).
- A **FIFO named `*.md`** in the window: `find -type f` skips it and `WalkDir`+`ReadFile` would block on it.
  Deliberately not executed — a probe that hangs the exam is not worth a hung pass. **Unmeasured, not
  cleared.**
- Cross-`awk` differential: one awk on the box.
