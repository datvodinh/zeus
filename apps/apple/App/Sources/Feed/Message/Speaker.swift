import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Speaker: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let words: String
    var target: ThreadTarget?

    var body: some View {
        if let target {
            Button {
                nav.openThread(target.thread, at: target)
            } label: {
                label
            }
            .buttonStyle(.lightPress)
            .contextMenu {
                ThreadMenu(id: target.thread, state: client.thread(target.thread).thread?.state ?? "", model: model, nav: nav)
            }
            .accessibilityIdentifier("connector")
        } else {
            label.accessibilityIdentifier("from-line")
        }
    }

    private var label: some View {
        Text(words)
            .words(.sub, .semibold)
            .foregroundStyle(Theme.text2)
            .lineLimit(1)
            .contentShape(Rectangle())
            .padding(.bottom, 2)
    }
}
