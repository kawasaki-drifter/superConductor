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

// GET /v1/inventory (cmd/scd/inventory.go): the models this appliance uses, with the provenance its loadout
// records for each, and the versions of the open-source components underneath. Every value arrives with
// where it came from; a value nothing on the box records arrives EMPTY and is drawn as "not recorded" —
// the shell never fills one in. An older server has no such route and the shell draws nothing for it.
struct Inventory: Decodable, Equatable {
    struct Model: Decodable, Equatable, Identifiable {
        var id: String { role + "|" + name }
        let role: String
        let name: String
        let runtime: String
        let tier: String
        let origin: String
        let license: String
        let digest: String
        let digestSource: String
        let pinnedBy: String
        let state: String

        enum CodingKeys: String, CodingKey {
            case role, name, runtime, tier, origin, license, digest, state
            case digestSource = "digest_source"
            case pinnedBy = "pinned_by"
        }
    }

    struct Tool: Decodable, Equatable, Identifiable {
        var id: String { kind + "|" + name }
        let name: String
        let version: String
        let kind: String
        let source: String
    }

    let loadout: String
    let models: [Model]
    let tools: [Tool]

    // The model that writes the answers, for the status strip.
    var generator: Model? {
        models.first { ["reason", "reasoning", "generation"].contains($0.role) }
    }
}

// GET /v1/posture (docs/07 §3 rev 2, H-L57-1): three strings the appliance attests about itself. A value
// it cannot establish is the literal "unknown" — the shell shows that word, never a guess. An older server
// has no such route; the shell then draws nothing for these (R3-7: what is not wired is not drawn).
struct Posture: Decodable, Equatable {
    let custody: String
    let network: String
    let missionID: String

    enum CodingKeys: String, CodingKey {
        case custody, network
        case missionID = "mission_id"
    }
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
    // docs/07 §3 rev 2 (R3-4): the passage's position in its document. Absent on a server that predates it.
    let locStart: Int?

    enum CodingKeys: String, CodingKey {
        case id
        case docID = "doc_id"
        case provenance, text, store
        case parentText = "parent_text"
        case locStart = "loc_start"
    }

    init(id: String, docID: String, provenance: String, text: String, store: String, parentText: String?,
         locStart: Int? = nil) {
        self.id = id; self.docID = docID; self.provenance = provenance; self.text = text
        self.store = store; self.parentText = parentText; self.locStart = locStart
    }
}

// GET /v1/library?view=documents row (docs/07 §3 rev 2, 24LIB-P1): one row per document on board, with its
// TRUE passage count. `chunks` is required here on purpose: a server that predates the documents view
// ignores the parameter and answers with passage rows, which have no `chunks`, so they fail to decode as
// this type — and that failure is how the shell knows to fall back to the sample.
struct LibraryDocumentRow: Decodable {
    let docID: String
    let store: String
    let chunks: Int

    enum CodingKeys: String, CodingKey {
        case docID = "doc_id"
        case store, chunks
    }
}

// A document row is the client-side aggregate LibraryView actually renders (P7: title · category ·
// sections · ingested · attestation). `category`/`ingestedDate`/`attestation` stay nil — H-L57-1 — and
// the view must render that absence visibly, never a guessed value. `provenance` IS on the wire today
// (chunk-level, ROUND 2 B): the document's first chunk's value stands in for the document row.
struct LibraryDocument: Identifiable {
    var id: String { store + "/" + docID }   // the same name can exist in the mission and appliance stores
    let docID: String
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

    static func posture(on run: RunHandle) async throws -> Posture {
        try await get("/v1/posture", on: run, as: Posture.self)
    }

    static func inventory(on run: RunHandle) async throws -> Inventory {
        try await get("/v1/inventory", on: run, as: Inventory.self)
    }

    static func roster(on run: RunHandle) async throws -> [RosterRow] {
        try await get("/v1/roster", on: run, as: [RosterRow].self)
    }

    static func libraryChunks(on run: RunHandle) async throws -> [LibraryChunkRow] {
        try await get("/v1/library", on: run, as: [LibraryChunkRow].self)
    }

