import Foundation
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// P6 — "each citation shows document · section, the passage excerpt, and its chunk id." A citation
// object on the wire (Answer.swift's `Citation`) carries chunk_id/doc_id/section/store but never the
// chunk TEXT — that only exists on `/v1/library`'s rows. Rather than have every citation card issue its
// own request, this is a single shared, lazily-loaded index keyed by chunk id, loaded once per app run
// and reused by Ask's citation cards and the worth-a-look panel alike. A chunk id absent from the index
// (a stale citation, or the load not having completed yet) renders as an omitted excerpt — never a
// guessed one (docs/03-METHOD.md: absence is the only honest representation of absence).
@MainActor
final class LibraryIndex: ObservableObject {
    static let shared = LibraryIndex()

    @Published private(set) var byChunkID: [String: LibraryChunkRow] = [:]
    @Published private(set) var loaded = false
    private var loadTask: Task<Void, Never>?

    private init() {}

    func ensureLoaded() {
        guard !loaded, loadTask == nil else { return }
        loadTask = Task {
            if let run = try? RunHandle.discover(),
               let chunks = try? await ApplianceAPI.libraryChunks(on: run) {
                var index: [String: LibraryChunkRow] = [:]
                for c in chunks { index[c.id] = c }
                byChunkID = index
            }
            loaded = true
            loadTask = nil
        }
    }

    func chunk(_ id: String) -> LibraryChunkRow? { byChunkID[id] }
}
