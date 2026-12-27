import DesignSystem
import SwiftUI

@MainActor
@Observable
final class Pointed {
    /// A button of the mouse goes down now, so what lies under it is met even while the page moves.
    static var pressed = false
    private static weak var under: Pointed?
    /// The row that was pressed last. Words may be selected in it.
    private static weak var held: Pointed?

    private(set) var shown = false
    /// Its words can be selected. A row pays for that each time it is laid out, so it is only the one under the pointer and
    /// the one that was pressed last.
    private(set) var met = false
    @ObservationIgnored private var over = false
    @ObservationIgnored private var overTools = false
    @ObservationIgnored private weak var stand: FeedStand?
    @ObservationIgnored private var soon: Task<Void, Never>?
    @ObservationIgnored private var parting: Task<Void, Never>?

    private var here: Bool { over || overTools }

    /// A button of the mouse goes down. The row it is on may have words selected from now on, and the one before has not.
    static func presses() {
        guard let under, held !== under else { return }
        let before = held
        held = under
        before?.parts()
    }

    func row(_ on: Bool, in stand: FeedStand?) {
        over = on
        turns(stand)
    }

    func tools(_ on: Bool, in stand: FeedStand?) {
        overTools = on
        turns(stand)
    }

    private func turns(_ stand: FeedStand?) {
        self.stand = stand
        let on = here
        if on {
            Self.under = self
            if stand?.flows != true || Self.pressed { meets() }
        } else {
            if Self.under === self { Self.under = nil }
            parts()
        }
        soon?.cancel()
        soon = nil
        guard on != shown else { return }
        soon = Task { [weak self] in
            repeat { try? await Task.sleep(for: .milliseconds(on ? 60 : 140)) } while on && stand?.flows == true && !Task.isCancelled
            guard !Task.isCancelled else { return }
            self?.rests(on)
        }
    }

    private func rests(_ on: Bool) {
        if on {
            meets()
            stand?.pointed = self
        }
        withAnimation(.easeOut(duration: 0.12)) { shown = on }
    }

    /// Its words can be selected from now on, and get the pointer for that.
    private func meets() {
        guard !met else { return }
        met = true
        #if os(macOS)
            MacPointer.changes()
        #endif
    }

    /// The pointer has left it, or another row was pressed.
    private func parts() {
        parting?.cancel()
        guard met else { return }
        parting = Task { [weak self] in
            repeat { try? await Task.sleep(for: .seconds(1)) } while self?.stand?.flows == true && !Task.isCancelled
            guard !Task.isCancelled, let self, !here, Self.held !== self else { return }
            met = false
        }
    }

    /// The feed leaves the screen under the pointer.
    func leaves() {
        soon?.cancel()
        (over, overTools, shown) = (false, false, false)
    }
}

/// A text that can be selected. It is made anew when that changes, so this stands around nothing that has more than words.
struct Selects: ViewModifier {
    @Environment(\.selects) private var said

    func body(content: Content) -> some View {
        let _ = noted(said ?? true ? "words-on" : "words-off")
        if said ?? true { content.textSelection(.enabled) } else { content }
    }
}

/// What stands in a feed without tools of its own (`Tools`) finds out itself whether the pointer is on it.
struct PointedWords: ViewModifier {
    @Environment(\.selects) private var said
    @Environment(\.feedStand) private var stand

    func body(content: Content) -> some View {
        if Kit.pointer, said == nil, let stand { content.modifier(Finds(stand: stand)) } else { content }
    }

    private struct Finds: ViewModifier {
        let stand: FeedStand
        @State private var own = Pointed()

        func body(content: Content) -> some View {
            content.environment(\.selects, own.met).onHover { own.row($0, in: stand) }
        }
    }
}

extension EnvironmentValues {
    /// Whether words can be selected here now. In a feed on a Mac that goes by the pointer. Elsewhere they always can.
    @Entry var selects: Bool?
}
