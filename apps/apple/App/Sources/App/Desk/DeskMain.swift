import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DeskMain: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    @State private var turns = Turns()
    #if os(macOS)
        @Environment(\.kept) private var kept
    #endif

    var body: some View {
        let turns = turns.turned(to: key, on: nav.tab, at: at)
        ZStack {
            page
                .environment(\.deskTab, nav.tab)
                .modifier(ComesAsOne())
                .zIndex(-Double(turns.count))
                .id(key)
                .transition(Takeover(from: turns.rises, covers: true))
        }
        .transaction(value: nav.tab) { $0.animation = .place }
        .animation(.settle, value: key)
    }

    private var chat: String? { nav.chat(of: model.projects) }

    /// In the order of the list, from the top.
    private var at: Int { nav.archived ? .max : model.projects.firstIndex { $0.id == chat } ?? 0 }

    /// On a Mac all chats are one page, which keeps those you were in.
    private var key: String {
        guard nav.tab == .projects else { return "\(nav.tab)" }
        return nav.archived ? "archived" : Kit.pointer && chat != nil ? "chats" : "chat:\(chat ?? "")"
    }

    /// A chat of a Mac goes on under the list and the pane. What stands around it, and every other page, does not.
    private var page: some View {
        #if os(macOS)
            ZStack {
                if nav.tab == .projects, !nav.archived, let chat, let kept {
                    KeptPlace(pages: kept.chats) { MacChat(id: chat, around: $0) }
                }
                shown.modifier(Shown(tab: nav.tab))
            }
        #else
            shown.modifier(Shown(tab: nav.tab))
        #endif
    }

    @ViewBuilder private var shown: some View {
        switch nav.tab {
        case .projects where nav.archived: ArchivedScreen().modifier(TopFade())
        case .projects:
            if let chat {
                #if os(macOS)
                    Color.clear.modifier(ChatAround(project: chat))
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
        case .machines: MachinesDesk().modifier(TopFade())
        case .agents: AgentsDesk().modifier(TopFade())
        case .keys: KeysDesk().modifier(TopFade())
        }
    }
}

/// The pages that take over from each other in one part of the window, each below the one before it. From one project to another
/// a page comes from where that stands in the list. In another place of the app it stands still from the first picture.
@MainActor
final class Turns {
    private(set) var count = 0
    private(set) var rises: CGFloat = 0
    private var last: (key: String, tab: PhoneTab, at: Int)?

    func turned(to key: String, on tab: PhoneTab, at: Int = 0) -> Turns {
        if let last, last.key != key {
            count += 1
            rises = last.tab != tab ? 0 : at < last.at ? -10 : 10
        }
        last = (key, tab, at)
        return self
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

struct Takeover: Transition {
    var from: CGFloat = 0
    var covers = false

    func body(content: Content, phase: TransitionPhase) -> some View {
        let leaves = phase == .didDisappear
        let comes = phase == .willAppear
        content
            .compositingGroup()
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
