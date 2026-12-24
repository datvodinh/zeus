import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DeskMain: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let chat: String?
    @State private var way = Way()

    var body: some View {
        let _ = way.turn(to: at)
        page.modifier(Arrives(by: way.sign * 10)).id(key)
    }

    private var at: Int {
        switch nav.tab {
        case .inbox, .search: 0
        case .agenda: 1
        case .machines: 2
        case .projects: nav.archived ? .max : 3 + (model.projects.firstIndex { $0.id == chat } ?? 0)
        }
    }

    private var key: String {
        nav.tab == .projects ? nav.archived ? "archived" : "chat:\(chat ?? "")" : "\(nav.tab)"
    }

    @ViewBuilder private var page: some View {
        switch nav.tab {
        case .projects where nav.archived: ArchivedScreen().modifier(TopFade())
        case .projects:
            if let chat {
                ChatScreen(project: chat).modifier(TopFade())
            } else if model.projectsLoaded {
                DeskFirstRun().modifier(TopFade())
            } else {
                Theme.bg.ignoresSafeArea().bar(BarName(name: "", plain: true))
            }
        case .inbox, .search: InboxScreen()
        case .agenda: AgendaScreen().modifier(TopFade())
        case .machines: MachinesScreen().modifier(TopFade())
        }
    }
}

struct Arrives: ViewModifier {
    let by: CGFloat
    @State private var here = false

    func body(content: Content) -> some View {
        content
            .offset(y: here ? 0 : by)
            .opacity(here ? 1 : 0)
            .onAppear { withAnimation(.settle) { here = true } }
    }
}

private struct DeskFirstRun: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        ScrollView {
            VStack(spacing: 0) {
                Nothing("Start your first project", mood: .hello, item: "bulb") {
                    Button("New Project") { nav.newProject = true }.buttonStyle(.main).accessibilityIdentifier("first-new-project")
                }
                .padding(.top, Kit.pick(40, pad: 60, mac: 72))
                .padding(.bottom, 48)
                GettingStarted()
            }
            .frame(maxWidth: 640)
            .frame(maxWidth: .infinity)
        }
        .screen()
        .bar(BarName(name: "", plain: true))
        .region("first-run")
    }
}
