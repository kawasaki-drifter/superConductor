import Foundation
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// The read-only wire this shell polls for P2 (state strip/rail footer), P7 (Library), P8 (System) and
// P6's worth-a-look panel. Every shape here is the WIRE AS IT STANDS TODAY (`cmd/scd/main.go`,
// `cmd/scd/worthalook.go`) — `H-L57-1` named custody/network/mission/digest/lineage/category/ingested/
// attestation as backend fields that do not exist yet, and `D-15` ruled them out of this unit's scope
// (ships absent/placeholder, routed through a `docs/07` amendment). Nothing below invents them.

// /v1/status — currently ONLY a capability→status map (`handleStatus`, `core/capability`). No custody,
// network, mission id, or digest field exists on the wire (H-L57-1); those render as placeholders.
struct ApplianceStatus: Decodable {
    let capabilities: [String: String]

    init(from decoder: Decoder) throws {
        let c = try decoder.singleValueContainer()
        capabilities = (try? c.decode([String: String].self)) ?? [:]
    }

    // "exercised" beats "never-fired" for a coarse liveness read — used only as a fallback signal, never
    // presented as custody/network state (which do not exist on this route today).
    var anyExercised: Bool { capabilities.values.contains("exercised") }
}

// /v1/roster row — name/capability/tier/origin/resident (`rosterRow`). `digest`/`lineage` are H-L57-1
// holes: they exist only in the signed loadout FILE, never served, so this shell cannot show them.
struct RosterRow: Decodable, Identifiable {
    var id: String { name + capability }
    let name: String
    let capability: String
    let tier: String
    let origin: String
    let resident: Bool
}

// /v1/library row — CHUNK-level (`libraryRow`): id/doc_id/provenance/text/store/parent_text. `category`,
// `ingested` date and `attestation` are H-L57-1 holes — absent from the wire. P7 wants a DOCUMENT table;
// LibraryView groups these chunk rows by `docID` client-side (aggregation, not a wire change) to get
// per-document totals.
struct LibraryChunkRow: Decodable, Identifiable {
    let id: String
    let docID: String
    let provenance: String
    let text: String
    let store: String
    let parentText: String?

    enum CodingKeys: String, CodingKey {
        case id
        case docID = "doc_id"
        case provenance, text, store
        case parentText = "parent_text"
    }
}

// A document row is the client-side aggregate LibraryView actually renders (P7: title · category ·
// sections · ingested · attestation). `category`/`ingestedDate`/`attestation` stay nil — H-L57-1 — and
// the view must render that absence visibly, never a guessed value. `provenance` IS on the wire today
// (chunk-level, ROUND 2 B): the document's first chunk's value stands in for the document row.
struct LibraryDocument: Identifiable {
    let id: String          // docID
    let title: String       // docID stands in for a title; no title field exists on the wire
    let store: String
    let sectionCount: Int
    let provenance: String
    let category: String? = nil
    let ingestedDate: String? = nil
    let attestation: String? = nil
}

// GET /v1/worthalook row — id/kind/class/why(/doc_id). STRUCTURALLY DISJOINT from a citation (G-L57-d):
// no chunk_id, and a citation carries none of `why`.
//
// docID (R3-1, gates/worthalook-resolve) is the record's OWN resolved document — server-side, from a
// surviving citation — never a chunk id the client would have to guess a document from. `id` above is the
// RECORD's id (the envelope this row surfaced), not a chunk id; treating it as one (the pre-R3-1 shape of
// this file) is exactly the bug the operator hit — `LibraryIndex.shared.chunk(row.id)` could never resolve
// because no chunk carries a record's id. Absent/empty when the record has nothing to point at (ungrounded,
// refused, or a Computation record) — never guessed.
struct WorthALookRow: Decodable, Identifiable {
    let id: String
    let kind: String
    let walClass: String
    let why: String
    let docID: String?

    enum CodingKeys: String, CodingKey {
        case id, kind, why
        case walClass = "class"
        case docID = "doc_id"
    }
}

// GET /v1/transparency row — the append-only record's own envelope shape (api/envelope.Envelope), read
// generically: this shell only needs `id`/`time` for the System Integrity panel's "record checkpoint"
// row (latest entry + count), never the body/domain content of any entry.
struct RecordEnvelopeRow: Decodable {
    let id: String
    let time: String
}

enum ApplianceAPI {
    private static func get<T: Decodable>(_ path: String, on run: RunHandle, as type: T.Type) async throws -> T {
        let req = try run.request(path)
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        return try JSONDecoder().decode(T.self, from: data)
    }

    static func status(on run: RunHandle) async throws -> ApplianceStatus {
        try await get("/v1/status", on: run, as: ApplianceStatus.self)
    }

    static func roster(on run: RunHandle) async throws -> [RosterRow] {
        try await get("/v1/roster", on: run, as: [RosterRow].self)
    }

    static func libraryChunks(on run: RunHandle) async throws -> [LibraryChunkRow] {
        try await get("/v1/library", on: run, as: [LibraryChunkRow].self)
    }

    static func worthALook(on run: RunHandle) async throws -> [WorthALookRow] {
        try await get("/v1/worthalook", on: run, as: [WorthALookRow].self)
    }

    static func record(on run: RunHandle) async throws -> [RecordEnvelopeRow] {
        try await get("/v1/transparency", on: run, as: [RecordEnvelopeRow].self)
    }
}

// Groups chunk rows into the per-document view P7's table wants. Order: first appearance in the server's
// own response order (already store-then-corpus-order from handleLibrary), stable — never re-sorted by a
// guessed relevance.
func groupIntoDocuments(_ chunks: [LibraryChunkRow]) -> [LibraryDocument] {
    var order: [String] = []
    var counts: [String: Int] = [:]
    var stores: [String: String] = [:]
    var provenances: [String: String] = [:]
    for c in chunks {
        if counts[c.docID] == nil {
            order.append(c.docID)
            provenances[c.docID] = c.provenance   // first chunk in encounter order stands for the doc
        }
        counts[c.docID, default: 0] += 1
        stores[c.docID] = c.store
    }
    return order.map { doc in
        LibraryDocument(id: doc, title: doc, store: stores[doc] ?? "", sectionCount: counts[doc] ?? 0,
                         provenance: provenances[doc] ?? "")
    }
}

// Polls the read-only state P2's rail footer and top strip depend on, on a fixed interval, from live
// state — never a cached copy (P2's own rule). Every field is optional/placeholder-safe per H-L57-1: an
// unreachable appliance or an old server missing a route degrades to "unknown", never a stale last-good
// value presented as current.
@MainActor
final class ApplianceState: ObservableObject {
    @Published var status: ApplianceStatus?
    @Published var roster: [RosterRow] = []
    @Published var reachable = false
    private var pollTask: Task<Void, Never>?

    func start() {
        pollTask?.cancel()
        pollTask = Task {
            while !Task.isCancelled {
                await refresh()
                try? await Task.sleep(nanoseconds: 3_000_000_000)
            }
        }
    }

    func stop() { pollTask?.cancel() }

    func refresh() async {
        guard let run = try? RunHandle.discover() else { reachable = false; return }
        async let s = try? ApplianceAPI.status(on: run)
        async let r = try? ApplianceAPI.roster(on: run)
        let (gotStatus, gotRoster) = await (s, r)
        status = gotStatus
        if let gotRoster { roster = gotRoster }
        reachable = gotStatus != nil
    }
}
