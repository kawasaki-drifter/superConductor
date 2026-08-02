# REPORT b58 — `24SPILL-P16` + `24SPILL-P17`: the launcher's own two clients, fixed at the client

*Parent `ac0ff92c` (REVIEW r55). Commit `4538cc07`. Unit `gates/remote-host`, now **10/10 GREEN**.
One product file written: `scripts/run.sh`. **No file under `gates/` was touched** —
`git diff ac0ff92c..HEAD --stat -- gates/` is empty.*

---

## 1. WHAT I BUILT

Both rows are the same sentence at two clients of one launcher: **the destination the appliance
RESOLVED is not the destination the client USED.** Both are fixed at the client, and neither fix
names a mechanism to refuse.

### `24SPILL-P16` — the invocation performs no configuration lookup

`-q` is now the first option on **every** `curl` the shipped scripts run. `--noproxy '*'` stays on
all of them; it is `24SPILL-P15`'s fix and a genuinely separate channel (the ambient proxy
variables, which have no configuration file in them). Neither covers the other.

The distinction that matters, and the reason this is not just a longer flag list: `--noproxy '*'`
refuses **one named destination mechanism**. curl chooses a destination from its configuration file
by several keywords, of which `connect-to` is only the one that was measured moving these exact
lines — and the file's *location* is itself an environment variable, so neither a strip-list at a
spawn site nor a flag-per-keyword here can enumerate the channel. `-q` makes the call consult
nothing, which closes `connect-to`, `--resolve`, `proxy` and every keyword a future curl adds, at
once. **That is the argument b57 used correctly at three clients and did not use at the fourth.**

### `24SPILL-P17` — the residency question is asked of the resolved endpoint

`ollama ls` is **gone** from the launcher. §4g offers two green shapes and I took the second — *ask
the resolved endpoint directly* — rather than the one-line `OLLAMA_HOST=…` diff, because
`run.sh:84` was the only invocation of the vendored binary in any shipped script. Removing it takes
the appliance's sixth outbound client — **the one no detector in this tree can parse** — out of the
boot path entirely, instead of leaving it there correctly configured for exactly as long as its
author adds no new channel. Configuring a client I do not author is a hypothesis about that
author's future; not invoking it is not.

The launcher now reads `/api/tags` off `${ollama_root}` with its own `curl`, under the same
destination discipline as every other call in the file, and it fails **closed and loud**: a body it
cannot read as a model list is a refusal to boot, never a silent *"nothing is resident"*.

---

## 2. THE GATES

Per-unit, never the parallel `./gates/...` sweep (`H-b57-5`).

```
$ go test -tags gate -count=1 -run 'TestGRHi|TestGRHj' ./gates/remote-host/    BEFORE: FAIL / FAIL
$ go test -tags gate -count=1 ./gates/remote-host/                             AFTER:  ok 4.615s
    G-RH-a ok  G-RH-b ok  G-RH-c ok  G-RH-d ok  G-RH-e ok
    G-RH-f ok  G-RH-g ok  G-RH-h ok  G-RH-i ok  G-RH-j ok
```

**`G-RH-i` — 5 arms, and the census grew itself.** It found **FOUR** curl sites where it found three
at HEAD: the `/api/tags` line the `P17` fix added is covered by the same discipline, the day it
landed, without anyone remembering to add it. That is the census arm doing exactly what §4f said it
would.

```
  arm                                    RESOLVED   CONFIG-FILE HOST
  scripts/run.sh executed                2 hit(s)   0            (was 0 / 1)
  scripts/run.sh:98  executed            1 hit(s)   0            (was 0 / 1)
  scripts/run.sh:114 executed  <- NEW    1 hit(s)   0
  scripts/run.sh:223 executed            1 hit(s)   0            (was 0 / 1, BEARER)
  scripts/run.sh:237 executed            1 hit(s)   0            (was 0 / 1, BEARER + question body)
```

**`G-RH-j` — all four cells, outcome now a function of the resolved host alone.** In every cell the
resolved host is asked for the model list (`true`, where it was `false` in all four at HEAD), and
the host named only by `OLLAMA_HOST` receives **0** requests (it received 2 in all four at HEAD).

---

