import ClientKit
import DesignSystem
import SwiftUI

struct ThreadMore: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openWindow) private var openWindow
    #endif
    let id: String

    var body: some View {
        let tv = client.thread(id)
        let state = tv.thread?.state ?? ""
        let runs = state == "working" && tv.thread?.active == true
        Menu {
            if state == "paused" {
                Button("Resume") { act("resume") }.accessibilityIdentifier("resume")
            } else if runs {
                Button("Pause") { act("pause") }.accessibilityIdentifier("pause-thread")
            }
            Button("New Thread") { after { nav.newThreadFrom = id } }.accessibilityIdentifier("new-thread")
            Button("Details") { after { nav.threadDetails = id } }.accessibilityIdentifier("toggle-details")
            #if os(macOS)
                if tv.screen?.live == true {
                    Button("Open Screen in New Window") { openWindow(id: MacScenes.screen, value: id) }.accessibilityIdentifier("open-in-new-window")
                }
            #else
                Button(Follows.shared.ids.contains(id) ? "Stop Following" : "Follow on Lock Screen") { Follows.shared.toggle(id) }
                    .accessibilityIdentifier("follow")
            #endif
            Divider()
            if state == "done" {
                Button("Reopen") { act("reopen") }.accessibilityIdentifier("reopen")
            } else {
                Button("Resolve") { act("resolve") }.accessibilityIdentifier("resolve")
            }
            if runs { Button("Stop", role: .destructive) { act("stop") }.accessibilityIdentifier("stop-thread") }
        } label: {
            Image(systemName: "ellipsis")
        }
        .menuIndicator(.hidden)
        .menuOrder(.fixed)
        .accessibilityLabel("More")
        .accessibilityIdentifier("thread-more")
    }

    private func act(_ action: String) { Task { await model.act(id, action) } }

    private func after(_ open: @escaping @MainActor () -> Void) {
        Task {
            if !Kit.wide { try? await Task.sleep(for: .milliseconds(350)) }
            withAnimation(.settle) { open() }
        }
    }
}
