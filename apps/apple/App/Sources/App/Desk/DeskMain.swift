import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DeskMain: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var way = Way()
    #if os(macOS)
        @State private var chats = KeptPages<MacChat>()
    #endif

    var body: some View {
        let _ = noted("main")
        let way = way.turned(to: at)
        ZStack {
            page(from: way.sign * 10)
                .modifier(ComesAsOne())
                .zIndex(-Double(way.turns))
                .id(without("group") ? key + " loose" : key)
                .transition(Takeover(from: way.sign * 10, covers: true, grouped: !without("group")))
        }
        .animation(.settle, value: key)
    }

    private var chat: String? { nav.chat(of: model.projects) }

    private var at: Int {
        switch nav.tab {
        case .inbox, .search: 0
        case .agenda: 1
        case .machines: 2
        case .projects: nav.archived ? .max : 3 + (model.projects.firstIndex { $0.id == chat } ?? 0)
        }
    }

    /// On a Mac all chats are one page, which keeps those you were in.
    private var key: String {
        guard nav.tab == .projects else { return "\(nav.tab)" }
        return nav.archived ? "archived" : Kit.pointer && chat != nil && !without("kept") ? "chats" : "chat:\(chat ?? "")"
    }

    @ViewBuilder private func page(from: CGFloat) -> some View {
        switch nav.tab {
        case .projects where nav.archived: ArchivedScreen().modifier(TopFade())
        case .projects:
            if let chat {
                #if os(macOS)
                    if without("kept") {
                        ChatScreen(project: chat).modifier(TopFade())
                    } else {
                        KeptPlace(pages: chats, from: from) { MacChat(id: chat, around: $0) }.modifier(ChatAround(project: chat))
                    }
                #else
                    ChatScreen(project: chat).modifier(TopFade())
                #endif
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

/// The page that comes moves as one: animated, its own first rows and its glass came in on their own too, so it was
/// dim for as long as the old page took to fade.
struct ComesAsOne: ViewModifier {
    @State private var came = Date()
    /// When a page that was kept came back.
    var since: Date?

    func body(content: Content) -> some View {
        content.transaction {
            guard Date().timeIntervalSince(since ?? came) < 0.4 else { return }
            $0.animation = nil
            $0.disablesAnimations = true
        }
    }
}

/// Trial only: the group can be left out.
private struct Grouped: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View { if on { content.compositingGroup() } else { content } }
}

struct Takeover: Transition {
    var from: CGFloat = 0
    var covers = false
    var grouped = true

    func body(content: Content, phase: TransitionPhase) -> some View {
        let leaves = phase == .didDisappear
        let comes = phase == .willAppear
        content
            .modifier(Grouped(on: grouped))
            .offset(y: comes ? from : 0)
            .opacity(leaves || comes && !covers ? 0 : 1)
            .allowsHitTesting(!leaves)
            .accessibilityHidden(true, isEnabled: leaves)
            .transformEnvironment(\.covered) { if leaves { $0 = true } }
    }
}

private struct DeskFirstRun: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        ScrollView {
            VStack(spacing: 0) {
                Nothing("Start your first project", mood: .hello, item: "bulb", place: .bare) {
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
