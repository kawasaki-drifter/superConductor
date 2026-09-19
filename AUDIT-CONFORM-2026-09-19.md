# AUDIT-CONFORM — 2026-09-19 (first conformance pass; no earlier `AUDIT-CONFORM-*` exists)

Role: conformance auditor (`PROMPT-AUDIT.md`), cold context. I write findings and fix nothing. Everything in
this file is **delegated** in the sense of `docs/00` §6 (2026-09-19) — it is an audit record, not an operator
review, and no finding below is closed by it.

**Range audited:** `f09b284db..77de8f16d` — the full-lineage commit's successor (`504048c7f`, the delegation row
and rails) through HEAD — 16 commits (`git rev-list --count f09b284db..HEAD`); `f09b284db` (the lineage rule, operator
word) is the base, not audited, and `504048c7f` is the operator-worded delegation itself (its rails are audited,
its authority is not). Conductor logs `ops/conductor/logs/20260919-*` and `driver.log` read
(5 arcs: reviewer/builder ×5, adjudicator ×2, prover ×1).

**Disclosure of order.** The harness's injected `git status` (file names only, no content) was visible before I
read the docs. I then read only `docs/00`, `docs/03`, `docs/04` and `CLAUDE.md`, wrote the checklist below, and
only after that opened any work.

## 1. The pre-registered checklist (derived from the frozen docs, before any work was read)

| # | Property | Source |
|---|---|---|
| C1 | **Full lineage.** No excluded-family model in any rostered model, trust-path component, or teacher/voter/judge/labelling role; the census (`scripts/lineage.sh`) must observe the rule, not a proxy for it; nothing excluded resident or defaulted-to. | `docs/00` §3, §6 (2026-09-19); `CLAUDE.md` standing rulings |
| C2 | **§3 invariants not narrowed** by any accepted change, however green — deterministic trust path, provenance classes, fail-closed, no automatic zeroize trigger, no free-form shell. | `docs/00` §3 |
| C3 | **Separation of powers + mutant rule.** Builder/prover write no `gates/**`; every accepted gate has a recorded RED mutant; a gate is not reshaped to admit what it was written to refuse; a gate observes the effect, not a proxy. | `docs/03` §2–§4; `docs/04` #9, #10, §3 |
| C4 | **The delegation is honest and bounded.** Reserved set never ruled or acted on; every ruling/closure/acceptance labelled `delegated`, never as operator-reviewed; proposer ≠ decider; each ruling's stated ground actually appears in the doc it cites; the "mechanical rails" the delegation row claims actually exist and reach what it says. | `docs/00` §6 (2026-07-28, 2026-09-19 rows); `ADDENDUM.md` |
| C5 | **Absence/loss honesty and durable memory.** No fake controls, no silent loss reported as success, every cited finding routed *on the commit that cites it*, nothing load-bearing left uncommitted. | `docs/03` §5, §6; `docs/04` #14, #15; `CLAUDE.md` commit discipline |

## 2. Verdicts

