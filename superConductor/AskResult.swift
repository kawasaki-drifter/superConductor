import Foundation

// P12 — Ask is one door; the appliance decides the kind. The terminal `result` envelope's `kind` field
// (answer · report · computation) is decided server-side and stamped in the envelope; this type switches
// on it and decodes into the matching shape, so the surface renders by kind and never infers it
// client-side (docs/design/L5.7-unified-shell.md P12).
//
// Until `H-L57-2` (the backend dispatcher in front of the three unchanged verbs) lands, `/v1/ask` only
// ever produces `.answer` — `handleAsk` calls `AssembleAnswer` unconditionally. This type is written
// against the wire shapes `/v1/report` and `/v1/compute` already serve today (Report.swift,
// Computation.swift) so the renderers below are ready the day the dispatcher starts routing a
// document-shaped or calculation-shaped ask to those same assemblers over this same door.
enum AskResult {
    case answer(Answer)
    case report(Report)
    case computation(Computation)

    var kind: String {
        switch self {
        case .answer(let a): return a.kind
        case .report(let r): return r.kind
        case .computation(let c): return c.kind
        }
    }

    // The result header's reading, named back to the operator so a wrong kind is visible and costs a
    // rephrase rather than a silent misfire (P12: "the decision is transparent, not silent").
    var readingLabel: String {
        switch self {
        case .answer:      return "read as a question"
        case .report:      return "read as a request for a document"
        case .computation: return "read as a request for a calculation"
        }
    }

    // ROUND 2 — the result header's "grounded in N passages": the count of DISTINCT citations backing
    // this result. A computation carries none — it is `computed` provenance, never a citation (P12).
    var citationCount: Int {
        switch self {
        case .answer(let a):
            let ids = (a.claims ?? []).flatMap { $0.citations.map(\.chunkID) }
            return Set(ids).count
        case .report(let r):
            let ids = r.lines.flatMap { $0.citations.map(\.chunkID) }
            return Set(ids).count
        case .computation:
            return 0
        }
    }

    // L3.7 — the terminal envelope's `thread`: the id the appliance minted for the thread this result
    // belongs to. Absent (an appliance without thread memory) or empty reads as nil, never as an id.
    static func thread(in data: Data) -> String? {
        struct ThreadPeek: Decodable { let thread: String? }
        guard let t = (try? JSONDecoder().decode(ThreadPeek.self, from: data))?.thread, !t.isEmpty else {
            return nil
        }
        return t
    }

    static func decode(_ data: Data) throws -> AskResult {
        struct KindPeek: Decodable { let kind: String }
        let peek = try JSONDecoder().decode(KindPeek.self, from: data)
        switch peek.kind {
        case "report":
            return .report(try JSONDecoder().decode(Report.self, from: data))
        case "computation":
            return .computation(try JSONDecoder().decode(Computation.self, from: data))
        default:
            // "answer" and any future/unrecognised kind decode as an answer — the conservative default
            // the backend dispatcher itself is required to use (H-L57-2), mirrored here so a client that
            // somehow outpaces the server degrades the same direction rather than crashing or blanking.
            return .answer(try JSONDecoder().decode(Answer.self, from: data))
        }
    }
}
