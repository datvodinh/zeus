import DesignSystem
import SwiftUI

struct KeysSheet: View {
    private struct Key: Identifiable {
        let name: String
        let keys: String
        var id: String { name }
    }

    private struct Part: Identifiable {
        let name: String
        let keys: [Key]
        var id: String { name }

        init(_ name: String, _ keys: [(String, String)]) {
            self.name = name
            self.keys = keys.map { Key(name: $0.0, keys: $0.1) }
        }
    }

    private static let left = [
        Part(
            "Go",
            [
                ("Search", "\u{2318}K"), ("Inbox", "\u{21E7}\u{2318}I"), ("Agenda", "\u{21E7}\u{2318}A"), ("Machines", "\u{21E7}\u{2318}M"),
                ("Next project", "\u{2325}\u{2318}\u{2193}"), ("Previous project", "\u{2325}\u{2318}\u{2191}"), ("Back", "\u{2318}[")
            ]),
        Part(
            "Answer",
            [
                ("Approve", "\u{2318}\u{21A9}"), ("Don\u{2019}t allow", "\u{2318}\u{232B}"), ("Pick an answer", "1 2 3"), ("Undo", "\u{2318}Z"),
                ("Send", "\u{21A9}"), ("New line", "\u{21E7}\u{21A9}"), ("Stop", "\u{2318}.")
            ])
    ]

    private static let right = [
        Part(
            "Look",
            [
                ("Sidebar", "\u{2303}\u{2318}S"), ("Threads or details", "\u{2325}\u{2318}I"),
                ("Threads, Files, Schedules", "\u{2318}1 \u{2318}2 \u{2318}3"), ("Project settings", "\u{2318}I"), ("Settings", "\u{2318},")
            ]),
        Part(
            "In a list",
            [
                ("Move", "\u{2191} \u{2193}"), ("Open", "\u{21A9}"), ("New thread", "\u{2318}T"), ("New project", "\u{2318}N"), ("Find", "\u{2318}F")
            ])
    ]

    var body: some View {
        SheetPage("Keyboard Shortcuts", width: 560) {
            HStack(alignment: .top, spacing: 36) {
                column(Self.left)
                column(Self.right)
            }
        }
        .region("keys-sheet")
    }

    private func column(_ parts: [Part]) -> some View {
        VStack(alignment: .leading, spacing: 18) {
            ForEach(parts) { part in
                VStack(alignment: .leading, spacing: 6) {
                    Text(part.name).words(.label).foregroundStyle(Theme.text3).accessibilityAddTraits(.isHeader)
                    ForEach(part.keys) { key in
                        HStack(spacing: 12) {
                            Text(key.name).foregroundStyle(Theme.text).frame(maxWidth: .infinity, alignment: .leading)
                            Text(verbatim: key.keys).tracking(0.5).foregroundStyle(Theme.text2)
                        }
                        .words(.body)
                        .accessibilityElement(children: .combine)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .topLeading)
    }
}
