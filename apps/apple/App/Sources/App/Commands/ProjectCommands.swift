import AppRules
import ClientKit
import SwiftUI

struct ProjectCommands: View {
    let nav: Nav
    let model: AppModel
    let project: Project?

    var body: some View {
        Group {
            Button(project?.pinned == true ? "Unpin" : "Pin") { flag { await model.setFlags($0.id, pinned: !$0.pinned) } }
            Button(project?.muted == true ? "Unmute" : "Mute") { flag { await model.setFlags($0.id, muted: !$0.muted) } }
            Button("Look\u{2026}") { settings(.look) }
            Divider()
            Button("Project Settings\u{2026}") { settings(.main) }.keyboardShortcut("i")
            Divider()
            Button("Archive") { if let project { model.archive(project) } }
        }
        .disabled(project == nil)
    }

    private func flag(_ change: @escaping (Project) async -> Void) {
        if let project { Task { await change(project) } }
    }

    private func settings(_ part: ProjectPart) {
        guard let project else { return }
        if nav.desk { nav.projectSettings = ProjectPopover(project: project.id, part: part) } else { nav.open(.project(project.id)) }
    }
}

struct ThreadCommands: View {
    let nav: Nav
    let model: AppModel

    var body: some View {
        let tv = shown.flatMap { model.client?.thread($0) }
        let state = tv?.thread?.state ?? ""
        let runs = state == "working" && tv?.thread?.active == true
        let plan = shown != nil && nav.threadPlan == shown
        let details = shown != nil && nav.threadDetails == shown
        Button(plan ? "Hide Plan" : "Show Plan") { withAnimation(.travel) { nav.threadPlan = plan ? nil : shown } }.disabled(tv?.plan.isEmpty != false)
        Button(details ? "Hide Details" : "Show Details") { withAnimation(.settle) { nav.threadDetails = details ? nil : shown } }.disabled(shown == nil)
        Divider()
        Button(state == "paused" ? "Resume" : "Pause") { act(state == "paused" ? "resume" : "pause") }.disabled(state != "paused" && !runs)
        Button("Stop") { act("stop") }.keyboardShortcut(".").disabled(!runs)
        Button(state == "done" ? "Reopen" : "Mark as Done") { act(state == "done" ? "reopen" : "resolve") }
            .keyboardShortcut("r", modifiers: [.command, .shift])
            .disabled(shown == nil)
        Divider()
        Button("New Thread from Here\u{2026}") { nav.newThreadFrom = shown }.disabled(shown == nil)
        Button("Open Screen in New Window") { if let run = tv?.screen?.run, let client = model.client { nav.open(.desktop(client.desktop(of: run))) } }
            .disabled(tv?.screen?.live != true)
    }

    private var shown: String? {
        guard !nav.desk || nav.paneShown, case .thread(let id)? = nav.current.last else { return nil }
        return id
    }

    private func act(_ action: String) {
        if let shown { Task { await model.act(shown, action) } }
    }
}