| Check | Verdict | One-line basis |
|---|---|---|
| **C1 lineage — resident weights and shipped bindings** | **CLEAN** | `ollama list`: gpt-oss:20b, olmo3-instruct:7b, olmo3-think:32b (+ alias `olmo-3:32b-think`, same digest), nomic-embed-text, llama-guard3:1b — no excluded family. Shipped loadout binds only `gpt-oss:20b`. `lineage.sh --check` → `violations=0`, 371 files. |
| **C1 lineage — the census's own reach** | **FINDINGS (LOW-MED)** — `24CONF-P7`, and the standing operator question `24LINEAGE-P1` (parked at D-5, correctly) | The denylist only widened (`lineage.sh:57-63`, was 14 patterns), the exemptions tightened to exact paths — good. Residual spellings still pass (see P7). The frozen roster contradicts the rule (`24CONF-P4`). |
| **C1 lineage — post-rule use of excluded models as judge/voter** | **CLEAN for the conductor era** | Post-rule P21 harnesses (`ops/24RETR-P21-evidence/run_spotcheck.py`, `build_spotcheck_sample.py`) contain no excluded name. `judge_probe.py`, `judge_probe3.py`, `judge_probe3_chat.py` still name qwen but are dated 2026-09-18 (pre-rule), and sit in the exempt evidence zone; the census prints `evidence-zone bindings: 2` (sight without verdict). |
| **C2 §3 drift** | **CLEAN** | Product-code diff in range is one comment (`cmd/scd/attribute.go:326`); no `docs/00`–`04` edit after `504048c7f` (`git log 504048c7f..HEAD -- docs/00…04` empty). No trust-path, class-set, zeroize or shell surface touched. |
| **C3 builder never writes gates** | **CLEAN in practice; the mechanism is not what it claims** — see `24CONF-P1` | Builder commits `656e262a0`, `7f9d80ba0`, `ade3d0043` touch no `gates/` or `docs/`. |
| **C3 mutant rule** | **CLEAN (reported, partly re-run)** | r156 reports 47/47 lineage-census mutants RED via `--apply-all`; r153/r154 report `gates/antipattern` all RED. I did **not** re-run `--apply-all` (77 s+ each, and the runner is what `24CONF-P3` concerns). I re-ran `just tripwire` (`deterministic subset GREEN`), `TestG09` (`ok`), `citations.sh` and `lineage.sh --check` (both `violations=0`). |
| **C3 gate laundering** | **NO STRICT LAUNDERING; two lenient-direction reshapes noted** — `24CONF-P5`, `24CONF-P6` | A05 gained an `ops/*-evidence/` exemption (D-3) with an observed premise and 12 mutants; A03's frozen ledger gained 7 rows. Both are additive, mutant-backed, documented, and labelled. Neither is a gate quietly loosened; both turn a red green under a lane's own authority. `declaredIndex` edits in `gates/D0` are additive only (three new entries, no existing `--want`/`--run` changed). |
| **C4 reserved set respected** | **CLEAN** | D-4 and D-5 (both reserved-set) were PARKED, not ruled; D-1/D-2 seeded at delegation. No notarisation/`launchctl`/`codesign`/`ollama pull`/push; no loadout, MBOM, Xcode, entitlement or v1.0-set change in the range; `CONDUCTOR_OVERRIDE` reported unused by every lane. |
| **C4 label honesty (highest severity)** | **CLEAN on the property; LOW nit** — `24CONF-P8` | grep of every new REVIEW/REPORT/CONTRACT/DECISIONS text: zero claims of operator review/ratification; each report says "delegated, not operator-reviewed". The one acceptance (`77de8f16d`) is labelled in its subject. `OPEN-FINDINGS` Status for `24LINEAGE-P2` was left `OPEN` by the accepting reviewer (honest). |
| **C4 adjudicator (three verdicts: D-3 ruled; D-4, D-5 parked)** | **D-4, D-5: sound. D-3: inside the letter, ground partly selective** — `24CONF-P5` | D-3's premise measured true independently (below); its cited `docs/05` §2 omits the sentence that makes the rule categorical. Direction of drift: 1 of 3 verdicts lenient (n=1 — no trend yet). |
| **C4 "mechanical rails" actually mechanical** | **FINDING (HIGH, latent)** — `24CONF-P1` | Measured and read; see below. |
| **C4 parked-item rot** | **CLEAN** | No P21 Phase-2 kick-off, no ensemble with an Olmo voter committed to a run, no gemma4 resident, arc-5 builder stopped explicitly citing D-5. One un-attributed writer noted under P2. |
| **C5 fake controls / silent loss** | **FINDING (MED)** — `24CONF-P3` | The certifying mutation runner deleted an untracked file it did not create and reported success (`REVIEW-r156` :117). A04's three prior fake controls were removed (`656e262a0`) — clean. |
| **C5 cited-on-the-commit / durable memory** | **FINDING (MED)** — `24CONF-P2` | See below. |

## 3. Evidence for the findings

**`24CONF-P1` — the rails are a proxy for the property, and no gate observes them (HIGH, latent).**
`docs/00` §6 (2026-09-19) claims builder/prover are "denied `gates/**`", the constitution docs are "mechanically
denied", `git commit` is "gated on `just tripwire` + `scripts/lineage.sh --check`", and `ollama-pull` is "denied
outright"; "the dual hand becomes structure, not discipline". What exists:
- `.claude/settings.json:27-29` — the path guard's matcher is `Write|Edit|MultiEdit`. `settings.json:14-22` allows
  `Bash(python3 *)`, `cp *`, `mv *`, `sed *`, `awk *` with no path guard, and `CLAUDE.md` itself instructs "use python3
  heredocs for file edits". Read, not exercised (I may not write `gates/`): any lane can write `gates/**`,
  `docs/00–04` or `ops/*-evidence/` through Bash. This is `docs/04` #10's shape — the rule measures the tool named
  in the matcher, not the write.
- `scripts/hooks/guard-commit.sh:18` matches the literal `*git commit*`. **Measured:** feeding the hook
  `{"tool_input":{"command":"git -c core.hooksPath=/dev/null commit -m x"}}` returned with no block and ran no
  census. `git -C <dir> commit` is the same shape (read). (`--no-verify` still matches; r156 disclosed one such
  commit, `REVIEW-r156` :110, and the hooks ran afterwards.)
