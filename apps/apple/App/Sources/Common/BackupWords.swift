import CoreFFI
import Foundation

#if os(iOS)
    import UIKit
    import UniformTypeIdentifiers
#else
    import AppKit
#endif

/// The recovery phrase on this device: made, shown once and typed in. Nothing here stores the words: no keychain,
/// no defaults, no logs. The key they make and what it opens is in the shared core.
enum BackupWords {
    /// Random bytes of the system's secure generator.
    static func random(_ count: Int) -> Data {
        var g = SystemRandomNumberGenerator()
        return Data((0..<count).map { _ in UInt8.random(in: .min ... .max, using: &g) })
    }

    /// A new phrase of twelve words.
    static func make() throws -> String { try phraseNew(random: random(16)) }

    /// The words typed so far, lower case.
    static func typed(_ text: String) -> [String] {
        text.lowercased().split(whereSeparator: \.isWhitespace).map(String.init)
    }

    /// Copies the words for this device only; on iPhone the copy is gone after two minutes.
    static func copy(_ words: String) {
        #if os(iOS)
            UIPasteboard.general.setItems(
                [[UTType.utf8PlainText.identifier: words]],
                options: [.localOnly: true, .expirationDate: Date().addingTimeInterval(120)]
            )
        #else
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(words, forType: .string)
        #endif
    }

    /// What is on the clipboard, to paste a phrase.
    static func pasted() -> String {
        #if os(iOS)
            UIPasteboard.general.string ?? ""
        #else
            NSPasteboard.general.string(forType: .string) ?? ""
        #endif
    }

    /// When a backup was made, as its row says it: "03:40" today, "Yesterday 15:00", else the day.
    static func time(_ ms: Int64, now: Date = .now) -> String {
        guard ms > 0 else { return "" }
        let d = Date(timeIntervalSince1970: Double(ms) / 1000)
        let clock = d.formatted(date: .omitted, time: .shortened)
        let cal = Calendar.current
        if cal.isDate(d, inSameDayAs: now) { return clock }
        if let y = cal.date(byAdding: .day, value: -1, to: now), cal.isDate(d, inSameDayAs: y) { return "Yesterday \(clock)" }
        return d.formatted(.dateTime.month(.abbreviated).day())
    }
}
