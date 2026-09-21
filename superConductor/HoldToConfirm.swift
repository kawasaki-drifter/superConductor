import SwiftUI

// P7 — zeroize is HOLD-TO-CONFIRM: a continuous press of at least 3s with a visible fill, and NO
// confirmation dialog; the hold IS the confirmation. GATE (LIVE): a press shorter than the hold does not
// fire; a completed hold does; no dialog appears on either path. Generic so any destructive act in this
// shell uses the same interaction rather than each surface inventing its own confirm boundary.
struct HoldToConfirmButton: View {
    let label: String
    let holdDuration: Double
    let action: () -> Void
    var disabled = false

    @State private var progress: Double = 0
    @State private var holding = false
    @State private var timer: Timer?

    var body: some View {
        ZStack(alignment: .leading) {
            RoundedRectangle(cornerRadius: 6)
                .fill(Theme.raised)
            RoundedRectangle(cornerRadius: 6)
                .fill(Theme.red.opacity(0.35))
                .frame(width: max(0, min(1, progress)) * 220)
                .animation(holding ? .linear(duration: 0.05) : .easeOut(duration: 0.15), value: progress)
            Text(holding ? "keep holding…" : label)
                .font(Theme.sans(13, weight: .medium))
                .foregroundColor(disabled ? Theme.dim : Theme.text)
                .frame(width: 220, height: 40)
        }
        .frame(width: 220, height: 40)
        .overlay(RoundedRectangle(cornerRadius: 6).stroke(Theme.line, lineWidth: 1))
        .opacity(disabled ? 0.5 : 1)
        .accessibilityLabel(label)
        .accessibilityHint("Press and hold for \(Int(holdDuration)) seconds to confirm — no dialog will appear.")
        .gesture(
            disabled ? nil :
            DragGesture(minimumDistance: 0)
                .onChanged { _ in startHold() }
                .onEnded { _ in cancelHold() }
        )
    }

    private func startHold() {
        guard !holding, !disabled else { return }
        holding = true
        progress = 0
        let started = Date()
        timer = Timer.scheduledTimer(withTimeInterval: 1.0 / 30.0, repeats: true) { t in
            let elapsed = Date().timeIntervalSince(started)
            progress = elapsed / holdDuration
            if elapsed >= holdDuration {
                t.invalidate()
                holding = false
                progress = 0
                action()
            }
        }
    }

    private func cancelHold() {
        timer?.invalidate()
        timer = nil
        holding = false
        progress = 0
    }
}
