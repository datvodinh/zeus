import ClientKit
import Components
import DesignSystem
import Mochi
import SwiftUI

struct Root: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        ZStack(alignment: .bottom) {
            Group {
                switch model.phase {
                case .loading:
                    ConnectingView()
                case .needBroker:
                    BrokerScreen()
                case .unreachable(_, let offline):
                    StateView(
                        scene: offline ? .offline : .error,
                        title: offline ? "You\u{2019}re offline" : "Can\u{2019}t reach server",
                        button: "Try Again", buttonID: "try-again", glass: true
                    ) {
                        await model.refresh()
                    }
                    .region("cold-offline")
                    .task(id: Connectivity.shared.pathOK) {
                        if Connectivity.shared.pathOK { await model.refresh() }
                    }
                case .signedOut(let st):
                    SignInScreen(state: st)
                case .needPasskey:
                    PasskeyStepScreen()
                case .signedIn:
                    if let client = model.client {
                        SignedIn().environment(client)
                    } else {
                        Dots().frame(maxWidth: .infinity, maxHeight: .infinity)
                    }
                }
            }
            .background(Theme.bg.ignoresSafeArea())
            ToastView()
        }
        .tint(Theme.text)
        .toggleStyle(.board)
        .foregroundStyle(Theme.text)
    }
}

struct SignedIn: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    #if os(iOS)
        @Environment(\.horizontalSizeClass) private var size
    #endif

    private var layout: AppLayout {
        #if os(iOS)
            AppLayout.of(mac: false, phone: UIDevice.current.userInterfaceIdiom == .phone, compactWidth: size == .compact)
        #else
            .desk
        #endif
    }

    /// A new workspace: not onboarded and no project yet.
    private var onboarding: Bool { model.settings.map { !$0.onboarded } ?? false && model.projects.isEmpty }

    var body: some View {
        @Bindable var nav = nav
        Group {
            if onboarding {
                OnboardingFlow()
            } else if layout == .desk {
                DeskRoot()
            } else {
                PhoneRoot()
            }
        }
        .onChange(of: layout, initial: true) { _, l in nav.lay(l) }
        .environment(\.online, client.connection == .open && model.debugState != "offline")
        .modifier(Haptics(tick: model.hapticTick))
        .onChange(of: client.connection) { _, c in
            if c == .signedOut { Task { await model.refresh() } }
        }
        .sheet(isPresented: $nav.newProject) {
            NewProjectSheet { id in
                nav.newProject = false
                nav.select(.chat(id))
            }
        }
        .task { await Push.shared.register(client: client) }
        .task(id: ObjectIdentifier(client)) { await GlanceWriter.shared.start(model: model, client: client) }
    }
}

/// Plays the model's haptic ticks: iPhone only, one per user action.
struct Haptics: ViewModifier {
    let tick: AppModel.HapticTick?

    func body(content: Content) -> some View {
        #if os(iOS)
            content.sensoryFeedback(trigger: tick) { _, new in
                switch new?.kind {
                case .send, .turnDone: .impact(weight: .light)
                case .success: .success
                case .deny: .impact(weight: .medium)
                case .stop: .impact(flexibility: .rigid)
                case .warning: .warning
                case .error: .error
                case nil: nil
                }
            }
        #else
            content
        #endif
    }
}

/// iPhone: four tabs (Projects, Inbox, Schedules, Machines) in the floating glass tab bar, drawn as icons alone (their
/// names are for VoiceOver and the tests). The account, a project's
/// panel, approvals and new schedules open as sheets over whatever you were on.
struct PhoneRoot: View {
    @Environment(Nav.self) private var nav
    @Environment(Client.self) private var client
    @Namespace private var zoom

