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

struct Claim: Decodable, Identifiable {
    let id = UUID()
    let text: String
    let claimClass: ProvenanceClass
    let citations: [String]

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

    enum CodingKeys: String, CodingKey {
        case kind, producer, claims, body
        case answerClass = "class"
    }
}
