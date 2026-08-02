# TODO — `24SPILL-P16` + `24SPILL-P17` (builder b58)

*Unit `gates/remote-host`. Gated RED by REVIEW r55 (`ac0ff92c`): `G-RH-i` (`24SPILL-P16`, MED) and
`G-RH-j` (`24SPILL-P17`, MED-LOW). Contract §4f and §4g are the specification.*

---

## 0. STATE AT START — BOTH GATES RED, MEASURED, NOT ASSUMED

```
$ go test -tags gate -count=1 -run 'TestGRHi|TestGRHj' ./gates/remote-host/
  G-RH-i FAIL — 4 arms, every one of them: RESOLVED 0 hit(s) / CONFIG-FILE HOST 1 hit(s)
  G-RH-j FAIL — both property cells; in EVERY cell the resolved host was asked for the model
                list: FALSE, and the host named only by OLLAMA_HOST: TRUE (2 hits)
```

Census `G-RH-i` printed at HEAD — **3** sites, all in the one file:

```
scripts/run.sh:81   preflight /api/version         -> ${ollama_root}
scripts/run.sh:187  /v1/worthalook  + BEARER       -> ${addr}
scripts/run.sh:201  POST /v1/ask    + BEARER + the operator's question body
```

## 1. THE ONE ROOT, AND WHY IT IS TWO ROWS

`scripts/run.sh` is the appliance's launcher and it is a **declared** exemption from `G-RH-g`'s seam
census. r55 deleted the false half of that declaration and asserted it instead. Both rows are the same
sentence at two clients: **the destination the appliance RESOLVED is not the destination the client
USED**, once because a configuration file moved the socket (`P16`), once because a different program
read a different variable (`P17`).

## 2. THE WORK, PRIORITISED

