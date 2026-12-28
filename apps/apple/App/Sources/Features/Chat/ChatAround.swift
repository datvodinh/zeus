import ClientKit
import DesignSystem
import SwiftUI

/// What a chat has around its page: its name in the bar, and the sheet that forwards one of its messages.
struct ChatAround: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    var inbox: InInbox?

    func body(content: Content) -> some View {
        let chat = client.chat(project)
        let facts = ChatFacts(model.project(project), fleet: client.fleet(), threads: chat.threads, asking: chat.items.asking)
        content
            .modifier(ForwardHost())
            .bar(title) {
                ChatLine(facts: facts)
            } buttons: {
                if let inbox {
                    inbox.menu
                    ThreadsBeside(project: project)
                } else if !Kit.wide {
                    ThreadsButton(project: project, busy: facts.busy)
                }
            }
    }

    private var title: BarName {
        let p = model.project(project)
        let name = p?.name ?? ""
        return BarName(
            name: name, look: model.look(project), mood: p?.mood, label: inbox == nil ? "\(name), settings" : "Open \(name)", id: "project-name-capsule",
            project: inbox == nil ? project : nil, action: inbox == nil ? nil : { nav.open(.chat(project)) }, feeds: true)
    }
}
