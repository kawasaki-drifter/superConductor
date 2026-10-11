import Foundation
import Combine

// P6 — "activating [a citation] opens that document in Library." The shell tears down and rebuilds each
// surface's own @StateObject when the rail selection changes (Shell.swift's `content` switch), so a
// filter set on LibraryModel from Ask would not survive the switch. This is the one small piece of state
// that must outlive that: which document (if any) Library should open to next time it appears.
@MainActor
final class LibraryNavigation: ObservableObject {
    static let shared = LibraryNavigation()
    private init() {}

    var pendingDoc: String?
    // The passage a citation pointed at, when the reader is opened from one (L3.8 X4, R3-4).
    var pendingChunk: String?

    func open(doc docID: String, chunk: String? = nil) {
        pendingDoc = docID
        pendingChunk = chunk
        NotificationCenter.default.post(name: .openLibrarySurface, object: nil)
    }
}

extension Notification.Name {
    static let openLibrarySurface = Notification.Name("superConductor.openLibrarySurface")
}
