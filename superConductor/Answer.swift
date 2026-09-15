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

struct Answer: Decodable {
    let kind: String
    let answerClass: ProvenanceClass
    let producer: Producer
    let claims: [Claim]?
    let body: String?
    // refusedClaims / refusal — Phase B / B3's partiality declaration + deliberate refusal notice
    // (ops/CAMPAIGN-2026-09-10.md). refusal is true iff EVERY claim is class=ungrounded: an operator-
    // facing signal that this answer is a deliberate refusal, not silence (closes the andrew-bolton
    // case). Defaulted false/0 for an older server that predates these fields.
    let refusedClaims: Int
    let refusal: Bool

    enum CodingKeys: String, CodingKey {
        case kind, producer, claims, body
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
        body = try c.decodeIfPresent(String.self, forKey: .body)
        refusedClaims = try c.decodeIfPresent(Int.self, forKey: .refusedClaims) ?? 0
        refusal = try c.decodeIfPresent(Bool.self, forKey: .refusal) ?? false
    }
}
