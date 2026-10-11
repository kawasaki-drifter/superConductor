import SwiftUI
import CoreText

// L5.7 P4 — the closed 3-colour language: teal (measured · sealed · lineage-clean · primary action),
// amber (ungrounded · awaiting · connected-while-provisioning), red (refused · zeroize · destructive).
// Every other colour in the shell is a NEUTRAL from this token set — nothing else chromatic anywhere
// (docs/design/L5.7-unified-shell.md "Tokens"). Views should reach for `Theme.*` rather than a system
// color so a colour census over these tokens is the whole audit surface.
enum Theme {
    static let ground  = Color(hex: 0x0f1217)
    static let rail    = Color(hex: 0x0b0e13)
    static let panel   = Color(hex: 0x161b23)
    static let raised  = Color(hex: 0x1e2530)
    static let line    = Color(hex: 0x2a3340)
    static let text    = Color(hex: 0xe6e9ef)
    static let muted   = Color(hex: 0x9aa4b2)
    static let dim     = Color(hex: 0x7d8794)

    // The three chromatic accents (P4). Nothing else in the shell may be chromatic.
    static let teal = Color(hex: 0x3dd6b8)   // measured · sealed · lineage-clean · primary action
    static let amber = Color(hex: 0xf0b43c)  // ungrounded · awaiting · connected-while-provisioning
    static let red = Color(hex: 0xf0665a)    // refused · zeroize · destructive

    // P3 — the grounding badge colour, taken from `class`, never inferred beyond this one mapping.
    static func badgeColor(_ c: ProvenanceClass) -> Color {
        switch c {
        case .measured:   return teal
        case .ungrounded: return amber
        case .computed:   return muted   // computed is provenance, not a grounding verdict — neutral
        case .inferred:   return muted
        }
    }

    // Type — IBM Plex Sans for UI, IBM Plex Mono for every identifier (P10). Falls back to the system
    // face if registration failed rather than crash — a missing font is a rendering defect to notice,
    // not a reason to stop being an app.
    static func sans(_ size: CGFloat, weight: Font.Weight = .regular) -> Font {
        .custom("IBM Plex Sans", size: size).weight(weight)
    }
    static func mono(_ size: CGFloat, weight: Font.Weight = .regular) -> Font {
        .custom(weight == .medium ? "IBM Plex Mono Medium" : "IBM Plex Mono", size: size)
    }
}

extension Color {
    init(hex: UInt32) {
        self.init(
            .sRGB,
            red: Double((hex >> 16) & 0xff) / 255,
            green: Double((hex >> 8) & 0xff) / 255,
            blue: Double(hex & 0xff) / 255,
            opacity: 1
        )
    }
}

// P11 — the fonts are BUNDLED, never fetched. Registers the three committed faces (superConductor/Fonts/)
// with CoreText at launch so `Font.custom("IBM Plex Sans"/"IBM Plex Mono"/"IBM Plex Mono Medium", ...)`
// resolves. Registration failures are logged, never silently ignored — a missing face should be loud, and
// SwiftUI already degrades to the system font rather than crash if a `Font.custom` name never resolves.
enum BundledFonts {
    static func register() {
        for name in ["IBMPlexSans-Variable", "IBMPlexMono-Regular", "IBMPlexMono-Medium"] {
            guard let url = Bundle.main.url(forResource: name, withExtension: "ttf", subdirectory: "Fonts")
                ?? Bundle.main.url(forResource: name, withExtension: "ttf") else {
                print("superConductor: bundled font \(name).ttf not found in the app bundle (P11)")
                continue
            }
            var error: Unmanaged<CFError>?
            if !CTFontManagerRegisterFontsForURL(url as CFURL, .process, &error) {
                print("superConductor: failed to register \(name): \(String(describing: error))")
            }
        }
    }
}

// Shell-wide switch for indicators, cards and columns whose values NO route serves yet (H-L57-1,
// 24SELF-P3). false = they are not drawn at all. Operator word 2026-10-11 ("I want to dogfood an app that
// works"): never show a dash, or a control, for something the appliance cannot report or do. The frames
// stay in the code behind this flag — flip a field back on in the same change that gives it a real
// source (docs/07 rev 2: /v1/posture, roster digest/lineage, the Phase-4 library stamps).
enum ShellFlags {
    static let showUnwired = false
}
