# REPORT `24CODE-P67` — builder: green `G-AMW-a` (Ollama ≥ 0.40 wrapped-manifest-layer shape)

## What I built

`REVIEW-r348` gated `gates/artefact-manifest-wrap` (`G-AMW-a`), RED at HEAD for the stated reason: Ollama
≥ 0.40 writes an additional manifest layer (`mediaType application/vnd.docker.distribution.manifest.v2+json`,
the wrapped original registry manifest) and `/api/tags` reports THAT layer's own digest for the tag, not
the manifest file's sha256 — so `EstablishAtEngine`'s unconditional comparison against the file hash
refused a genuinely correct, fully hash-verified artefact under this shape.

Mechanism (builder latitude per `CONTRACT.md` §2): the comparison is now shape-dependent, derived live
from the already-verified on-disk manifest rather than a second pinned value in the loadout.

- `services/inference/ollama_store.go`: `loadManifest` (the one resolution path `Available`/`Resolve`/
  `VerifyArtefact`/`Open` all share) now also returns `wrappedDigest` — the bare lowercase hex digest of
  the layer, if any, whose `mediaType` is the new constant `wrappedManifestLayerMediaType`. It is read out
  of the same parse pass, not a second file read; the wrapped layer is still an ordinary entry in `blobs`
  too (no mediaType branch in verification — unchanged). A new exported accessor,
  `OllamaStore.WrappedManifestLayerDigest(tag)`, surfaces it.
- `services/inference/artefact_binding.go`: `EstablishAtEngine` now computes `expected` as the wrapped
  layer's digest when the on-disk manifest names one, and the manifest-file pin (`pinnedDigest`) otherwise
  — never both accepted at once, which is AMW-2's foreclosure of the cheapest green (accepting any digest
  once a wrapped layer exists would defeat AB-1 for every artefact pulled under the new shape rather than
  repair it for them). The refusal error names which identity was expected and why, same no-host-bytes-
  rendered discipline as the rest of the file.

Four callers of `loadManifest` (`Resolve`, `VerifyArtefact`, `Available`, `Open`) were updated for the new
return value; none of their own behaviour changed (`_` discards it where unused).

## Gates' state

- `go vet -tags gate ./gates/artefact-manifest-wrap/...` — clean.
- `go test -tags gate -run TestGAMWa_WrappedManifestLayerShapeBinds -v ./gates/artefact-manifest-wrap/...`
  — **PASS**, all four cells (two AB-1 controls unchanged, the property cell binds, the mirror still
  refuses).
- No regression: `go test ./services/inference/...`, and `go test -tags gate` over
  `gates/artefact-binding`, `gates/artefact-attestation`, `gates/STORE`, `gates/bounded-read`,
  `gates/loadverify`, `gates/code` — all green.
- `CGO_ENABLED=1 go build ./...` clean.
- `sh scripts/citations.sh --check` → violations=0.
- `sh scripts/lineage.sh --check` → violations=0.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → ok.
- `just tripwire` → deterministic subset GREEN.

Commit: `c4803ca10`.

## Mutant debt

Owed at acceptance, as `CONTRACT.md` §4 already records (`G-AMW-a` was RED at HEAD, so it could not carry
one yet). This is the reviewer's next step on this unit.

## HOLES

None new. The two items `CONTRACT.md` §5 already named as deliberately NOT observed here — `GET /v1/code`
diagnosability (`cmd/scd/code.go`'s `status`, a different locus) and `scripts/provision-loadout.sh` (not
needed: the fix is expressed entirely inside `services/inference`, deriving the comparand live rather than
adding a second pinned value) — are unchanged by this build. If the reviewer's mutant pass finds either is
in fact required to kill some mutant, that is new information, not something I withheld.

## Anything I think is wrong in the gate/contract

Nothing. The property (AMW-1/AMW-2/AMW-3) was unambiguous and the fixture's clause-0 self-check caught
exactly the class of error it was designed to catch (a fixture where the two digests coincide by accident)
— it did not fire, so the fixture's own four cells are measuring what they claim to.

## Next

Reviewer's mutant pass on `G-AMW-a`. Everything else named in `REVIEW-r348`'s "Next" (the `24GROUND-P66`
amendment #6 gated at r346, `24CODE-P63` informational, `24TEST-P2`/`P3` no-action) is unaffected by this
round and unchanged.