    var body: some View {
        @Bindable var nav = nav
        let inbox = client.inbox()
        TabView(selection: $nav.tab) {
            Tab(value: PhoneTab.projects) {
                NavigationStack(path: $nav.projectsPath) {
                    ProjectsScreen()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .projects)
                .environment(\.coverZoom, zoom)
            } label: {
                Image(systemName: "bubble.left.and.bubble.right")
            }
            .accessibilityLabel("Projects")
            Tab(value: PhoneTab.inbox) {
                NavigationStack(path: $nav.inboxPath) {
                    InboxScreen()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .inbox)
            } label: {
                Image(systemName: "tray")
            }
            .accessibilityLabel("Inbox")
            .badge(inbox.needsYou)
            Tab(value: PhoneTab.schedules) {
                NavigationStack(path: $nav.schedulesPath) {
                    SchedulesHome()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .schedules)
            } label: {
                Image(systemName: "calendar")
            }
            .accessibilityLabel("Schedules")
            Tab(value: PhoneTab.machines) {
                NavigationStack(path: $nav.machinesPath) {
                    MachinesScreen()
                        .modifier(TabBarShown())
                        .navigationDestination(for: Route.self) { RouteView(route: $0) }
                }
                .environment(\.phoneTab, .machines)
            } label: {
                Image(systemName: "desktopcomputer")
            }
            .accessibilityLabel("Machines")
        }
        .tint(Theme.text)
        .modifier(WarmTabs())
        .modifier(RootSheets())
        .task(id: "inbox") { await client.watching([Streams.inbox]) }
        #if DEBUG && os(iOS)
            .overlay(alignment: .topLeading) { if ChromeProbe.on { ChromeProbeMark() } }
            .onChange(of: nav.tab) { _, t in ChromeProbe.shared.mark("tab \(t)") }
            .onChange(of: nav.projectsPath) { _, p in ChromeProbe.shared.mark("projects \(Self.top(p))") }
            .onChange(of: nav.inboxPath) { _, p in ChromeProbe.shared.mark("inbox \(Self.top(p))") }
            .onChange(of: nav.schedulesPath) { _, p in ChromeProbe.shared.mark("schedules \(Self.top(p))") }
            .onChange(of: nav.machinesPath) { _, p in ChromeProbe.shared.mark("machines \(Self.top(p))") }
        #endif
    }

    #if DEBUG && os(iOS)
        private static func top(_ p: [Route]) -> String {
            "\(p.count) " + (p.last.map { String(String(describing: $0).prefix { $0 != "(" }) } ?? "root")
        }
    #endif
}

/// The sheets and the picture in picture that open over the phone's tabs and the Mac's window. The Mac's account is its
/// Settings window.
struct RootSheets: ViewModifier {
    @Environment(Nav.self) private var nav
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client

    func body(content: Content) -> some View {
        @Bindable var nav = nav
        content
            .sheet(isPresented: $nav.archived) { NavigationStack { ArchivedScreen() } }
            .onChange(of: model.deleted?.id) { _, id in
                guard let id else { return }
                nav.forget(id) { client.core.thread(id: $0).thread == nil }
            }
            #if os(iOS)
                .sheet(isPresented: $nav.account) { AccountSheet() }
            #endif
            // On the Mac Project Settings is a popover from the chat's title (`ChatBar`).
            #if os(iOS)
                .sheet(item: Binding(get: { nav.projectSettings.map(SheetKey.init) }, set: { nav.projectSettings = $0?.id })) { k in
                    ProjectSettingsSheet(project: k.id)
                }
            #else
                .sheet(item: Binding(get: { nav.coordinatorPage.map(SheetKey.init) }, set: { nav.coordinatorPage = $0?.id })) { k in
                    CoordinatorSheet(project: k.id)
                }
            #endif
            .sheet(item: Binding(get: { nav.approval.map(SheetKey.init) }, set: { nav.approval = $0?.id })) { k in
                ApprovalSheet(id: k.id)
            }
            .sheet(item: Binding(get: { nav.newThreadFrom.map(SheetKey.init) }, set: { nav.newThreadFrom = $0?.id })) { k in
                NewThreadSheet(from: k.id)
            }
            .overlay { if let id = nav.pip, !nav.top(.thread(id)) { PipScreen(id: id) } }
            .sheet(isPresented: $nav.newSchedule) {
                NewScheduleSheet(project: nav.newScheduleProject) { s in
                    nav.newSchedule = false
                    nav.select(.schedule(s.project, s.id))
                }
            }
    }
}

/// An id that a sheet opens for.
struct SheetKey: Identifiable, Hashable {
    let id: String
}

/// Cold start with nothing cached: Mochi at work while the app reaches the broker.
private struct ConnectingView: View {
    var body: some View {
        VStack(spacing: 0) {
            Face(mood: .work, size: CGFloat(200).grown, seat: .large)
            Text("Connecting to your machines")
                .font(.scaled(size: 24, weight: .semibold))
                .foregroundStyle(Theme.text)
                .multilineTextAlignment(.center)
                .padding(.top, 18)
        }
        .padding(.horizontal, 32)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .region("connecting")
    }
}
