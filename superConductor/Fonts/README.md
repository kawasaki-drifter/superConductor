# Bundled fonts — L5.7 P11 (no network from the UI, ever)

IBM Plex, SIL Open Font License 1.1 — licence text in `OFL-sans.txt` / `OFL-mono.txt`, which MUST ship in
the bundle alongside the faces. Fetched by the operator 2026-09-21 from google/fonts (ofl/ibmplex*),
because lanes have no network and the design canvas loads these from Google Fonts — the appliance may not.

- `IBMPlexSans-Variable.ttf` — one VARIABLE font, `wght` 100–700 (`wdth` 75–100). The design uses
  weights 400 / 500 / 600; select them by weight on this single face.
- `IBMPlexMono-Regular.ttf`, `IBMPlexMono-Medium.ttf` — static, weights 400 / 500. For every identifier
  (digests, chunk ids, addresses, mission id, wire hash).

Builder: add all three faces + both OFL files to the superConductor target's Copy Bundle Resources and
register them for the app (macOS: `ATSApplicationFontsPath` in Info.plist pointing at the bundle folder
that holds them, or register at launch with CoreText). Use `Font.custom("IBM Plex Sans", size:)` etc.
The P11 gate half that can be checked mechanically: the bundle contains these files; the UI makes no
font-fetching call.
