//go:build !gate

package main

// Production composition of the verbs (docs/08 §2). There is NO ModelProvider — the LIVE Ollama /
// llama-server client that drives real weights is a hardware-lane obligation (docs/08 §2,
// //go:build livegate), and no loadout is provisioned yet — so the engine is left nil and the verbs
// answer an honest 501 (handleAsk/handleReport fall through to handleVerbNotBuilt). Absence is the
// only honest representation of absence (docs/04 #11/#12): the shippable binary contains no path that
// could fabricate a model answer. That path exists ONLY in verbs_gate.go, compiled out here.
func (s *server) wireVerbs() {}