    private static func getData(_ path: String, query: [URLQueryItem], on run: RunHandle) async throws -> Data {
        let req = try run.request(path, query: query)
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        return data
    }

    // Every document on board with its true passage count (docs/07 §3 rev 2), a page at a time. Returns
    // nil when the server does not have the documents view — the caller then falls back to the sample and
    // labels it as one. A bound on pages, and a stop when the cursor does not advance, so a server that
    // ignores `after` cannot keep the shell fetching for ever.
    static func libraryDocuments(on run: RunHandle) async throws -> [LibraryDocumentRow]? {
        var all: [LibraryDocumentRow] = []
        var after: String?
        for _ in 0..<200 {
            var q = [URLQueryItem(name: "view", value: "documents")]
            if let a = after { q.append(URLQueryItem(name: "after", value: a)) }
            let data = try await getData("/v1/library", query: q, on: run)
            guard let page = try? JSONDecoder().decode([LibraryDocumentRow].self, from: data) else { return nil }
            guard let last = page.last else { break }
            all += page
            let cursor = "\(last.store),\(last.docID)"
            if cursor == after { break }
            after = cursor
        }
        return all
    }

    // One page of one document's passages, in store order (docs/07 §3 rev 2, R3-4). `after` is
    // "<loc_start>,<id>" of the last passage already held. The caller checks that what came back really
    // is that document: an older server ignores `doc_id` and answers with the sample.
    static func libraryPassages(doc: String, after: String?, on run: RunHandle) async throws -> [LibraryChunkRow] {
        var q = [URLQueryItem(name: "doc_id", value: doc)]
        if let a = after { q.append(URLQueryItem(name: "after", value: a)) }
        let data = try await getData("/v1/library", query: q, on: run)
        return try JSONDecoder().decode([LibraryChunkRow].self, from: data)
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
        LibraryDocument(docID: doc, title: doc, store: stores[doc] ?? "", sectionCount: counts[doc] ?? 0,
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
    // nil until the appliance serves /v1/posture; nil again the moment it stops answering (never a stale
    // last-good posture shown as current — P2's rule).
    @Published var posture: Posture?
    // nil until the appliance serves /v1/inventory. Read ONCE per serving address (the server asks the
    // engine a question to answer it, so it is not polled every three seconds) and again whenever the
    // System surface is opened; cleared the moment the appliance stops answering.
    @Published var inventory: Inventory?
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
        await refreshPosture(on: run)
        if gotStatus == nil {
            inventory = nil
            inventoryReadAt = nil
        } else if inventoryReadAt != run.base.absoluteString {
            await readInventory(on: run)
        }
        if let gotRoster { roster = gotRoster }
        reachable = gotStatus != nil
    }

    private var inventoryReadAt: String?
    private var inventoryAbsentAt: String?

    // Called by the System surface each time it appears: a fresh read, not the copy from first contact.
    func reloadInventory() async {
        guard let run = try? RunHandle.discover() else { inventory = nil; return }
        await readInventory(on: run)
    }

    private func readInventory(on run: RunHandle) async {
        let address = run.base.absoluteString
        if inventoryAbsentAt == address { return }
        inventoryReadAt = address
        do {
            let got = try await ApplianceAPI.inventory(on: run)
            if inventory != got { inventory = got }
        } catch WireError.http(let code, _) where code == 404 {
            inventoryAbsentAt = address
            inventory = nil
        } catch {
            inventory = nil
            inventoryReadAt = nil   // any other failure is retried on the next poll
        }
    }

    // A server without /v1/posture answers 404. Asking it again every three seconds would only fill its
    // log, so a 404 is remembered for that serving address and the route is not asked again until the
    // appliance restarts (a new address). Any other failure clears the posture and is retried.
    private var postureAbsentAt: String?

    private func refreshPosture(on run: RunHandle) async {
        let address = run.base.absoluteString
        if postureAbsentAt == address { return }
        do {
            let got = try await ApplianceAPI.posture(on: run)
            if posture != got { posture = got }
        } catch WireError.http(let code, _) where code == 404 {
            postureAbsentAt = address
            posture = nil
        } catch {
            posture = nil
        }
    }
}
