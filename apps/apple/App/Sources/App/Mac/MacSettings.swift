#if os(macOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    struct MacSettings: View {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav
        @AppStorage("settingsTab") private var page = SettingsPage.accounts

        var body: some View {
            TabView(selection: $page) {
                tab(.accounts)
                tab(.appearance)
                tab(.notifications)
                tab(.approvals)
                tab(.network)
                tab(.backup)
                tab(.advanced)
            }
            .frame(width: 632)
            .environment(\.asForm, true)
            .environment(\.ground, .sheet)
            .containerBackground(Theme.sheet, for: .window)
            .modifier(SaysHere(id: "settings"))
            .task { await model.loadSettings() }
            .onChange(of: nav.settingsPath, initial: true) { _, path in
                guard let asked = path.last else { return }
                page = asked
                nav.settingsPath = []
            }
            .region("settings")
        }

        private func tab(_ page: SettingsPage) -> some TabContent<SettingsPage> {
            Tab(page.tab, systemImage: page.icon, value: page) { SettingsBody(page: page) }
        }
    }
#endif
