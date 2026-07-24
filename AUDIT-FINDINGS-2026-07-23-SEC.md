# SECURITY AUDIT — 2026-07-23 (code, static + executed)

Read-only pass over the Go core, run against a copy at `/tmp/scd-sec` (real tree untouched). HEAD `eb8c000`.
Scope: attack surface reachable from the loopback API and from provisioned data — bind/listen, subprocess,
path derivation, SQL, deserialisation. Not a cryptographic review of the SE/seal design (no hardware here).

**Posture, confirmed clean by execution:**
- **Bind** — `cmd/scd/main.go:148` listens `127.0.0.1:0` (loopback, ephemeral). No `0.0.0.0`, no fixed port.
  Matches `docs/05` §4.
- **SQL** — no injection surface. The record `Query` (`store.go:170-203`) builds WHERE from **constant**
  predicate fragments with `?` placeholders; every value, including the pagination cursor (`ParseInt` first),
  is bound through `args...`. `ftsQuery` (`:315`) wraps each term in double-quotes and escapes embedded quotes
  by doubling — the FTS5-correct way, so operator injection into MATCH is not possible. `Query` is bound-limit
  only, no unbounded variant.
- **Sandbox subprocess** — `exec.Command(sandboxExec, "-f", profile, interp, script)` is argument-vector form,
  no shell, no interpolation. (The RSS cap's `ps` fork and the memory-bound gap are covered separately —
  `docs/01` §8 / `23L12`; not re-litigated here.)

**One finding.**

---

## SEC-1 — MEDIUM (latent; HIGH if a request-controlled tag is ever wired) — path traversal in `parseTag` → `manifestPath`, mis-annotated `#nosec` as safe

**Where.** `services/inference/ollama_store.go` — `parseTag` (`:196`) → `manifestPath` (`:189`) →
`os.ReadFile(path) // #nosec G304 -- manifest path derived from the tag, in the operator store` (`:103`).

**Executed proof.** `parseTag` splits the tag on `/` and joins the parts into a path under the store root. It
performs **no** rejection of `..`. Ran the exact function:

```
tag="../../../../../../etc/hosts"        -> /etc/hosts          ESCAPES root = true
tag="evil/../../../../../../etc/hosts"   -> /etc/hosts          ESCAPES root = true
tag="olmo3:7b"                           -> …/library/olmo3      ESCAPES root = false
```

`filepath.Join` cleans `..` **after** the segments are in the path, so the traversal resolves. A tag reaching
this function can therefore read any file the process can — `loadManifest` returns the bytes, and while a
non-manifest file fails to parse as JSON (so its *content* is not directly returned to a caller), the read
itself is the leak primitive, and existence/parse-error timing is an oracle.

**Why MEDIUM today, not HIGH.** Traced the tag's provenance to the sink. The router serves via
`r.open(e.Name)` (`router.go:326`), and `e.Name` is the **loadout entry's** `OllamaTag`, selected by
capability + tier (`loadout.go:71`). The caller chooses a *capability*, never a tag. So **no request can inject
a tag today** — the only source that reaches `parseTag` is the operator-provisioned loadout file. An attacker
who can write the loadout can already point entries at arbitrary blobs and defeats §2.3 anyway, so at the
current wiring this is the same trust boundary, not a new hole.

**Why it is still a finding, and why the `#nosec` is the actual defect.** The annotation asserts the path is
*safe* ("derived from the tag, in the operator store"). It is not safe; it is **unreached**. Those are
different properties, and the comment records the wrong one — it will read as "proven safe" to the next person,
which is precisely when the guarantee is load-bearing. Two live pressures make the reachability change
foreseeable, not hypothetical:
- the MLX / hot-swap work (`23STORE-F1`/`F3`) is actively touching model selection, and a per-request model or
  tag override is a natural next feature;
- `docs/01`'s dual-engine story invites exactly such a selector.
The day a tag becomes request-influenced, this silently becomes an unauthenticated arbitrary-file-read on the
loopback API, and the `#nosec` will actively suppress the tool that would have caught it.

**Recommended (defence in depth, cheap, do now).**
1. **Reject traversal at the boundary.** In `parseTag` (or a `validateTag` in front of it), refuse any tag
   whose components contain `..`, path separators after splitting, NUL, or leading `/`. A tag is
   `[registry/][namespace/]name[:version]` over a known charset; anything else is not a tag.
2. **Confine by construction.** After building `path`, verify `filepath.Clean(path)` is still prefixed by
   `filepath.Clean(s.root)+"/"` before the read — fail closed otherwise. This makes containment independent of
   how carefully every future caller validates.
3. **Correct the annotation.** Replace the "safe — in the operator store" `#nosec` rationale with the true
   one: the path is confined by (1)/(2); if those are added the `#nosec` can state *why* it is safe rather
   than asserting it. An honest annotation is the point — a `#nosec` that claims a property the code does not
   have is `Built: false` for a security control.

**Gateable.** This is not a LIVE-only property: a deterministic gate can call `Available`/`Open`/`loadManifest`
with a `..` tag against a temp store and assert it fails closed without reading outside root. Red at HEAD by
construction (the read currently succeeds), so it is a driver, not a regression guard.

## Method note

Verified the SQL and bind posture by reading the constructed strings and the listener, and the traversal by
executing `parseTag` rather than reasoning about it — the same standard the rest of this engagement has held.
The one thing I did not execute is the full reachability claim end-to-end (I traced it through the source);
if SEC-1 is contested, a request carrying a crafted capability→tag path is the test to run.
