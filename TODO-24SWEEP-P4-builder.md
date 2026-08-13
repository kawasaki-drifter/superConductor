# TODO — 24SWEEP-P4 / G-KOT (`gates/knowledge-owns-its-scratch-tools`)

Build target set by `REVIEW-r114`: pin the boot sweep's `hdiutil`/`diskutil` absolute so a decoy earlier on
an unpinned launchd PATH cannot blind the crypto-shred orphan sweep. Two shapes green it; I chose **pin**
(shape 1), mirroring `services/sandbox`'s interpreter / jail-binary / `ps` pins (24SBOX-P1/P3/P4).

## PLAN — done

1. [x] Add pinned constants `hdiutilBinary = "/usr/bin/hdiutil"`, `diskutilBinary = "/usr/sbin/diskutil"`
       in `scratch_sweep_darwin.go` with the substitution argument (mirrors sandbox.go's `jailBinary`/`psBinary`).
2. [x] `ramBackedDevices`: `os.Stat` fail-closed guard + `exec.Command(hdiutilBinary,"info")`.
3. [x] `deviceVolumeName`: `os.Stat` fail-closed guard + `exec.Command(diskutilBinary,"info",dev)`.
4. [x] `SweepOrphanedScratch` detach: `exec.Command(hdiutilBinary,"detach",img.dev)`.
5. [x] CREATION half `ramscratch_darwin.go` (named in the finding's fix property, NOT gated — same pin):
       `os.Stat` guard for both tools + pin all four spawns (`attach`, `erasevolume`, two `detach -force`).
6. [x] Build + vet clean; gate green; bite-check the load-bearing site.

## RESULT

- `go test -tags 'gate livegate' -count=1 ./gates/knowledge-owns-its-scratch-tools/` → **ok 15.038s**
  (G-KOT-a PASS shape 1, `decoyRan=false`; G-KOT-b PASS control). No leaked `sc-*` volumes / `ram://` images.
- **Bite-check:** reverting ONLY the `info` spawn to bare-name (os.Stat guard kept) → **G-KOT-a RED**
  `decoyRan=true`, orphan survives. Proves the `exec.Command(hdiutilBinary,…)` *use* is load-bearing — the
  os.Stat guard alone does NOT stop the decoy being bound (same lesson as G-SWT: the use, not the construct
  guard). Green signature = `decoyRan=false`.

## HOLES

- **launchd-domain PATH pin (environment half)** — same distinct follow-on `G-SJB`/`G-SWT`/`G-POT` all
  record. The Go-side pin closes the class defence-in-depth; the plist/`Anchors.swift` PATH pin is a
  packaging property beyond the Go gate. Not built (no launchd domain in `go test`); recorded.
- **CREATION half is pinned but NOT gated** — per CONTRACT its fail-open is not cheaply observable through
  the public surface. I pinned it anyway (the finding's fix property says "closed by the same pin"); its
  greenness rests on the same const, not on a dedicated arm.
- **No `/v1/status` `exercised` entry** — this is a tool-resolution hardening of the already-boot-wired
  `SweepOrphanedScratch` (`cmd/scd/main.go:600`), not a new capability. Siblings G-SWT/G-SJB added none either.
