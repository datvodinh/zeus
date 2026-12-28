import AppRules
import ClientKit
import SwiftUI

struct AppCommands: Commands {
    #if os(macOS)
        @Environment(\.openWindow) private var openWindow
    #endif
    let nav: Nav
    let model: AppModel

    var body: some Commands {
        #if os(macOS)
            CommandGroup(replacing: .appInfo) {
                Button("About \(AppInfo.product)") { openWindow(id: MacScenes.about) }
            }
        #else
            CommandGroup(replacing: .appSettings) {
                Button("Settings\u{2026}") { nav.account = true }.keyboardShortcut(",")
            }
        #endif
        CommandGroup(replacing: .newItem) { FileCommands(nav: nav, open: open) }
        CommandGroup(replacing: .undoRedo) { UndoCommands(model: model) }
        CommandGroup(before: .textEditing) { FindCommands(nav: nav) }
        CommandGroup(replacing: .sidebar) { ViewCommands(nav: nav, model: model, open: open) }
        CommandMenu("Go") { GoCommands(nav: nav, model: model, open: open) }
        CommandMenu("Project") { ProjectCommands(nav: nav, model: model, project: model.projects.first { $0.id == open }) }
        CommandMenu("Thread") { ThreadCommands(nav: nav, model: model) }
        CommandGroup(replacing: .help) {
            Button("Keyboard Shortcuts") { nav.showsKeys = true }.keyboardShortcut("/")
        }
    }

    private var open: String? { nav.opened(of: model.projects) }
}

private struct FileCommands: View {
    let nav: Nav
    let open: String?

    var body: some View {
        Button("New Project\u{2026}") { nav.newProject = true }.keyboardShortcut("n")
        Button("New Thread") { if let open { nav.newThread(in: open) } }.keyboardShortcut("t").disabled(open == nil)
        Button("New Message") { nav.focusComposer += 1 }.keyboardShortcut("n", modifiers: [.command, .shift]).disabled(open == nil)
        Button("New Schedule\u{2026}") { nav.newSchedule = ScheduleDraftIn(project: open ?? "") }
        Button("Add a Machine\u{2026}") { nav.addMachine = true }
        Button("Add a File\u{2026}") { if let open { nav.addFile(to: open) } }.disabled(open == nil)
        Divider()
        Button("Search") { nav.select(.search) }.keyboardShortcut("k")
        #if os(macOS)
            Divider()
            Button("Open in New Window") { nav.full = page }.disabled(page == nil)
        #endif
    }

    #if os(macOS)
        private var page: FullPage? { nav.paneShown ? nav.current.last.flatMap(FullPage.init) : nil }
    #endif
}

private struct UndoCommands: View {
    let model: AppModel

    var body: some View {
        Button("Undo", action: undo).keyboardShortcut("z")
        Button("Redo") { typed?.redo() }.keyboardShortcut("z", modifiers: [.command, .shift])
    }

    private var typed: UndoManager? {
        #if os(macOS)
            (NSApp.keyWindow?.firstResponder as? NSTextView)?.undoManager
        #else
            (Responder.current() as? any UITextInput) == nil ? nil : Responder.current()?.undoManager
        #endif
    }

    private func undo() {
        if let typed {
            typed.undo()
            return
        }
        guard let toast = model.toast, toast.action != nil else { return }
        toast.onAction?()
        model.toast = nil
    }
}

private struct FindCommands: View {
    let nav: Nav

    var body: some View {
        Button("Find in Chat") { nav.findInChat() }.keyboardShortcut("f")
        Button("Find Next") { FindInChat.shared.finder.next() }.keyboardShortcut("g")
        Button("Find Previous") { FindInChat.shared.finder.previous() }.keyboardShortcut("g", modifiers: [.command, .shift])
    }
}

private struct GoCommands: View {
    let nav: Nav
    let model: AppModel
    let open: String?

    var body: some View {
        Button("Inbox") { nav.select(.inbox) }.keyboardShortcut("i", modifiers: [.command, .shift])
        Button("Agenda") { nav.select(.agenda) }.keyboardShortcut("a", modifiers: [.command, .shift])
        Button("Machines") { nav.select(.machines) }.keyboardShortcut("m", modifiers: [.command, .shift])
        Button("Agents") { nav.select(.agents) }
        Button("Keys") { nav.select(.credentials) }
        Divider()
        Button("Back") { nav.back() }.keyboardShortcut("[").disabled(nav.desk ? !(nav.paneShown && nav.paneGoesBack) : nav.current.isEmpty)
        Divider()
        Button("Next Project") { step(1) }.keyboardShortcut(.downArrow, modifiers: [.command, .option])
        Button("Previous Project") { step(-1) }.keyboardShortcut(.upArrow, modifiers: [.command, .option])
    }

    private func step(_ by: Int) {
        if let p = Desk.neighbor(of: open, in: model.projects.map(\.id), by: by) { nav.select(.chat(p)) }
    }
}
