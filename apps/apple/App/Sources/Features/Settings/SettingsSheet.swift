#if os(iOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    struct SettingsSheet: View {
        @Environment(\.dismiss) private var dismiss
        @Environment(AppModel.self) private var model
        @Environment(Nav.self) private var nav
        @AppStorage("settingsTab") private var page = SettingsPage.accounts

        var body: some View {
            VStack(spacing: 0) {
                ZStack {
                    Text(page.tab).words(.strong).foregroundStyle(Theme.text).accessibilityAddTraits(.isHeader)
                    HStack {
                        RoundButton("xmark", label: "Close", back: .fill) { dismiss() }.accessibilityIdentifier("settings-close")
                        Spacer(minLength: 0)
                    }
                }
                .frame(height: 44)
                .padding(14)
                HStack(spacing: 2) { ForEach(SettingsPage.allCases, content: tab) }.padding(.bottom, 10)
                Turning(key: page, index: SettingsPage.allCases.firstIndex(of: page) ?? 0) { SettingsBody(page: page) }
            }
            .frame(width: 632, height: 660)
            .environment(\.ground, .sheet)
            .presentationSizing(.fitted)
            .presentationBackground(Theme.sheet)
            .overlay(alignment: .bottom) { UndoCapsule() }
            .task { await model.loadSettings() }
            .onChange(of: nav.settingsPath, initial: true) { _, path in
                guard let asked = path.last else { return }
                page = asked
                nav.settingsPath = []
            }
            .region("settings")
        }

        private func tab(_ p: SettingsPage) -> some View {
            Button {
                page = p
            } label: {
                VStack(spacing: 3) {
                    Image(systemName: p.icon).font(.system(size: 21)).frame(height: 24).accessibilityHidden(true)
                    Text(p.tab).font(.drawn(11, page == p ? .semibold : .medium)).lineLimit(1)
                }
                .foregroundStyle(page == p ? Theme.text : Theme.text3)
                .frame(width: 82, height: 50)
                .contentShape(Rectangle())
            }
            .buttonStyle(.press)
            .accessibilityAddTraits(page == p ? .isSelected : [])
            .accessibilityIdentifier("go-\(p.rawValue)")
        }
    }
#endif
