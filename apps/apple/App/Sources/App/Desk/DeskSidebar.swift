import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct DeskSidebar: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    static var edge: CGFloat { Kit.pick(8, pad: 12, mac: 8) }

    var body: some View {
        let _ = noted("sidebar")
        VStack(spacing: 0) {
            #if os(iOS)
                HStack(spacing: 0) {
                    Spacer(minLength: 0)
                    SideToggle(inside: true).buttonStyle(BarIcon())
                }
                .frame(height: 48, alignment: .top)
                .padding(.trailing, Self.edge)
            #endif
            VStack(spacing: 0) {
                find
                SideRow("tab-inbox", "Inbox", on: nav.tab == .inbox) {
                    nav.select(.inbox)
                } aside: {
                    let waiting = client.inbox().waiting
                    if waiting > 0 { Badge(waiting).accessibilityIdentifier("inbox-badge") }
                }
                .accessibilityIdentifier("side-inbox")
                SideRow("tab-calendar", "Agenda", on: nav.tab == .agenda) { nav.select(.agenda) }.accessibilityIdentifier("side-schedules")
                SideRow("tab-monitor", "Machines", on: nav.tab == .machines) { nav.select(.machines) }.accessibilityIdentifier("side-machines")
                head
            }
            .padding(.horizontal, Self.edge)
            list
            me.padding(.horizontal, Self.edge).padding(.top, 4).padding(.bottom, Self.edge)
        }
        .frame(maxHeight: .infinity, alignment: .top)
        .modifier(SidePanel())
        .environment(\.ground, .pane)
        #if os(macOS)
            .toolbar {
                if nav.sideShown {
                    ToolbarSpacer(.flexible, placement: .primaryAction)
                    ToolbarItem(placement: .primaryAction) { SideToggle(inside: true).buttonStyle(BarIcon()).offset(x: 4).modifier(Dims()) }
                    .sharedBackgroundVisibility(.hidden)
                }
            }
        #endif
        .modifier(DeskSidebarKeys())
        .region("sidebar")
        .task(id: "side") { await client.watching([Streams.inbox, Streams.fleet]) }
        .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.chat($0.id) }) }
    }

    private var find: some View {
        Button {
            nav.select(.search)
        } label: {
            HStack(spacing: Kit.pick(6, pad: 10, mac: 6)) {
                Image(systemName: "magnifyingglass")
                    .font(.system(size: Kit.pick(17, pad: 17, mac: 13), weight: .medium))
                    .frame(width: SideRow<EmptyView>.column)
                    .accessibilityHidden(true)
                Text("Search").font(.role(.body, .regular))
                Spacer(minLength: 0)
                if Kit.pointer {
                    Text(verbatim: "\u{2318}K").font(.system(size: CGFloat(11).grown, weight: .medium)).tracking(0.44).accessibilityHidden(true)
                }
            }
            .foregroundStyle(Theme.text3)
            .padding(.horizontal, 8)
            .frame(height: Kit.pick(44, pad: 44, mac: 32))
            .background(Theme.well, in: .capsule)
            .contentShape(Capsule())
        }
        .buttonStyle(.press)
        .padding(.bottom, 8)
        .accessibilityLabel("Search")
        .accessibilityIdentifier("side-search")
    }

    private var head: some View {
        HStack(alignment: .bottom, spacing: 0) {
            Text("Projects")
                .font(.role(.small, .semibold))
                .foregroundStyle(Theme.text3)
                .frame(height: Kit.pick(24, pad: 44, mac: 24))
                .accessibilityAddTraits(.isHeader)
            Spacer(minLength: 0)
            RoundButton("plus", label: "New Project", size: Kit.pick(44, pad: 44, mac: 24)) { nav.newProject = true }
                .help("New Project (\u{2318}N)")
                .accessibilityIdentifier("new-project")
        }
        .padding(.leading, Kit.pick(12, pad: 12, mac: 11))
        .padding(.trailing, Kit.pick(2, pad: 0, mac: 2))
        .padding(.bottom, Kit.pick(0, pad: 0, mac: 2))
        .frame(height: Kit.pick(48, pad: 48, mac: 38), alignment: .bottom)
    }

    private var list: some View {
        ScrollView {
            LazyVStack(spacing: 0) {
                ForEach(model.projects, id: \.id) { SideProject(project: $0) }
                if !model.archived.isEmpty {
                    SideRow("archivebox", "Archived", on: nav.archived) {
                        nav.select(.archived)
                    } aside: {
                        Text("\(model.archived.count)").font(.role(.small)).monospacedDigit().foregroundStyle(Theme.text3)
                    }
                    .accessibilityIdentifier("side-archived")
                }
            }
            .padding(.horizontal, Self.edge)
            .padding(.bottom, 24)
            .animation(.settle, value: model.projects.map(\.id))
        }
        .scrollIndicators(.never)
        .region("side-projects")
    }

    private var me: some View {
        let name = [model.authState?.name, model.authState?.email].compactMap { $0 }.first { !$0.isEmpty } ?? "You"
        return Button {
            nav.account = true
        } label: {
            SideLine {
                Face(size: Kit.pick(32, pad: 32, mac: 24)).offset(y: -1.5)
            } words: {
                Text(name).foregroundStyle(Theme.text)
            }
        }
        .buttonStyle(.row(Kit.now.radius.row))
        .help("Settings (\u{2318},)")
        .accessibilityLabel("\(name), settings")
        .accessibilityIdentifier("side-account")
    }
}

