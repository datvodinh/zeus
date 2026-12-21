import ClientKit
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// Account > Notifications: the system's settings for the app, then quiet hours.
struct NotificationsPage: View {
    @Environment(AppModel.self) private var model
    @Environment(\.openURL) private var openURL

    var body: some View {
        ScrollView {
            Group2 {
                #if os(iOS)
                    Cell(
                        "Notification Settings",
                        action: {
                            if let u = URL(string: UIApplication.openNotificationSettingsURLString) { openURL(u) }
                        })
                    Sep()
                #endif
                PickCell(
                    label: "Quiet Hours",
                    selection: Binding(
                        get: { model.settings?.quietHours ?? "" },
                        set: { v in
                            if let cur = model.settings { saveSetting(model, cur) { $0.quietHours = v } }
                        }), options: Array(Set([model.settings?.quietHours ?? ""] + quietOptions)).sorted().map { ($0, quietLabel($0)) })
            }
            .padding(.top, 4)
            .padding(.horizontal, Theme.S.edge)
        }
        .screen()
        .navigationTitle("Notifications")
        .inlineTitle()
    }
}