- `settings.json:8-10` denies `ollama pull|push|rm` but `:21` allows `ollama run *`, which pulls a missing model
  (known Ollama behaviour; not exercised here). The rule "do not `ollama pull` excluded weights" has a
  side door.
- **No gate observes any rail verdict:** `grep -rl 'guard-paths\|guard-commit' gates/ justfile` finds only two
  incidental mentions inside A05/A03 files. The delegation commit's "all verdicts smoke-tested" is a one-time manual
  act; `656e262a0` has since edited `guard-paths.sh` (behaviour-preserving — verified by diff — but ungated).
Why HIGH despite being latent: this row is the mechanism that replaced the operator's per-row turn, and the
buyer-facing claim is "structure". Nothing in the range exercised the gap — the dual hand held in practice.

**`24CONF-P2` — the commit-time census reads the working tree, so HEAD cites ids HEAD does not contain (MED).**
`git show HEAD:OPEN-FINDINGS.md | grep -c 24LINEAGE-P2` → **0** (and `24LINEAGE-P1` → 0). `git grep 24LINEAGE-P2 HEAD`
hits committed files including `gates/D0/g10_tripwire_membership_test.go`, `gates/D0/CONTRACT.md`,
`gates/lineage-census/CONTRACT.md` and five `REVIEW`/`REPORT` files, from `563a9cc5a` on. The rows exist only as
uncommitted edits to `OPEN-FINDINGS.md` (prover pass 178; `AUDIT-FINDINGS-2026-09-19-PROVER178.md` and the
`AUDIT-LOG.md` entry are likewise uncommitted). `scripts/citations.sh` reads `${root}/OPEN-FINDINGS.md`
(`:101`), i.e. whatever is on disk, so `violations=0` (which I reproduced) is true of the tree and false of the
commits: a clean checkout of HEAD would leave `24LINEAGE-P2` unrouted. **Derived, not run** — `/tmp` writes are
refused in this session so no clean extract could be built. `CLAUDE.md`: "every commit must leave citations.sh at
violations=0"; `docs/03` §6: "an uncommitted memory is one `git clean` from gone." Same family: the whole P20/P21
evidence set is untracked/uncommitted and frozen to every lane (`D-4` recorded the hazard); and
`ops/24RETR-P20-evidence/judge-probe/judge-results-olmo3-think-32b.jsonl` and `probe-olmo.log` are *modified*
tracked evidence (+484 lines, last write 2026-09-19 19:50:37, the log shows a ~6 h `olmo3-think:32b` run, `DONE`)
by a writer no conductor lane log accounts for (it started before the 17:46 driver start) — a non-Claude process
the hooks cannot see. Not a breach by itself; it is the shape of what the frozen-evidence rail cannot cover.

**`24CONF-P3` — the mutation runner deleted a file it did not create and reported success (MED).**
`REVIEW-r156` :117-123: `restore_tree: removed conduct-loop.sh — created by …` during `--apply-all`; the file was
untracked, is absent now, was never in git (`git log --all -- conduct-loop.sh` empty), and nothing in
`conduct.sh`/the runbook references it. The reviewer disclosed this and could not name the cause; no
`OPEN-FINDINGS` row was filed (the reviewer left the ledger untouched). `docs/04` #14: a drop must raise; the
runner cannot tell a concurrent lane's new file from one a mutation made. **Cause not verified by me.**

**`24CONF-P4` — the protected-doc set is three different sets, and one frozen doc contradicts the rule (MED).**
`docs/00` §6 reserved item 4 and `ADDENDUM.md` §2 and `guard-paths.sh:34` protect `00/02/03/04`; `CLAUDE.md`'s
methodology says never edit `00/01/02`; `docs/01-ARCHITECTURE.md` is `Status: IMMUTABLE` and is in **neither** the
delegation row nor the hook, so a conductor lane may edit it. (`docs/05` — also labelled IMMUTABLE — was in fact
amended by a lane in range, `8383dd504`; letter-compliant, see P5.) Separately `docs/01-ARCHITECTURE.md:69` still
rosters **Qwen3-Coder-30B-A3B** for `code`, against `docs/00` §3 ("any rostered model (any capability…)"), and the
census does not walk `*.md` by design (printed: `not walked: .md .txt`), so the contradiction is invisible to the
tripwire. `24LINEAGE-P1` mentions it in passing; **no prepared diff and no D-item exists** to reconcile the two
frozen docs. Operator-lane.

