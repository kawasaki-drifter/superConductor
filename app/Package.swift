// swift-tools-version:5.9
import PackageDescription

// superConductor operator app (L5). SwiftUI, macOS 13+ (docs/05-REPO.md §3).
// A SwiftPM executable, not an Xcode project: `swift run` builds and launches it, which keeps
// the appliance ethos (one command, no IDE ceremony) and lets it live in the monorepo.
//
// Correctness is a LIVE obligation (docs/07 §6, gates/L5): the Go gate proves the SERVER side
// of the wire; this app is proven by the operator running it against the real daemon.
let package = Package(
    name: "superConductorApp",
    platforms: [.macOS(.v13)],
    targets: [
        .executableTarget(
            name: "superConductorApp",
            path: "Sources/superConductorApp"
        )
    ]
)
