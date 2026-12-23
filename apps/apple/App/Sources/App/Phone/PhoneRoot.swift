import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct PhoneRoot: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    @Namespace private var you

    var body: some View {
        @Bindable var nav = nav
        TabView(selection: $nav.tab) {
            Tab(value: PhoneTab.projects) {
                PhoneStack(tab: .projects) { ProjectsScreen() }
            } label: {
                Image(systemName: "bubble.left.and.bubble.right")
            }
            .accessibilityLabel("Projects")
            Tab(value: PhoneTab.inbox) {
                PhoneStack(tab: .inbox) { InboxScreen() }
            } label: {
                Image(systemName: "tray")
            }
            .accessibilityLabel("Inbox")
            .badge(client.inbox().waiting)
            Tab(value: PhoneTab.agenda) {
                PhoneStack(tab: .agenda) { AgendaScreen() }
            } label: {
                Image(systemName: "calendar")
            }
            .accessibilityLabel("Agenda")
            Tab(value: PhoneTab.machines) {
                PhoneStack(tab: .machines) { MachinesScreen() }
            } label: {
                Image(systemName: "desktopcomputer")
            }
            .accessibilityLabel("Machines")
            Tab(value: PhoneTab.search, role: .search) {
                PhoneStack(tab: .search) { SearchScreen() }
            }
            .accessibilityIdentifier("open-search")
        }
        #if os(iOS)
            .tabViewSearchActivation(.searchTabSelection)
        #endif
        .tint(Theme.text)
        .modifier(BadgeColors())
        .modifier(WarmTabs())
        .environment(\.youSpace, you)
        .modifier(AccountCover(space: you))
        .modifier(RootSheets())
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
        .modifier(ProbedTabs())
    }
}

struct PhoneStack<Home: View>: View {
    @Environment(Nav.self) private var nav
    let tab: PhoneTab
    @ViewBuilder let home: Home
    @Namespace private var zoom

    var body: some View {
        NavigationStack(path: nav.path(tab)) {
            home
                .modifier(TabBarShown())
                .navigationDestination(for: Route.self) { RouteView(route: $0) }
        }
        .environment(\.phoneTab, tab)
        .environment(\.zoomSpace, zoom)
    }
}

private struct BadgeColors: ViewModifier {
    func body(content: Content) -> some View {
        #if os(iOS)
            content.onChange(of: Appearance.shared.accent, initial: true) { _, _ in
                let item = UITabBarItem.appearance()
                item.badgeColor = UIColor(Theme.accent)
                item.setBadgeTextAttributes([.foregroundColor: UIColor(Theme.onAccent)], for: .normal)
            }
        #else
            content
        #endif
    }
}

private struct ProbedTabs: ViewModifier {
    @Environment(Nav.self) private var nav

    func body(content: Content) -> some View {
        #if DEBUG && os(iOS)
            content
                .overlay(alignment: .topLeading) { if ChromeProbe.on { ChromeProbeMark() } }
                .onChange(of: nav.tab) { _, t in ChromeProbe.shared.mark("tab \(t)") }
                .onChange(of: nav.projectsPath) { _, p in ChromeProbe.shared.mark("projects \(Self.top(p))") }
                .onChange(of: nav.agendaPath) { _, p in ChromeProbe.shared.mark("agenda \(Self.top(p))") }
                .onChange(of: nav.machinesPath) { _, p in ChromeProbe.shared.mark("machines \(Self.top(p))") }
        #else
            content
        #endif
    }

    #if DEBUG && os(iOS)
        private static func top(_ p: [Route]) -> String {
            "\(p.count) " + (p.last.map { String(String(describing: $0).prefix { $0 != "(" }) } ?? "root")
        }
    #endif
}
