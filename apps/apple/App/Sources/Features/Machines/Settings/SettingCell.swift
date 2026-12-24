import AppRules
import ClientKit
import DesignSystem
import SwiftUI

/// One setting: its control while it is yours to change, else what holds and why it cannot change here.
struct SettingCell<Control: View>: View {
    let label: String
    let standing: WorkerSetting.Standing
    let value: String
    let id: String
    @ViewBuilder let control: Control

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Cell(label, sub: sub) {
                if standing.changes {
                    control
                } else if standing == .applying {
                    ProgressView().controlSize(.small).accessibilityLabel("On its way")
                } else {
                    Text(value)
                }
            }
            if case .failed(let why) = standing { SettingError(why) }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(id)
    }

    private var sub: String {
        switch standing {
        case .local: "Set on this computer"
        case .offline: "When it is back online"
        default: ""
        }
    }
}

/// The worker's own words for why it does not hold what you chose, whole.
struct SettingError: View {
    let text: String

    init(_ text: String) { self.text = text }

    var body: some View {
        Text(text).font(Theme.F.sub).foregroundStyle(Theme.danger)
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, Theme.S.cell)
            .padding(.bottom, 10)
    }
}
