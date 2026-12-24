import AppRules
import ClientKit
import Foundation

enum SettingsWords {
    static let modes = [("auto", "Work on their own"), ("ask_installs", "Ask for installs and deploys"), ("ask_every", "Ask every step")]
    static let inbound = [("accept", "Accept"), ("ask", "Ask"), ("refuse", "Refuse")]
    private static let hours = ["", "21:00-07:00", "22:00-07:00", "23:00-08:00"]

    static func mode(_ key: String) -> String { (modes.first { $0.0 == key } ?? modes[0]).1 }

    static func quiet(_ hours: String) -> String {
        if hours.isEmpty { return "Off" }
        return hours.split(separator: "-").map { $0.hasPrefix("0") ? String($0.dropFirst()) : String($0) }.joined(separator: " to ")
    }

    static func quiets(with now: String) -> [(String, String)] {
        (hours.contains(now) ? hours : hours + [now]).map { ($0, quiet($0)) }
    }

    static func numbers(_ all: [Int], with now: Int, _ words: (Int) -> String = { "\($0)" }) -> [(Int, String)] {
        Set(all + [now]).sorted().map { ($0, words($0)) }
    }

    static func zones(with now: String) -> [(String, String)] {
        Set(TimeZone.knownTimeZoneIdentifiers + [now]).filter { !$0.isEmpty }.map { ($0, city($0)) }.sorted {
            $0.1.localizedStandardCompare($1.1) == .orderedAscending
        }
    }

    private static func city(_ zone: String) -> String {
        (zone.split(separator: "/").last.map(String.init) ?? zone).replacingOccurrences(of: "_", with: " ")
    }

    static func ends(_ rule: Protocol_V1_RuleInfo, now: Int64) -> String {
        let days = max(0, Int((Double(rule.expiresMs - now) / 86_400_000).rounded(.up)))
        let end = rule.expiresMs == 0 ? "No end" : days == 1 ? "1 day left" : "\(days) days left"
        return rule.harness.isEmpty ? end : "\(Fmt.harness(rule.harness)), \(end)"
    }
}

extension AuthState {
    var called: String { name.isEmpty ? email ?? "" : name }
}

extension AppModel {
    func setting<V: Hashable>(_ key: WritableKeyPath<AppSettings, V>, _ fallback: V) -> V { settings?[keyPath: key] ?? fallback }
}
