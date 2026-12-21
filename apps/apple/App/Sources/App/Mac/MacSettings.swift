#if os(macOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    /// The Mac's Settings window (design system 03, Settings): a tab for each group, as a Mac's Settings window has,
    /// in place of a list whose rows push pages. It opens on the tab you left.
    struct MacSettings: View {
        enum Pane: String, CaseIterable {
            case general, appearance, approvals, notifications, network, account, backup, advanced

            var label: String { rawValue.capitalized }

            var icon: String {
                switch self {
                case .general: "gearshape"
                case .appearance: "paintbrush"
                case .approvals: "checkmark.shield"
                case .notifications: "bell"
                case .network: "network"
                case .account: "person.crop.circle"
                case .backup: "externaldrive"
                case .advanced: "slider.horizontal.3"
                }
            }
        }

        @Environment(AppModel.self) private var model
        @AppStorage("settingsTab") private var pane = Pane.general
        @AppStorage("menuBar") private var menuBar = true

        var body: some View {
            Group {
                if let client = model.client {
                    Loading(ready: model.settings != nil, failed: client.loadFailure("settings", loaded: model.settings != nil, model: model)) {
                        tabs
                    } skeleton: {
                        CellsSkeleton(groups: [2, 3, 2])
                    }
                    .environment(client)
                } else {
                    CellsSkeleton(groups: [2, 3, 2])
                }
            }
            .task { await model.loadSettings() }
            .region("settings")
        }

        private var tabs: some View {
            TabView(selection: $pane) {
                ForEach(Pane.allCases, id: \.self) { p in
                    NavigationStack { page(p) }
                        .tabItem { Label(p.label, systemImage: p.icon) }
                        .tag(p)
                }
            }
        }

        @ViewBuilder
        private func page(_ p: Pane) -> some View {
            switch p {
            case .general:
                Form { GeneralSettings() }.boardForm().environment(\.deskForm, true)
            case .appearance:
                Page {
                    Group2 { TextSizeRow() }
                    Group2(head: "Appearance") { AppearanceRows() }
                }
                .screen()
            case .approvals:
                Form { ApprovalSettings() }.boardForm()
            case .notifications:
                Form {
                    if let s = model.settings { QuietPicker(s: s) }
                    Toggle("Show in menu bar", isOn: $menuBar).accessibilityIdentifier("show-menu-bar")
                }
                .boardForm()
            case .network:
                Form { NetworkSettings() }.boardForm()
            case .account:
                Form { AccountsSettings() }.boardForm()
            case .backup:
                BackupPage()
            case .advanced:
                Form { AdvancedSettings() }.boardForm()
            }
        }
    }
#endif
