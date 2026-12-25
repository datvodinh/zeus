import AppRules
import ClientKit
import DesignSystem
import Foundation
import Mochi
import Tokens

/// Launch values the end-to-end tests pass: which broker and a signed-in session cookie, or `E2E_RESET=1` to clear
/// what a run left behind. Debug builds only.
@MainActor
enum TestHooks {
    static func apply() {
        #if DEBUG
            let env = ProcessInfo.processInfo.environment
            if env["E2E_RESET"] == "1" {
                // What a test run left in this app's own storage goes (the saved server, the session, the cache, every
                // saved setting), and the launch ends before a window opens. The app then starts like a fresh install.
                DiskCache.wipeAll()
                #if os(iOS)
                    ScreenPictureStore.wipeFiles()
                #endif
                for c in HTTPCookieStorage.shared.cookies ?? [] { HTTPCookieStorage.shared.deleteCookie(c) }
                if let id = Bundle.main.bundleIdentifier { UserDefaults.standard.removePersistentDomain(forName: id) }
                AppearanceStore.defaults.removeObject(forKey: AppearanceStore.modeKey)
                AppearanceStore.defaults.removeObject(forKey: AppearanceStore.accentKey)
                UserDefaults.standard.synchronize()
                exit(0)
            }
            guard let s = env["E2E_BROKER_URL"], let url = URL(string: s) else { return }
            Face.calm = TestLaunch.calm(env)
            if env["E2E_KEEP_CACHE"] != "1" {
                DiskCache.wipeAll()
                #if os(iOS)
                    ScreenPictureStore.wipeFiles()
                #endif
                for key in ["gettingStarted", "lastProject", "settingsTab", "sideHidden", "sideWidth", "paneWidth", "paneWideWidth"] {
                    UserDefaults.standard.removeObject(forKey: key)
                }
            }
            for c in HTTPCookieStorage.shared.cookies ?? [] { HTTPCookieStorage.shared.deleteCookie(c) }
            UserDefaults.standard.removeObject(forKey: "followed")
            for key in Sizes.keys { UserDefaults.standard.set(Int(env["E2E_TEXT_SIZE"] ?? "") ?? TextScale.defaultStep, forKey: key) }
            // The look a test asks for, or dark with the default accent: the pictures the design review compares.
            // "keep" leaves what the last launch chose, for the test that the choice survives a restart.
            if let look = TestLaunch.look(env) { AppearanceStore.mode = AppearanceMode(rawValue: look.rawValue) ?? .dark }
            if env["E2E_ACCENT"] != "keep" { AppearanceStore.accent = AccentChoice(rawValue: env["E2E_ACCENT"] ?? "") ?? .standard }
            UserDefaults.standard.set(s, forKey: "broker")
            for kv in (env["E2E_COOKIE"] ?? "").components(separatedBy: "; ") {
                guard let i = kv.firstIndex(of: "=") else { continue }
                let props: [HTTPCookiePropertyKey: Any] = [
                    .name: String(kv[..<i]), .value: String(kv[kv.index(after: i)...]),
                    .domain: url.host() ?? "127.0.0.1", .path: "/"
                ]
                if let c = HTTPCookie(properties: props) { HTTPCookieStorage.shared.setCookie(c) }
            }
        #endif
    }
}
