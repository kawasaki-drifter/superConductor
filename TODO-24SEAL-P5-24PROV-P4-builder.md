# TODO — builder round: 24SEAL-P5 + 24PROV-P4 (+ H-p3)

**HEAD at start:** `9e5547b`. **Directed by:** `REVIEW-24SEAL-P5.md` §6 (three items).

Everything red at start is red **on purpose** — the reviewer gated all three before any fix existed.

## The three items, in build order

| # | item | gate that goes green | blocks |
|---|------|----------------------|--------|
| 1 | `services/seal`: no route reaches an unwrap under a non-Enclave key | `TestG_L23n_NoRouteUnwrapsUnderNonEnclaveKey` | nothing |
| 2 | justfile: the `obs` line for `TestG_L23n_` + narrow the printed unreachable declaration | `TestG_L23n_ReopenBranchIsNotDeclaredUnreachable`, `G0.10`, and `G0.3c` as a consequence | needs 1 green first (the observer must observe a green gate) |
| 3 | `core/dekblob` to the frozen signatures + rewire `cmd/scd/provision.go` | `gates/provision-dek` `G-DEK-a..f` (currently FAIL[setup] — package does not exist) | nothing |

### 1 — 24SEAL-P5, shape chosen: **the loader's find branch**

`seal_darwin.go` `LoadOrCreatePersistentKey`: the FIND branch returns `&PersistentKey{k}, nil` with nothing
between; the CREATE branch twelve lines below has the four-line residency refusal. Give the find branch the
same refusal.

**Three shapes are permitted by the row. I picked shape 1 and the reasoning is recorded because the other
two are worse here:**

- **shape 1 (find branch)** — the root. The loader is what CERTIFIES `*PersistentKey`; the type's invariant
  should hold at construction, not at each use. Reviewer verified this shape turns `G-L23n` green.
  **Known rot, pre-declared by the reviewer (§6.1):**
  `g-l23m-persistent-wrap-accepts-software-key.sh:43` counts `l23_is_se_resident(k)` file-wide == 1 → 2.
  Expect the mutant to ABORT. **Do not work around it** — reviewer re-anchors at acceptance.
- **shape 2 (check inside `UnsealDEKPersistent`)** — rots the SAME mutant, WORSE, and the reviewer did not
  spot this one: line 32 is `grep -qF 'l23_is_se_resident(p.k)'` as the *did-the-mutation-apply* check. A
  second `p.k` occurrence in the unwrap means that grep still matches after the wrap check is deleted, so
  the mutant reports **"mutation did not apply"** — a false negative rather than a loud over-application
  abort. → REPORT THIS.
- **shape 3 (`kSecAttrTokenID` in `l23_persist_find`)** — reviewer never executed it; routes to the create
  branch and `ErrNoEntitlement` on this host, which is a weaker observation than an actual refusal.

Verify: the four `l23_is_se_resident` call sites afterwards must be `e.k` (ephemeral wrap, `G-L23a`'s
subject), `k` ×2 (loader find + create), `p.k` (persistent wrap, `G-L23m`'s subject).

### 2 — the tripwire line

Verbatim from `REVIEW-24SEAL-P5.md` §6.2 / the gate's own failure message; the label + `--want 2` are
already in `gates/D0/g10_tripwire_membership_test.go` `declaredIndex` (line 181), so it must match
**exactly** or G0.10 reds on `label-mismatch` instead of `missing`.

**No `--teeth`** — the `g-l23n` mutant is owed at acceptance and does not exist yet.

Second half: `justfile:273` says *"plus the post-create residency check inside the persistent key LOADER"*
inside a block whose heading is `UNREACHABLE-PER-ROUND`. `TestG_L23n_ReopenBranchIsNotDeclaredUnreachable`
half (a) scans for `residency check` on a parked line lacking `post-create`/`post-mint`/`mint`. That line
already says `post-create` → (a) passes today and is a PRESERVATION rule. Do not lose the qualifier while
editing, and make the sentence say the reopen branch is now observed.

### 3 — `core/dekblob` + the rewire

Contract: `gates/provision-dek/CONTRACT.md` §3. Truth table is the gate. Forbidden list is four items;
#2 (`os.WriteFile`/`O_TRUNC` on `blobPath`) and #4 (no repair on refusal) are the ones easy to violate by
habit.

`Create` shape the gates force: temp + link/rename **in the same directory**, mode `0600` on the final
file, and **no litter** — `G-DEK-f` reads the whole directory and demands exactly one entry. So the temp
must be removed on every path, including the refusal path.

`Inspect` ordering matters: a blob that exists-but-unreadable must NOT come back as `fs.ErrNotExist`
(`G-DEK-a` asserts that explicitly), so the not-exist discrimination has to be on the blob stat/open error
and nothing else.

**Rewire `cmd/scd/provision.go`:** `provisionDEKWithSE` only. `os.ReadFile`/`os.WriteFile` on the `.dek`
path do not survive. **Do not touch `provisionSealedStore`** — `g-l23j-se-custody-falls-back-to-pbkdf2.sh`
anchors on `dek, shred, derr = provisionDEKWithSE(...)` + its `if derr != nil` block there, and on the
PBKDF2 branch's `read mission key material` line as its over-application guard. Both must survive verbatim.
The `os` import stays (`seCustodyGroup`, `os.Remove` at :130, `os.ReadFile(keyFile)` at :134).

`G-L23n` also reads `provision.go` for `seCustodyTag = "com.superconductor.mission-dek"` and
`return "com.superconductor.app"` — leave both alone.

## Commands

```sh
go test -tags gate -count=1 ./gates/L2.3/ -run 'TestG_L23n_' -v
go test -tags gate -count=1 ./gates/provision-dek/ -v
go test -tags gate -count=1 ./gates/D0/ -run 'TestG10_|TestG11_|TestG0'
go build ./... && just tripwire
```

## HOLES

All filled and written up in `REPORT-24SEAL-P5-24PROV-P4-builder.md` §3 — **H-1** (`G-L23n`'s printed
remediation prescribes a wrapped `obs` line that `G-L23n` itself rejects), **H-2** (24SEAL-P5's shape 2
would have rotted `g-l23m` at line 32, the did-it-apply grep, not the guard at line 43 the reviewer
flagged), **H-3** (the `provision-dek` contract's own caller obligation rots `g-l23j`), **H-4** (`just
gates` is nondeterministic on `gates/wire`), **H-a03-vars** (A03 walks only `*ast.FuncDecl`), plus the
four below.

- **`H-dek-1` — `Inspect`'s store-side error is unspecified.** The truth table's row 4 (blob absent, store
  present) is an error, but nothing says what happens when the STORE path is itself unreadable (not absent,
  not present — `stat` fails with EACCES) while the blob is absent. Contract §3 says `FirstProvision` needs
  *positive evidence that there is no mission: the blob is absent AND the store is absent.* An unreadable
  store is not evidence of absence, so I refuse. Recorded because the truth table does not have a row for
  it and a future reader will look for one.
- **`H-dek-2` — `Create` has no `fsync`.** The contract says "whole or not at all" and §4 admits atomicity
  under a crash is unobserved. `rename` is atomic w.r.t. concurrent readers but the DIRECTORY entry is not
  durable without an fsync of the parent dir. Built with both fsyncs anyway (file then dir) since the cost
  is one syscall on a 113-byte write; noting it because §4's residual statement is about the process dying
  and this is the other half (the machine dying), which nothing in the contract mentions.

## STATUS

- [x] 1 — seal find-branch residency check
- [x] 2 — justfile obs line + narrowed declaration
- [x] 3 — core/dekblob + provision.go rewire