struct SideBack: View {
    static let edge: CGFloat = 8

    var body: some View { Color.clear.panel(Kit.pick(26, pad: 26, mac: 18)) }
}

private struct SidePanel: ViewModifier {
    @Environment(\.deskTop) private var top

    func body(content: Content) -> some View {
        #if os(macOS)
            if #available(macOS 27, *) {
                content
                    .padding([.leading, .bottom], SideBack.edge)
                    .background { SideBack().padding([.leading, .vertical], SideBack.edge).background(Theme.bg).ignoresSafeArea() }
            } else {
                content.background { Rectangle().fill(Theme.panel).ignoresSafeArea() }
            }
        #else
            content.background { SideBack() }.padding(.top, top).padding([.leading, .bottom], SideBack.edge).ignoresSafeArea(edges: .bottom)
        #endif
    }
}

private struct SideLine<Mark: View, Words: View>: View {
    @ViewBuilder let mark: Mark
    @ViewBuilder let words: Words

    var body: some View {
        HStack(spacing: Kit.pick(10, pad: 10, mac: 6)) {
            mark.frame(width: SideRow<EmptyView>.column)
            words.font(.role(.body, .medium)).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, 8)
        .frame(height: Kit.pick(48, pad: 48, mac: 32))
    }
}

private struct SideRow<Aside: View>: View {
    static var column: CGFloat { Kit.pick(32, pad: 32, mac: 24) }

    let icon: String
    let words: String
    let on: Bool
    let action: () -> Void
    let aside: Aside

    init(_ icon: String, _ words: String, on: Bool, action: @escaping () -> Void, @ViewBuilder aside: () -> Aside = { EmptyView() }) {
        self.icon = icon
        self.words = words
        self.on = on
        self.action = action
        self.aside = aside()
    }

    var body: some View {
        Button(action: action) {
            SideLine {
                PlaceIcon(name: icon).foregroundStyle(on ? Theme.text : Theme.text2)
            } words: {
                HStack(spacing: 6) {
                    Text(words).foregroundStyle(Theme.text).frame(maxWidth: .infinity, alignment: .leading)
                    aside
                }
            }
        }
        .buttonStyle(SidePress(on: on, opens: action))
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

/// With a pointer a place opens as you press its row, like in every sidebar on a Mac. A finger there may want to scroll.
private struct SidePress: ButtonStyle {
    let on: Bool
    let opens: () -> Void

    func makeBody(configuration: Configuration) -> some View {
        RowPress(radius: Kit.now.radius.row, on: on).makeBody(configuration: configuration)
            .onChange(of: configuration.isPressed) { _, down in if down, Kit.pointer { opens() } }
    }
}

private struct SideProject: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project

    var body: some View { SideProjectRow(project: project, on: nav.opened(of: model.projects) == project.id) }
}

private struct SideProjectRow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project
    let on: Bool

    var body: some View {
        Button(action: open) {
            SideLine {
                Face(project.look, mood: project.mood, size: Kit.pick(32, pad: 32, mac: 24)).offset(y: -1.5).opacity(project.muted ? 0.55 : 1)
                    .readiesPages(of: project)
            } words: {
                Text(project.name)
                    .fontWeight(project.asks ? .bold : .medium)
                    .foregroundStyle(project.muted ? Theme.text3 : Theme.text)
            }
        }
        .buttonStyle(SidePress(on: on, opens: open))
        .animation(.fade, value: project.muted)
        .contextMenu { ProjectMenu(model: model, nav: nav, project: project) }
        .accessibilityLabel(said)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("project-row")
    }

    private func open() { nav.select(.chat(project.id)) }

    private var said: String {
        let state = project.mood == .ask ? ", needs you" : project.mood == .work ? ", at work" : ""
        return "\(project.name)\(state)\(project.muted ? ", muted" : "")"
    }
}
