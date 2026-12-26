import AuthenticationServices

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

enum AppInfo {
    static var product: String { word("CFBundleDisplayName") }
    static var version: String { word("CFBundleShortVersionString") }
    static var scheme: String { (Bundle.main.bundleIdentifier ?? "app").lowercased() }
    static var passkeyHosts: [String] { Bundle.main.object(forInfoDictionaryKey: "PasskeyHosts") as? [String] ?? [] }

    @MainActor
    static var anchor: ASPresentationAnchor {
        #if os(iOS)
            let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
            return scenes.flatMap(\.windows).first { $0.isKeyWindow } ?? scenes.first?.windows.first ?? ASPresentationAnchor()
        #else
            return NSApplication.shared.keyWindow ?? NSApplication.shared.windows.first ?? ASPresentationAnchor()
        #endif
    }

    private static func word(_ key: String) -> String { Bundle.main.object(forInfoDictionaryKey: key) as? String ?? "" }
}
