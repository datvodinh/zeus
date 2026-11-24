import Components
import SwiftUI
import Tokens

// Scaffold only. Screens (Projects, Inbox, Library; Mac sidebar) land with the Apple phase.
@main
struct MainApp: App {
    var body: some Scene {
        WindowGroup {
            PlaceholderView()
        }
    }
}

/// Shown until the real screens land, so an install visibly launches and names its build.
struct PlaceholderView: View {
    private let info = Bundle.main.infoDictionary ?? [:]

    var body: some View {
        VStack(spacing: 12) {
            Text(info["CFBundleDisplayName"] as? String ?? "App")
                .font(.largeTitle.bold())
                .foregroundStyle(Color(uiColor: Tokens.colorText))
            Text("Placeholder build. Screens are on the way.")
                .foregroundStyle(Color(uiColor: Tokens.colorText2))
            Text("Version \(info["CFBundleShortVersionString"] as? String ?? "?") (\(info["CFBundleVersion"] as? String ?? "?"))")
                .font(.footnote.monospacedDigit())
                .foregroundStyle(Color(uiColor: Tokens.colorText3))
        }
        .multilineTextAlignment(.center)
        .padding()
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(uiColor: Tokens.colorBg))
    }
}
