import ClientKit
import DesignSystem
import SwiftUI

struct ThreadMore: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String

    var body: some View {
        let tv = client.thread(id)
        let state = tv.thread?.state ?? ""
        let runs = state == "working" && tv.thread?.active == true
        MoreMenu(id: "thread-more") {
            if state == "paused" {
                Button("Resume") { act("resume") }.accessibilityIdentifier("resume")
            } else if runs {
                Button("Pause") { act("pause") }.accessibilityIdentifier("pause-thread")
            }
            Button("New Thread") { if let t = tv.thread { nav.newThread(in: t.project, from: id) } }.accessibilityIdentifier("new-thread")
            #if os(macOS)
                if let screen = tv.screen, screen.live {
                    Button("Open Screen in New Window") { nav.open(.desktop(client.desktop(of: screen.run))) }.accessibilityIdentifier("open-in-new-window")
                }
            #else
                Button(Follows.shared.ids.contains(id) ? "Stop Following" : "Follow on Lock Screen") { Follows.shared.toggle(id) }
                    .accessibilityIdentifier("follow")
            #endif
            if let own = tv.thread?.inbound, !own.isEmpty { OwnChoice(id: id, own: own, model: model) }
            Divider()
            if state == "done" {
                Button("Reopen") { act("reopen") }.accessibilityIdentifier("reopen")
            } else {
                Button("Mark as Done") { act("resolve") }.accessibilityIdentifier("resolve")
            }
        }
    }

    private func act(_ action: String) { Task { await model.act(id, action) } }
}

private struct OwnChoice: View {
    let id: String
    let own: String
    let model: AppModel

    var body: some View {
        Picker("Threads can message", selection: choice) {
            ForEach([("", "As in Settings")] + SettingsWords.inbound, id: \.0) { key, words in Text(words).tag(key) }
        }
        .pickerStyle(.menu)
        .toggleStyle(.automatic)
        .accessibilityIdentifier("inbound")
    }

    private var choice: Binding<String> {
        Binding {
            own
        } set: { next in
            Task {
                await model.run(
                    .threadSetInbound(
                        .with {
                            $0.thread = id
                            $0.inbound = next
                        }))
            }
        }
    }
}
