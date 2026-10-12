package superconductor

import "embed"

// exportFonts embeds the one IBM Plex face services/export's PDF renderer uses (gates/L3.6, L3.6's
// RenderFunc — REVIEW-EXP-r5.md "what's next" item 1) — embedded verbatim from the tree already driven
// directly by the Swift target's Copy Bundle Resources step (superConductor/Fonts/README.md), one
// source, no copy, same discipline as embedded_ingestor.go's ingestorAssets.
//
// IBM Plex Mono, SIL Open Font License 1.1 (superConductor/Fonts/OFL-mono.txt) — chosen over the
// variable Sans face because every character this renderer draws is an identifier, a classification
// mark or ledger text (digests, chunk ids, "BANNER=...", "class=..."), the exact use
// superConductor/Fonts/README.md names Mono for, and a single static face avoids the added complexity
// of a variable font's instancing tables for no benefit here (there is no bold/italic emphasis in this
// unit's output).
//
//go:embed superConductor/Fonts/IBMPlexMono-Regular.ttf
var exportFonts embed.FS

// ExportFontTTF returns the embedded IBM Plex Mono Regular font bytes, for services/export.
// NewDefaultRenderFunc. Reads from the binary's own embedded filesystem — no disk path, no network,
// no subprocess (gates/L3.6 E9).
func ExportFontTTF() ([]byte, error) {
	return exportFonts.ReadFile("superConductor/Fonts/IBMPlexMono-Regular.ttf")
}