| # | item | blocks | state |
|---|---|---|---|
| 1 | **P16** — every `curl` the shipped scripts run must consult **no configuration it did not choose**: `-q` FIRST on every invocation. Keep `--noproxy '*'` (that is `24SPILL-P15`'s fix and a different channel; dropping it is a regression nothing in the tree would see). | `G-RH-i` | **DONE** |
| 2 | **P17** — the boot-time residency decision must be asked of the endpoint the appliance RESOLVED. Replace `ollama ls` with `/api/tags` on `${ollama_root}`, read by the launcher's own `curl`. | `G-RH-j` | **DONE** |
| 3 | the new `/api/tags` site is a FOURTH census member — it must itself carry item 1's shape or `G-RH-i` reds on it. | `G-RH-i` | **DONE** |
| 4 | rewrite the step-1 comment block: at HEAD it claims the four languages' fixes "are the same shape", which pass 88 MEASURED false. A comment that is wrong is not neutral. | — | **DONE** |
| 5 | re-run `G-RH-i` + `G-RH-j`, then the whole unit per-unit (never the parallel sweep — `H-b57-5`). | — | **DONE** |

## 3. WHY `-q` AND NOT A LONGER FLAG LIST — MEASURED FIRST, ON THIS BOX

Before touching the product, two listeners and four invocations, one process, real `curl 8.7.1`:

```
A. b57's shipped shape, .curlrc present   exit=0  ENGINE=0  PEER=1   <- the finding, reproduced
B. -q first, .curlrc present              exit=0  ENGINE=1  PEER=0   <- the channel is closed
C. -q first, no .curlrc at all            exit=0  ENGINE=1  PEER=0   <- B is not an accident of the run
D. -q -sf /api/tags (the P17 shape)       exit=0  ENGINE=1  PEER=0
```

`--noproxy '*'` refuses ONE named destination mechanism. `-q` is not another name on that list: it
makes the invocation **perform no configuration lookup at all**, so `connect-to`, `--resolve`,
`proxy` and every keyword a future curl adds to that file are all out of reach at once. That is the
distinction §4f is about, and C is there because B alone would not have separated "closed" from
"the peer happened to be quiet".

## 4. WHY `P17` REMOVES THE CLIENT RATHER THAN CONFIGURING IT

Both are green per §4g. I took the second: **ask the resolved endpoint directly.** `ollama ls` at
`run.sh:84` is the ONLY invocation of the vendored binary in the shipped scripts, so removing it
takes the appliance's sixth outbound client — the one *no detector in this tree can parse* — out of
the boot path entirely, rather than leaving it there correctly configured for as long as its author
adds no new channel. Handing it `OLLAMA_HOST` would have been a one-line diff and would have made
the appliance's guarantee depend on a binary this repository does not author.

The residency answer is unchanged: `ollama ls` **is** a client of `/api/tags`.

---

## HOLES

- **`H-b58-1` — `scripts/provision-loadout.sh` reads the LOCAL Ollama blob store
  (`${OLLAMA_MODELS:-${HOME}/.ollama/models}`) while step 1 now decides residency at the RESOLVED
  endpoint. Off-loopback, those are two different boxes**, and `SC_OLLAMA_ENDPOINT` is documented as
  supporting an off-loopback value (`H-r54-4`). So `run.sh` can pass a residency check against a
  remote engine and then fail to provision, or provision a digest read from a local blob that the
  serving engine never had. This is not a socket moving and it is not `24SPILL`'s shape — it is a
  *filesystem* consumer of a model identity whose authority is an endpoint. Nothing gates it. It is
  pre-existing: at HEAD, `ollama ls` and the blob store agreed only because both were ambient-local.
  **My change does not create it; it makes it visible by making step 1 honest.** Prover-shaped.
- **`H-b58-2` — `-q` is graded, and `--noproxy '*'` on the same four lines is graded by nothing.**
  `G-RH-i` strips every proxy name from the environment by construction (`rhlBaseEnv`), which is
  correct for its own finding and means the `24SPILL-P15` half of these lines has no observer. A
  mutation deleting `--noproxy '*'` from all four sites leaves the whole unit green. This is
  `H-b57-4`'s shape at the fourth language, and it is the same uncovered-property answer the
  reviewer gave there — recorded so it is not mistaken for coverage.
- **`H-b58-3` — the four `curl` sites' `-q` is asserted only by EFFECT through `CURL_HOME`.**
  `G-RH-i`'s `rhlDivertDir` writes `.curlrc` and points `CURL_HOME`/`HOME` at it. A curl build that
  read a *system-wide* configuration file the gate never wrote would divert identically and the gate
  could not see it. `-q` closes that too — but the gate's green is evidence for the channel it
  varied, not for that one. Right direction, narrower evidence, stated.
- **`H-b58-4` — the residency parse is now this launcher's own JSON reader.** `tr`/`sed` over
  `/api/tags` replaces `ollama ls`'s parser. It is field-real against both the gate's fixture and the
  shipped endpoint's schema, and it fails CLOSED and LOUD (a body with no `"models"` key dies rather
  than reading as "nothing resident"). But it is a schema dependency this repository did not
  previously carry, and no gate in the tree asserts the shape of `/api/tags`. If Ollama renames that
  field, the appliance refuses to boot — loud, and wrong.
- **`H-b58-5` — `run.sh`'s `die` advice still says `ollama pull <tag>`,** which is advice about the
  LOCAL store while the check is now about the resolved endpoint. I added the host to the message so
  the operator can see which box is being spoken about, but the advice itself is only correct when
  the endpoint is local. Same root as `H-b58-1`.
- **`H-b58-6` — `/v1/status`'s `exercised` criterion does not apply to this pass.** No capability was
  added; two clients were narrowed. Stated rather than claimed either way.
- **`H-b58-7` — ONE MUTANT ROTTED TREE-WIDE, AND IT IS THE HONEST KIND.
  `gates/antipattern/mutants/a04-fake-control-in-script.sh` anchors on
  `resident="$(ollama ls 2>/dev/null)"`, which `24SPILL-P17`'s fix DELETES.** It refuses to apply and
  says so — *"target line not present in scripts/run.sh — refusing to apply (would mutate nothing)"* —
  rather than mutating nothing and reporting success. **The property it certifies is intact**
  (`TestA04_NoFakeControls`, measured GREEN after the change); only its anchor is gone, and `run.sh`
  still has load-bearing script lines to re-derive it against. **Reviewer's file: reported, not
  repaired** (`docs/03` §3). Measured, not assumed: `--verify-applies` was run per-unit over the
  committed tree for all EIGHT units whose mutants name `run.sh` — `remote-host` 20/20,
  `D0` 84/84, `L1.3` 9/9, `runsh-banner` 8/8, `retraction` 7/7, `superd-resolve` 10/10,
  `verbs-substance` 9/9 all still apply; `antipattern` is the only rot.
