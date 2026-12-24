#if os(macOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    struct MacSettings: View {
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav
        @AppStorage("settingsTab") private var page = SettingsPage.accounts

        var body: some View {
            VStack(spacing: 14) {
                SettingsTabs(page: $page).padding(.top, 8)
                SettingsBody(page: page)
            }
            .frame(width: 632)
            .fixedSize(horizontal: false, vertical: true)
            .navigationTitle(page.tab)
            .toolbarBackgroundVisibility(.hidden, for: .windowToolbar)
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
    }
#endif
