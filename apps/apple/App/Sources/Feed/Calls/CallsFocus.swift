import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Which group of calls is open in a thread, and where in it: the list, or one call's page. The thread holds it, not
/// the line: a feed's rows come and go as it scrolls, and an open group has to outlive the row it came from.
@MainActor
@Observable
final class CallsFocus {
    private(set) var group: String?
    /// The call whose page shows; nil on the list.
    var call: String?
    /// The group had one entry as it opened: its page has no list to go back to.
    private(set) var solo = false
    /// The row the arrow keys are on; -1 before a key moved it.
    var selected = -1
    /// The phone's open row (its first step), the one unfolded in place under the line; one at a time.
    var row: String?

    func open(_ group: String, _ shown: [CallEntry]) {
        // One call opens straight to its page. A computer step has none: its row shows the screen as it was.
        let only = shown.count == 1 && shown.first?.call?.fact.kind != "computer" ? shown.first : nil
        self.group = group
        call = only?.id
        solo = only != nil
        selected = -1
        row = nil
    }

    func close() {
        group = nil
        call = nil
        solo = false
        selected = -1
        row = nil
    }
}

extension [CallEntry] {
    /// The entries a group shows: all of them but the thought still being thought.
    func shown(inTurn: Bool) -> [CallEntry] {
        filter { if case .thought(_, _, _, .none) = $0 { !inTurn } else { true } }
    }
}

extension EnvironmentValues {
    /// The thread's open group of calls; nil outside a page that hosts one (`callsHost`).
    @Entry var callsFocus: CallsFocus?
}

extension View {
    /// Holds a thread's open group of calls for the lines under it.
    func callsHost(thread: String) -> some View {
        modifier(CallsHost(thread: thread))
    }
}

private struct CallsHost: ViewModifier {
    let thread: String
    @State private var focus = CallsFocus()

    func body(content: Content) -> some View {
        content
            .environment(\.callsFocus, focus)
            .onChange(of: thread) { focus.close() }
    }
}