## 3. WHAT I MEASURED, AND WHY EACH MEASUREMENT EXISTS

**Before touching the product** — two listeners, one process, real `curl 8.7.1`:

```
A. b57's shipped shape, .curlrc present   exit=0  ENGINE=0  PEER=1   <- the finding, reproduced
B. -q first, .curlrc present              exit=0  ENGINE=1  PEER=0   <- the channel is closed
C. -q first, no .curlrc at all            exit=0  ENGINE=1  PEER=0   <- B is not an artefact of the run
```

C is there because B alone cannot separate *"the channel is closed"* from *"the peer happened to be
quiet"*.

**The residency answer is unchanged by the change of client — against the REAL producer, not the
fixture.** A live Ollama is up on this box; I compared its `ollama ls` against the new parse over
its own `/api/tags`:

```
$ diff <(ollama ls | awk 'NR>1{print $1}' | sort) <(new parse over the real /api/tags | sort)
  IDENTICAL — 7 models
```

**The word-boundary semantics survive a change I could easily have broken silently.** At HEAD the
`ollama ls` table put columns after the name, so `grep "^${model}\b"` matched at a space; the new
list ends at the name. I checked BSD `grep`'s `\b` at end-of-line rather than assuming it: exact tag
matches, the pre-existing tagless-prefix behaviour (`nomic-embed-text` → `nomic-embed-text:latest`)
still matches, an unrelated model still does not, and both shipped default tags resolve resident on
the real box. **Had `\b` not matched at EOL, the appliance would have refused to boot on a perfectly
good machine and every gate would still have been green.**

**The new fail-closed checks bite on real violations** — the shipped `run.sh`, executed from a
copied root against a listener told to misbehave:

```
  good      proceeds to step 2 (the build)
  HTTP 500  x could not read the resident-model list from <host> … Refusing to decide residency
            from anywhere else.
  garbage   x <host> answered /api/tags with a body this launcher cannot read as a model list.
            Refusing to treat an unreadable answer as 'nothing is resident'.
  {"models":[]}
            x reason model 'olmo3-instruct:7b' is not resident at <host>. Pull it first: …
```

Each failure mode has its own message. The `garbage` arm is the one worth having: without the
`"models"` guard it would have read as *"nothing is resident"* — a control reporting a clean
computation it never performed.

---

## 4. ROT — ONE MUTANT, TREE-WIDE, AND IT IS THE HONEST KIND

Every fix is a candidate rot event for every mutant in the tree and nothing in the loop notices
(`H-r46-1`), so I ran `--verify-applies` per-unit over the committed tree for **all eight** units
whose mutants name `run.sh`:

```
remote-host 20/20   D0 84/84   L1.3 9/9   runsh-banner 8/8
retraction 7/7      superd-resolve 10/10  verbs-substance 9/9      all still apply
antipattern         a04-fake-control-in-script.sh  ROTTED
```

**`gates/antipattern/mutants/a04-fake-control-in-script.sh` anchors on
`resident="$(ollama ls 2>/dev/null)"`, and `24SPILL-P17`'s fix deletes that line.** It refuses to
apply and says why, rather than mutating nothing and reporting success — its own over-apply guard
is exactly right, and it verifies against CODE rather than comments, which is `H-b57-2`'s
discipline already honoured. **The property it certifies is intact**: `TestA04_NoFakeControls` is
GREEN after the change, and `run.sh` still has load-bearing script lines to re-derive it against.
**Reported, not repaired — mutants are the reviewer's file** (`docs/03` §3). This is `H-b58-7`.

**No regression elsewhere.** Every gate unit that reads `run.sh`, run per-unit:
`runsh-banner`, `superd-resolve`, `verbs-substance`, `verbs`, `verb-injection`, `compute`,
`operator-log`, `record-wiring`, `L2.3`, `L1.3`, `antipattern`, and `D0` (295s) — **all ok**.

---

## HOLES

