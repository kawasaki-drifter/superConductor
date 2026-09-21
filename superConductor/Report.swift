import Foundation

// The REPORT verb's terminal envelope (docs/07 §3, `cmd/scd/verbs.go` `wireReport`). Mirrors Answer.swift's
// shape but with `lines[]` instead of `claims[]` — a report LINE that failed to ground is never dropped,
// it is emitted as the literal text "UNKNOWN" with no citations (`services/agent/report.go` `Unknown`,
// L3.4's own invariant, docs/00 §2). P12: "every line carries its citation chip OR a visible UNKNOWN
// marker, never a bare unsourced line; a half-filled report renders as complete-and-honest."
struct ReportLine: Decodable, Identifiable {
    let id = UUID()
    let text: String
    let lineClass: ProvenanceClass
    let citations: [Citation]

    enum CodingKeys: String, CodingKey {
        case text
        case lineClass = "class"
        case citations
    }

    // The one string that means "the corpus does not support this line" (services/agent/report.go
    // `Unknown`). A line reaching the client with this text and no citations renders the visible UNKNOWN
    // marker per P12, never as if it were an ordinary sourced sentence with unusually short content.
    var isUnknown: Bool { lineClass == .ungrounded }
}

struct Report: Decodable {
    let kind: String
    let reportClass: ProvenanceClass
    let producer: Producer
    let lines: [ReportLine]
    let refusedClaims: Int
    let refusal: Bool

    enum CodingKeys: String, CodingKey {
        case kind, producer, lines
        case reportClass = "class"
        case refusedClaims = "refused_claims"
        case refusal
    }
}
