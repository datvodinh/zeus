#if os(macOS)
import ClientKit
import SwiftUI

/// The Mac's Thread menu: acts on the thread open in the window (the last screen pushed on the section).
struct ThreadCommands: Commands {
    let model: AppModel
    let nav: Nav

    private var thread: String? {
        for r in nav.path.reversed() {
            switch r {
            case .thread(let id), .takeover(let id): return id
            default: continue
            }
        }
        return nil
    }

    var body: some Commands {
        CommandMenu("Thread") {
            Button("Stop") { act("stop") }
                .keyboardShortcut(".")
                .disabled(thread == nil)
            Button("Pause") { act("pause") }
                .disabled(thread == nil)
            Button("Resume") { act("resume") }
                .disabled(thread == nil)
            Divider()
            Button("Take Over") { if let t = thread { nav.open(.takeover(t)) } }
                .keyboardShortcut("t", modifiers: [.command, .option])
                .disabled(thread == nil)
            Button(nav.inspector ? "Hide Details" : "Show Details") { nav.inspector.toggle() }
                .keyboardShortcut("i", modifiers: [.command, .option])
        }
    }

    private func act(_ action: String) {
        guard let t = thread else { return }
        Task { await model.run(.threadAct(.with { $0.thread = t; $0.action = action })) }
    }
}
#endif
