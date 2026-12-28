import ClientKit
import SwiftUI

extension AppModel {
    func act(_ thread: String, _ action: String, undo: Bool = true) async {
        let done = await run(
            .threadAct(
                .with {
                    $0.thread = thread
                    $0.action = action
                }))
        guard done != nil, undo, action == "resolve" || action == "reopen" else { return }
        let back = action == "resolve" ? "reopen" : "resolve"
        show(action == "resolve" ? "Marked as done" : "Reopened", action: "Undo") { [weak self] in
            Task { await self?.act(thread, back, undo: false) }
        }
    }
}

struct ThreadMenu: View {
    let id: String
    let state: String
    let model: AppModel
    let nav: Nav

    static func runs(_ state: String) -> Bool { ["working", "needs_you", "paused", "review_ready"].contains(state) }

    var body: some View {
        Button("Open") { nav.open(.thread(id)) }.accessibilityIdentifier("hold-open-thread")
        if state == "done" {
            Button("Reopen") { Task { await model.act(id, "reopen") } }.accessibilityIdentifier("hold-reopen-thread")
        } else {
            Button("Mark as Done") { Task { await model.act(id, "resolve") } }.accessibilityIdentifier("hold-resolve-thread")
        }
        if Self.runs(state) {
            Divider()
            Button("Stop", role: .destructive) { Task { await model.act(id, "stop") } }.accessibilityIdentifier("hold-stop-thread")
        }
    }
}
