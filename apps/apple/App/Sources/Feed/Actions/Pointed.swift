import SwiftUI

@MainActor
@Observable
final class Pointed {
    /// A button of the mouse goes down now, so what lies under it is met even while the page moves.
    static var pressed = false

    private(set) var shown = false
    private(set) var met = false
    @ObservationIgnored private var over = false
    @ObservationIgnored private var overTools = false
    @ObservationIgnored private var soon: Task<Void, Never>?

    func row(_ on: Bool, in stand: FeedStand?) {
        over = on
        turns(stand)
    }

    func tools(_ on: Bool, in stand: FeedStand?) {
        overTools = on
        turns(stand)
    }

    private func turns(_ stand: FeedStand?) {
        let here = over || overTools
        noted(here ? "over" : "out")
        if here, stand?.flows != true || Self.pressed { meets() }
        soon?.cancel()
        soon = nil
        guard here != shown else { return }
        soon = Task { [weak self] in
            repeat { try? await Task.sleep(for: .milliseconds(here ? 60 : 140)) } while here && stand?.flows == true && !Task.isCancelled
            guard !Task.isCancelled else { return }
            self?.rests(here, in: stand)
        }
    }

    private func rests(_ here: Bool, in stand: FeedStand?) {
        if here {
            meets()
            stand?.pointed = self
        }
        withAnimation(.easeOut(duration: 0.12)) { shown = here }
    }

    /// Its words can be selected from now on, and get the pointer for that.
    private func meets() {
        guard !met else { return }
        met = true
        noted("met")
        #if os(macOS)
            MacPointer.changes()
        #endif
    }

    /// The feed leaves the screen under the pointer.
    func leaves() {
        soon?.cancel()
        (over, overTools, shown) = (false, false, false)
    }
}

struct Selects: ViewModifier {
    @Environment(\.selects) private var on

    func body(content: Content) -> some View {
        if on { content.textSelection(.enabled) } else { content }
    }
}

extension EnvironmentValues {
    @Entry var selects = true
}
