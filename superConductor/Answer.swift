import Foundation

// The answer envelope (docs/07 §4). The four provenance classes are the whole point: the UI
// renders the class, and it MUST NOT collapse `measured` and `inferred` into "sourced". A
// `measured` claim carries citations; an `ungrounded` answer says so and is never dressed as
// sourced. This mirrors api/envelope.Envelope on the wire.

enum ProvenanceClass: String, Decodable {
    case measured, inferred, computed, ungrounded

    // How the operator sees the epistemic status. Distinct on purpose — never merged.
    var label: String {
        switch self {
        case .measured:   return "MEASURED"      // drawn from the corpus, cited
        case .inferred:   return "INFERRED"      // the model's reasoning over measured material
        case .computed:   return "COMPUTED"      // produced by ad-hoc code
        case .ungrounded: return "NOT GROUNDED"  // general reasoning, nothing to cite
        }
    }
}

struct Producer: Decodable {
    let model: String
    let tier: String
    let promptVersion: String

    enum CodingKeys: String, CodingKey {
        case model, tier
        case promptVersion = "prompt_version"
    }
}

// Citation is Phase B / B2's citation OBJECT (ops/CAMPAIGN-2026-09-10.md): {chunk_id, doc_id, section,
// store}, resolved server-side — the app never guesses a citation's provenance from a bare id string.
//
// sectionGrade is ALWAYS "advisory" when section is non-empty, never "citation-grade" (the NEW B2
// CONSTRAINT, adjudicated 2026-09-13: retrieval_text heading paths can misattribute across a chunk
// boundary — the Pantucci/GCHQ case). The UI must render section as a hint, not a citation-grade fact —
// e.g. behind a disclosure, never inline as if it were as reliable as chunkID/docID/store.
struct Citation: Decodable, Identifiable {
    let id = UUID()
    let chunkID: String
    let docID: String?
    let section: String?
    let sectionGrade: String?
    let store: String?

    enum CodingKeys: String, CodingKey {
        case chunkID = "chunk_id"
        case docID = "doc_id"
        case section
        case sectionGrade = "section_grade"
        case store
    }

    // Minimal one-line rendering (docID/store, citation-grade) + section MARKED advisory when present,
    // never shown as if it were as reliable as the rest. A doc+section+store badge with section behind
    // disclosure is the fuller app-side rendering this stands in for until that lands.
    var displayLabel: String {
        var parts = [String]()
        parts.append(docID?.isEmpty == false ? docID! : chunkID)
        if let s = store, !s.isEmpty { parts.append(s) }
        if let sec = section, !sec.isEmpty { parts.append("\(sec) (\(sectionGrade ?? "advisory"))") }
        return parts.joined(separator: " · ")
    }
}

struct Claim: Decodable, Identifiable {
    let id = UUID()
    let text: String
    let claimClass: ProvenanceClass
    let citations: [Citation]

    enum CodingKeys: String, CodingKey {
        case text
        case claimClass = "class"
        case citations
    }
}

// Span — L3.8's unit of an explainer answer (gates/L3.8/CONTRACT.md §1): rendered text, whether it is
// FACTUAL (asserts something checkable) or CONNECTIVE (glue that asserts nothing new), its state
// (measured / unknown / unverified), and its citations in the same object shape a claim carries.
// The predicates below are the ONLY place the shell decides how a span may be drawn (ExplainerView.swift),
// and they err toward "factual, not measured": anything unrecognised is never promoted to prose.
struct Span: Decodable, Identifiable {
    let id = UUID()
    let text: String
    let kind: String
    let state: String
    let citations: [Citation]

    enum CodingKeys: String, CodingKey { case text, kind, state, citations }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        text = try c.decode(String.self, forKey: .text)
        kind = (try c.decodeIfPresent(String.self, forKey: .kind)) ?? ""
        state = (try c.decodeIfPresent(String.self, forKey: .state)) ?? ""
        citations = (try c.decodeIfPresent([Citation].self, forKey: .citations)) ?? []
    }

    private var isMeasured: Bool { state == "measured" }
    private var isConnective: Bool { kind == "connective" }
    // Drawn as prose: measured glue, or a measured statement that actually carries a source.
    var isProse: Bool { isMeasured && (isConnective || !citations.isEmpty) }
    // X8: a statement with an attempted source the appliance could not confirm. Shown apart, never prose.
    var isUnverified: Bool { !isConnective && state == "unverified" && !citations.isEmpty }
    // X1 forbids this on the wire; if it arrives it is flagged, not drawn.
    var isBareMeasured: Bool { isMeasured && !isConnective && citations.isEmpty }
    // Everything else is a gap: counted and declared, its words not shown.
    var isGap: Bool { !isProse && !isUnverified && !isBareMeasured }
}

struct Answer: Decodable {
    let kind: String
    let answerClass: ProvenanceClass
    let producer: Producer
    let claims: [Claim]?
    let body: String?
    // L3.8: `summary` and the explainer `body` are arrays of spans. The wire key `body` is a plain string
    // on older envelopes and an array on explainer ones, so it decodes into `spans` when it is an array
    // and into `body` otherwise — an explainer answer must never fail to decode because of that key.
    let summary: [Span]
    let spans: [Span]
    // refusedClaims / refusal — Phase B / B3's partiality declaration + deliberate refusal notice
    // (ops/CAMPAIGN-2026-09-10.md). refusal is true iff EVERY claim is class=ungrounded: an operator-
    // facing signal that this answer is a deliberate refusal, not silence (closes the andrew-bolton
    // case). Defaulted false/0 for an older server that predates these fields.
    let refusedClaims: Int
    let refusal: Bool

    enum CodingKeys: String, CodingKey {
        case kind, producer, claims, body, summary
        case answerClass = "class"
        case refusedClaims = "refused_claims"
        case refusal
    }

    init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        kind = try c.decode(String.self, forKey: .kind)
        answerClass = try c.decode(ProvenanceClass.self, forKey: .answerClass)
        producer = try c.decode(Producer.self, forKey: .producer)
        claims = try c.decodeIfPresent([Claim].self, forKey: .claims)
        summary = (try? c.decodeIfPresent([Span].self, forKey: .summary)) ?? []
        if let arr = try? c.decodeIfPresent([Span].self, forKey: .body) {
            spans = arr
            body = nil
        } else {
            spans = []
            body = try? c.decodeIfPresent(String.self, forKey: .body)
        }
        refusedClaims = try c.decodeIfPresent(Int.self, forKey: .refusedClaims) ?? 0
        refusal = try c.decodeIfPresent(Bool.self, forKey: .refusal) ?? false
    }
}