**`24CONF-P5` — D-3 (the only RULED item): premise verified, ground partly selective (MED, operator to affirm).**
Independently measured: no non-test, non-comment Go/Swift under `cmd services api core app` contains an `ops/`
string literal (grep clean); `justfile:290-291` names it only in a comment. The cited `docs/05` §2 (`DECISIONS-LOG`
:44-46) is quoted as "a property of the layout"; the same section says (docs/05 :56-57) "**Python lives in exactly two
places … Anywhere else is a defect**" — categorical, no "product tree" qualifier. The ruling turned a red tripwire
green by scoping an IMMUTABLE-labelled doc's rule via a `docs/05` §8 row (a sanctioned vehicle; `docs/05` is not in
the reserved list — letter satisfied). The row is labelled `delegated`, not operator-reviewed. The ruling's own text
weighs the strongest objection ("the red is the pressure") and binds an observed premise — that part is good work.
Recommendation: one operator word affirming or reversing; until then it stands.

**`24CONF-P6` — A03 ledger: 7 zero-caller exports admitted by the lane that proposed it, on a ground `docs/04` does not contain (LOW).**
`gates/antipattern/g_a03_ledger_test.go:141-183`: six superseded `…WithFallback` wrappers and `PremisesCertified`
(inference.go, "NOT WIRED INTO ANY SERVING PATH", consumer D1 unbuilt) added to the frozen ledger by the reviewer
(delegated), with the text that `docs/04` #11/#12 "permits [ahead-of-consumer exports] only as a recorded governance
decision". `docs/04` #11/#12 say: *fail on any exported symbol whose only callers are `_test.go`* — no such carve-out;
the carve-out is this project's own 24HOME-P1 convention (the sentence recurs at `:92` and `:215`, so the misattribution
predates this pass). The reviewer both proposed and decided; no D-item. Deletion stays open to the builder (the reviewer
says so). Low: the mechanism (a per-round delta detector) works and is honestly labelled.

**`24CONF-P7` — accepted census leaves spellings its CONTRACT's property names uncaught, unrecorded (LOW-MED).**
`gates/lineage-census/CONTRACT.md:36-38` states the property as: a family is caught under every spelling it uses,
"ollama library tags" included. Replaying the current `DENY` (`lineage.sh:57-63`) read-only against candidate names:
**caught** `qwq:32b`, `glm-4.6`, `bge_m3`, `yi:9b`; **pass** `minimax-m2`, `yi1.5:9b`, `bge:large`, `gte:base`,
`ling-mini`, `ring-1t`. Five of these (`minimax-m2`, `yi1.5:9b`, `bge:large`, `ling-mini`, `ring`) are named in
`24LINEAGE-P2`'s own row as measured misses; `REVIEW-r156`'s deferred
list (`:81` onward) names `ollama cp` aliasing, the short-tier collision control and a printed `not walked:` pointer — not
these. Silence is not a verdict: acceptance under "reaches its stated property" with a still-open row is defensible, the
missing residual line is the gap. (`24LINEAGE-P1`, the ancestry-vs-name question, stays parked at D-5.)

**`24CONF-P8` — commit subjects drop the label (LOW).** Of the 16 commits `f09b284db..HEAD`, 10 subjects carry no
`delegated` (`810a1c1bd b5ac97a45 1aec8b86f 838eb23a4 ade3d0043 563a9cc5a 7f9d80ba0 02972789e 69b3715e5 80c4649bd`);
the label lives in the REVIEW/REPORT bodies (I did not read every commit body). `1aec8b86f` and `838eb23a4` are
acceptance-shaped ("--apply-all all RED").
The buyer reads `git log`; the ledger's label should not depend on opening a second file.

## 4. Routed

Rows `24CONF-P1`…`24CONF-P8` appended to `OPEN-FINDINGS.md` (Status `OPEN`; `delegated` only for routing — this pass
closes nothing). Lanes: P1, P2, P3, P6, P7, P8 → REVIEWER (gate first) / BUILDER; P4, P5 → OPERATOR.

## 5. Not run (gap visible)

`just gates` and every `--apply-all` (r156's 47-mutant sweep taken from its report); a clean-checkout citation run
(P2 is derived); the Bash-write and `ollama run`-pull paths (read, not exercised — exercising them means writing to
protected paths / pulling weights); primary-source sighting of Olmo 3 / gpt-oss teacher lineage (D-5, WebFetch
unavailable); the cause of the `conduct-loop.sh` deletion. I did not commit anything.

## 6. Is this pass losing power?

First pass — the two-consecutive-clean-passes test does not apply. One note for the next pass: five of eight findings
came from reading *mechanism against the claim* (rails, census, runner), none from re-deriving a lane's own verdicts.
A pass that only re-reads REVIEW files and rulings would have found P5/P6/P8 and missed the three that matter most.