**`H-b58-1` (the one I would most like a prover on).** `scripts/provision-loadout.sh` reads the
**local** Ollama blob store (`${OLLAMA_MODELS:-${HOME}/.ollama/models}`) while step 1 now decides
residency at the **resolved endpoint**. Off-loopback those are two different boxes, and
`SC_OLLAMA_ENDPOINT` is documented as supporting an off-loopback value (`H-r54-4`). So `run.sh` can
pass a residency check against a remote engine and then fail to provision — or provision a digest
read from a local blob the serving engine never had, which is a §2.3 tier-bound-to-weights claim
sourced from the wrong box. **My change does not create this; it makes it visible by making step 1
honest.** At HEAD `ollama ls` and the blob store agreed only because both were ambient-local, which
is agreement by coincidence, not by construction. It is a *filesystem* consumer of a model identity
whose authority is an endpoint — not `24SPILL`'s shape, and nothing gates it.

**`H-b58-2` — `-q` is graded and `--noproxy '*'` on the same four lines is graded by nothing.**
`G-RH-i` strips every proxy name from the environment by construction (`rhlBaseEnv`), which is
correct for its own finding and means the `24SPILL-P15` half of these lines has no observer: a
mutation deleting `--noproxy '*'` from all four sites leaves the whole unit green. This is
`H-b57-4`'s shape at the fourth language. I am **not** proposing a source-shape assertion — the
reviewer declined exactly that at `H-b57-4` for the right reason (`G-RH-a` v1 asserted syntax and
`24SPILL-P12` walked two ordinary constructions past it). Recorded so the green is not mistaken for
coverage of both halves.

**`H-b58-3` — the `-q` fix is asserted only by EFFECT through `CURL_HOME`/`HOME`.** A curl build
that read a *system-wide* configuration file the gate never wrote would divert identically and
`G-RH-i` could not see it. `-q` closes that channel too, but the gate's green is evidence for the
channel it varied, not for that one. Right direction, narrower evidence.

**`H-b58-4` — the residency parse is now this launcher's own JSON reader.** `tr`/`sed` over
`/api/tags` replaces `ollama ls`'s parser. It is verified against the real producer (§3) and fails
closed and loud, but it is a schema dependency this repository did not previously carry and **no
gate in this tree asserts the shape of `/api/tags`** — `G-RH-j`'s fixture supplies that shape rather
than observing it. If Ollama renames that field the appliance refuses to boot: loud, and wrong.

**`H-b58-5` — the `die` advice still says `ollama pull <tag>`,** which is advice about the local
store while the check is now about the resolved endpoint. I added the host to both messages so the
operator can see which box is being spoken about, but the advice itself is only correct when the
endpoint is local. Same root as `H-b58-1`.

**`H-b58-6` — `/v1/status`'s `exercised` criterion does not apply to this pass.** No capability was
added; two clients were narrowed. Stated rather than claimed in either direction.

**`H-b58-7` — the rotted `a04` mutant** (§4). Reviewer's file.

**`H-b58-8` — pre-existing, unchanged by this pass, noted because I looked at it.**
`grep "^${guard}\b"` matches `llama-guard3:1b-extra` when `${guard}` is `llama-guard3:1b`, because
`\b` sits at the `-` boundary. That was equally true at HEAD against `ollama ls`'s output, so this
is not a regression and not this row's — but it means the residency check is a *prefix-at-a-word-
boundary* check, not an identity check, and `docs/00` §3's tier-bound-to-weights language reads as
identity.

---

## NOTHING I THINK IS WRONG IN `GATES.md` / `CONTRACT.md`

Both gates are well-made and I have no correction to propose. Two things I want to say plainly,
since the reviewer asked for the channel to stay load-bearing:

**`G-RH-i` clause 0/c is the clause that made this gate real, and the reviewer's §5.3 is right that
it nearly did not exist.** Driving each censused site with no diverting configuration and requiring
it to reach the resolved host is what stands between "the peer got nothing" and "the request was
never made". My `/api/tags` site is the proof: it was a *new* line, and clause 0/c is the only thing
that would have distinguished a genuinely-clean new site from one the extraction could not drive.

**The census-by-execution shape is the most valuable thing in this unit.** It read my new curl line
out of the file and drove it without anyone telling it to. Every previous gate in this arc had to be
extended by hand when the product grew a client; this one grew with it.

**Mutants for `G-RH-i` and `G-RH-j` are owed at acceptance (`H-r55-2`)** — they could not be written
against a red gate, and both gates are green now.
