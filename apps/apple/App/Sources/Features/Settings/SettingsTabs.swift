import DesignSystem
import SwiftUI

struct SettingsTabs: View {
    @Binding var page: SettingsPage

    var body: some View {
        HStack(spacing: 2) {
            ForEach(SettingsPage.allCases) { p in SettingsTab(page: p, on: p == page) { page = p } }
        }
    }
}

private struct SettingsTab: View {
    let page: SettingsPage
    let on: Bool
    let action: () -> Void
    @State private var over = false

    var body: some View {
        Button(action: action) {
            VStack(spacing: 3) {
                Image(systemName: page.icon)
                    .font(.system(size: Kit.pick(21, pad: 21, mac: 16)))
                    .frame(height: Kit.pick(24, pad: 24, mac: 20))
                    .accessibilityHidden(true)
                Text(page.tab).font(.drawn(11, on ? .semibold : .medium)).lineLimit(1)
            }
            .foregroundStyle(on ? Theme.text : over ? Theme.text2 : Theme.text3)
            .frame(width: 82, height: Kit.pick(50, pad: 50, mac: 46))
            .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .onHover { over = $0 }
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("go-\(page.rawValue)")
    }
}
