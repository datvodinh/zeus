import DesignSystem
import SwiftUI

enum SettingsPage: String, CaseIterable, Identifiable {
    case accounts, appearance, notifications, approvals, network, backup, advanced

    var id: Self { self }
    var title: String { rawValue.capitalized }
    var tab: String { self == .accounts ? "You" : title }

    var icon: String {
        switch self {
        case .accounts: "person"
        case .appearance: "circle.lefthalf.filled"
        case .notifications: "bell"
        case .approvals: "hand.raised"
        case .network: "globe"
        case .backup: "cloud"
        case .advanced: "gearshape"
        }
    }
}

struct SettingsBody: View {
    let page: SettingsPage

    var body: some View {
        Group {
            switch page {
            case .accounts: SettingsRows { Accounts() }
            case .appearance: SettingsRows { LookCard() }
            case .notifications: SettingsRows { Notifications() }
            case .approvals: SettingsRows { Approvals() }
            case .network: SettingsRows { NetworkRows() }
            case .backup: Backup()
            case .advanced: SettingsRows { Advanced() }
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
