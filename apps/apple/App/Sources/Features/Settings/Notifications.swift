import ClientKit
import DesignSystem
import SwiftUI
#if os(iOS)
    import UIKit
#endif

struct Notifications: View {
    @Environment(AppModel.self) private var model
    @Environment(\.openURL) private var openURL
    #if os(macOS)
        @AppStorage("menuBar") private var menuBar = true
    #endif

    var body: some View {
        let hours = model.setting(\.quietHours, "")
        Rows {
            PickCell(
                "Quiet hours", selection: Binding(get: { hours }, set: { v in model.changeSettings { $0.quietHours = v } }),
                options: SettingsWords.quiets(with: hours), id: "quiet-hours")
        }
        Rows {
            #if os(iOS)
                Cell("Notification Settings", chevron: true) {
                    if let url = URL(string: UIApplication.openNotificationSettingsURLString) { openURL(url) }
                }
                .accessibilityIdentifier("notification-settings")
            #else
                ToggleCell("Show in menu bar", isOn: $menuBar, id: "show-menu-bar")
            #endif
        }
    }
}
