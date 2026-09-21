import Foundation

// `/v1/operator/zeroize` (`cmd/scd/operator_zeroize.go`) accepts only a SIGNED operator grant —
// `{gate, payload, nonce, sig}`, ed25519-signed by the operator's SE-held device key (24ZERO-P1). There is
// no client-side mechanism anywhere in this app (or committed to the repo) that can construct that
// signature — it is a physical operator act, out of L5.7's scope (`docs/02` L5.7: "re-presents, does not
// re-decide"; the conductor's own reserved set names "physical or live operator acts" separately from
// this unit's work). `gates/zeroize-*` owns the shred mechanics; this unit owns only the CLIENT
// interaction shape (P7: hold-to-confirm, no dialog).
//
// So this control is wired to the honest state it actually has: no grant available. It does not fabricate
// one, does not silently no-op, and does not POST a malformed request hoping for a legible error — it
// says, before the hold even starts, what would need to be true for the hold to do anything. Absence is
// the only honest representation of absence (docs/03-METHOD.md).
enum ZeroizeAvailability {
    case unavailable(reason: String)

    static let noOperatorGrant = ZeroizeAvailability.unavailable(
        reason: "Zeroize requires a signed operator grant (24ZERO-P1) from the operator's own device. " +
                "This shell has no signing mechanism for one — the hold gesture is real, but completing " +
                "it cannot destroy anything without that grant."
    )
}
