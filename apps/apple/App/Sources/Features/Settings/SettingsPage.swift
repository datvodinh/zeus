import DesignSystem
import SwiftUI

enum SettingsPage: String, CaseIterable, Identifiable {
    case accounts, appearance, approvals, backup

    var id: Self { self }
    var title: String { rawValue.capitalized }
    var tab: String { self == .accounts ? "You" : self == .appearance ? "General" : title }

    var icon: String {
        switch self {
        case .accounts: "person"
        case .appearance: "circle.lefthalf.filled"
        case .approvals: "hand.raised"
        case .backup: "cloud"
        }
    }
}

struct SettingsBody: View {
    let page: SettingsPage

    var body: some View {
        Group {
            switch page {
            case .accounts: SettingsRows { Accounts() }
            case .appearance:
                SettingsRows {
                    LookCard()
                    Notifications()
                }
            case .approvals: SettingsRows { Approvals() }
            case .backup: Backup()
            }
        }
        .region("settings-\(page.rawValue)")
    }
}

struct SettingsRows<Content: View>: View {
    @Environment(\.asForm) private var asForm
    @ViewBuilder let content: Content
    @State private var high: CGFloat = 0

    var body: some View {
        if asForm {
            ScrollView {
                VStack(spacing: 14) { content }
                    .padding(.top, 8)
                    .padding(.bottom, 24)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        high = $0
                    }
            }
            .scrollBounceBehavior(.basedOnSize)
            .frame(height: min(max(high, 60), 560))
        } else {
            Page { content }
        }
    }
}
