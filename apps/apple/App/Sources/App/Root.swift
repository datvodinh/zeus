import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct Root: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav

    var body: some View {
        ZStack(alignment: .bottom) {
            page.background(Theme.bg.ignoresSafeArea()).accessibilityHidden(true, isEnabled: nav.gate.stands)
            if nav.says, !inInbox { UndoCapsule() }
            if nav.gate.stands { SignInScreen().transition(.identity) }
        }
        .onChange(of: model.phase, initial: true) { _, _ in nav.gate.follows(model) }
        .modifier(WholeWindow())
    }

    /// The Inbox of an iPad and a Mac says it over the question that is open.
    private var inInbox: Bool { if case .signedIn = model.phase { nav.desk && nav.tab == .inbox } else { false } }

    @ViewBuilder private var page: some View {
        switch model.phase {
        case .loading: Connecting()
        case .needBroker: BrokerScreen()
        case .unreachable(_, let offline):
            Trouble(words: offline ? "You\u{2019}re offline" : "Can\u{2019}t reach your server", offline: offline, place: Kit.wide ? .middle : .rest) {
                await model.refresh()
            }
            .region("cold-offline")
            .task(id: Connectivity.shared.pathOK) { if Connectivity.shared.pathOK { await model.refresh() } }
        case .signedOut: Color.clear
        case .needPasskey: PasskeyStepScreen()
        case .signedIn:
            if let client = model.client {
                SignedIn().environment(client)
            } else {
                Connecting()
            }
        }
    }
}

extension AppModel {
    var onboarding: Bool { settings.map { !$0.onboarded } ?? false && projects.isEmpty }
}

private struct WholeWindow: ViewModifier {
    func body(content: Content) -> some View {
        #if os(macOS)
            content
                .frame(minWidth: 800, minHeight: 520)
                .toolbar(removing: .title)
                .toolbarBackgroundVisibility(.hidden, for: .windowToolbar)
                .containerBackground(Theme.bg, for: .window)
        #else
            content
        #endif
    }
}

private struct Connecting: View {
    @State private var late = false

    var body: some View {
        Nothing("Connecting", mood: .work, place: Kit.wide ? .middle : .rest)
            .opacity(late ? 1 : 0)
            .animation(.fade, value: late)
            .task {
                try? await Task.sleep(for: .milliseconds(300))
                late = true
            }
            .region("connecting")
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

    var body: some View {
        Group {
            if model.onboarding {
                OnboardingFlow()
            } else if layout == .desk {
                DeskRoot()
            } else {
                PhoneRoot()
            }
        }
        .onChange(of: layout, initial: true) { _, l in nav.lay(l) }
        .modifier(TellsConnection())
        .modifier(Haptics(tick: model.hapticTick))
        .onChange(of: client.connection) { _, c in if c == .signedOut { Task { await model.refresh() } } }
        .onChange(of: ObjectIdentifier(client), initial: true) { _, _ in
            nav.projectOf = { [weak client] id in client?.thread(id).thread?.project }
            nav.waits = { [weak client] in
                guard let inbox = client?.inbox(), inbox.loaded else { return true }
                return inbox.waiting > 0
            }
        }
        .task { await Push.shared.register(client: client) }
        .task(id: ObjectIdentifier(client)) { await GlanceWriter.shared.start(model: model, client: client) }
        .onChange(of: Appearance.shared.accent) { GlanceWriter.shared.repaint() }
    }
}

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
