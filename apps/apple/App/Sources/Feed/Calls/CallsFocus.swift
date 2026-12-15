import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Which group of calls is open in a thread, and where in it: the list, or one call's page. The thread holds it, not
/// the line: a feed's rows come and go as it scrolls, and an open sheet has to outlive the row it came from.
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

    func open(_ group: String, _ shown: [CallEntry]) {
        // One call opens straight to its page. A computer step has none: its row shows the screen as it was.
        let only = shown.count == 1 && shown.first?.call?.fact.kind != "computer" ? shown.first : nil
        self.group = group
        call = only?.id
        solo = only != nil
        selected = -1
    }

    func close() {
        group = nil
        call = nil
        solo = false
        selected = -1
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
    /// Holds a thread's open group of calls for the lines under it, and on the phone shows it in a sheet.
    func callsHost(thread: String, lookBack: ((StepRowVm) -> Void)? = nil) -> some View {
        modifier(CallsHost(thread: thread, lookBack: lookBack))
    }
}

private struct CallsHost: ViewModifier {
    @Environment(Nav.self) private var nav
    let thread: String
    let lookBack: ((StepRowVm) -> Void)?
    @State private var focus = CallsFocus()

    func body(content: Content) -> some View {
        content
            .environment(\.callsFocus, focus)
            .sheet(isPresented: Binding(get: { !nav.desk && focus.group != nil }, set: { if !$0 { focus.close() } })) {
                CallsSheet(thread: thread, focus: focus, lookBack: lookBack)
            }
            .onChange(of: thread) { focus.close() }
    }
}

/// iPhone: a group's calls in a sheet from the bottom, at half height until you pull it up. It reads the group from
/// the thread as it is now, so a call still running fills in while the sheet is open.
private struct CallsSheet: View {
    @Environment(Client.self) private var client
    let thread: String
    let focus: CallsFocus
    let lookBack: ((StepRowVm) -> Void)?

    var body: some View {
        let tv = client.thread(thread)
        let inTurn = tv.thread?.inTurn ?? false
        CallsPanel(
            entries: entries(tv.items).shown(inTurn: inTurn), thread: thread, focus: focus, inTurn: inTurn,
            blocked: tv.thread?.state == "needs_you", sheet: true, lookBack: lookBack
        )
        .sheetStyle()
        .presentationDetents([.medium, .large])
        .presentationDragIndicator(.visible)
        .region("calls-sheet")
    }

    private func entries(_ items: [Item]) -> [CallEntry] {
        for row in Feed.rows(items, inThread: true) {
            if case .calls(let id, let list) = row, id == focus.group { return list }
        }
        return []
    }
}
