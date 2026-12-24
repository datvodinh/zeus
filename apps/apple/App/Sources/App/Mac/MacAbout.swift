#if os(macOS)
    import DesignSystem
    import Mochi
    import SwiftUI

    struct MacAbout: View {
        var body: some View {
            VStack(spacing: 4) {
                Face(mood: .hello, size: 96, seat: .whole)
                Text(AppInfo.product).words(.name).foregroundStyle(Theme.text).padding(.top, 8)
                Text(verbatim: "Version \(AppInfo.version)").words(.sub).monospacedDigit().foregroundStyle(Theme.text2).textSelection(.enabled)
            }
            .padding(.horizontal, 60)
            .padding(.top, 14)
            .padding(.bottom, 34)
            .frame(width: 300)
            .containerBackground(Theme.sheet, for: .window)
            .region("about")
        }
    }
#endif
