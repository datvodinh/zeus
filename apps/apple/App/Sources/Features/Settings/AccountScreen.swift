#if os(iOS)
    import ClientKit
    import DesignSystem
    import Mochi
    import SwiftUI

    struct AccountScreen: View {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav

        var body: some View {
            @Bindable var nav = nav
            NavigationStack(path: $nav.settingsPath) {
                AccountPage()
                    .navigationDestination(for: SettingsPage.self) { page in
                        SettingsBody(page: page).bar(BarName(name: page.title, plain: true))
                    }
            }
            .overlay(alignment: .bottom) { UndoCapsule() }
            .task { await model.loadSettings() }
        }
    }

    private struct AccountPage: View {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav

        var body: some View {
            Page {
                VStack(spacing: 14) {
                    Face(size: 104, seat: .large)
                    Text(model.authState?.called ?? "")
                        .words(.title)
                        .foregroundStyle(Theme.text)
                        .lineLimit(1)
                        .minimumScaleFactor(0.7)
                        .accessibilityAddTraits(.isHeader)
                }
                .padding(.top, -20)
                .padding(.bottom, 10)
                LookCard()
                Rows {
                    ForEach([SettingsPage.accounts, .notifications, .approvals, .network, .backup, .advanced]) { page in
                        Cell(page.title, value: words(page), chevron: true) { nav.settingsPath.append(page) }
                            .accessibilityIdentifier("go-\(page.rawValue)")
                    }
                }
                SignOut()
            }
            .keeps(Stores.backups)
            .bar(BarName(name: "", plain: true, closes: true))
            .region("settings-phone")
        }

        private func words(_ page: SettingsPage) -> String {
            if page == .accounts { return model.authState?.email ?? "" }
            if page == .backup { return backup }
            guard let s = model.settings else { return "" }
            return switch page {
            case .notifications: s.quietHours.isEmpty ? "Always" : "Quiet \(SettingsWords.quiet(s.quietHours))"
            case .approvals: SettingsWords.mode(s.agentMode)
            case .network: s.network.onlyListedHosts ? "Listed hosts" : "Open"
            default: ""
            }
        }

        private var backup: String {
            guard let kept = Stores.backups.now else { return "" }
            guard !kept.publicKey.isEmpty else { return "Off" }
            let last = BackupWords.time(kept.backups.map(\.atMs).max() ?? 0)
            return last.isEmpty ? "On" : last
        }
    }
#endif
