# mutant: g-s1f-base64-unreadable (verified RED 2026-07-26)

Revert Spotlight to base64-encoding the untrusted text (the 24INJ-P2 regression), keeping Unspotlight
decoding so the round-trip still works. Result: G-S1d (unforgeability) stays GREEN — base64 is unforgeable
— but G-S1f (readability/fidelity) goes RED: "the fact is NOT readable in the framed output — a model
cannot ground on it." Proves the two gates separate the two properties, and that the base64 regression
that caused a strong model to fabricate a `measured` value (WX-1187 for QX-1187) cannot return without
reddening G-S1f. Restored to datamarking (readable text + unguessable random-token fence) → both green.
