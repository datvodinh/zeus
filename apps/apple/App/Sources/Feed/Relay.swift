import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// Which relays are open. Kept outside the rows: a row that scrolls away and back is the size it was left at.
@MainActor
@Observable
final class RelayFolds {
    static let shared = RelayFolds()
    private(set) var open: Set<String> = []

    func toggle(_ id: String) {
        if open.contains(id) { open.remove(id) } else { open.insert(id) }
    }
}

/// A message between the coordinator and a thread (design system 62), either side: one quiet line (which way, who is
/// on the other end, the first words) that a tap opens in place to the whole message, at the line's size and hanging
/// from a rail. The details are in docs/product/design/design_system/04_components_and_assets.md, Relays.
struct RelayRow: View {
    @Environment(Nav.self) private var nav
    let id: String
    /// True on the sender's side.
    let sent: Bool
    /// The thread on the other end; empty when it is the coordinator.
    var thread = ""
    var title = ""
    let text: String
    let project: String

    private var open: Bool { RelayFolds.shared.open.contains(id) }
    private var who: String { thread.isEmpty ? "the coordinator" : title.isEmpty ? "Thread" : title }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Button {
                withAnimation(.snappy(duration: 0.25)) { RelayFolds.shared.toggle(id) }
            } label: {
                head
            }
            .buttonStyle(.plain)
            .accessibilityLabel("\(sent ? "Sent to" : "From") \(who)")
            .accessibilityValue(open ? "Open" : Relay.gist(text))
            .accessibilityIdentifier(sent ? "relay-sent" : "relay-received")
            if open {
                message.transition(.opacity)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var head: some View {
        HStack(spacing: 8) {
            Image(systemName: sent ? "arrow.up.right" : "arrow.down.left")
                .font(.scaled(size: Theme.mac ? 9 : 11, weight: .bold))
                .foregroundStyle(Theme.text2)
                .frame(width: Relay.mark, height: Relay.mark)
                .background(Circle().fill(Theme.bg3))
                .accessibilityHidden(true)
            Text("\(sent ? "Sent to" : "From") \(Text(who).fontWeight(.semibold).foregroundStyle(Theme.text2))")
                .lineLimit(1)
                .layoutPriority(1)
            // The first words stay in the layout while the row is open, so the line never moves when it opens.
            Text(verbatim: Relay.gist(text))
                .lineLimit(1)
                .truncationMode(.tail)
                .opacity(open ? 0 : 1)
            Spacer(minLength: 0)
            Image(systemName: "chevron.right")
                .font(.scaled(size: Theme.mac ? 11 : 13, weight: .semibold))
                .rotationEffect(.degrees(open ? 90 : 0))
                .accessibilityHidden(true)
        }
        .font(.scaled(size: Relay.size))
        .foregroundStyle(Theme.text3)
        .frame(minHeight: 28)
        .contentShape(Rectangle())
    }

    private var message: some View {
        VStack(alignment: .leading, spacing: 10) {
            ProseText(text: text, project: project, size: Relay.size)
            if !thread.isEmpty {
                Button {
                    nav.open(.thread(thread))
                } label: {
                    HStack(spacing: 4) {
                        Text("Open thread")
                        Image(systemName: "chevron.right").font(.scaled(size: Theme.mac ? 10 : 12, weight: .semibold)).accessibilityHidden(true)
                    }
                    .font(.scaled(size: Relay.size, weight: .semibold))
                    .foregroundStyle(Theme.text2)
                    .frame(minHeight: 28)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("relay-open-thread")
            }
        }
        .padding(.leading, Relay.mark / 2 + 16)
        .padding(.vertical, 2)
        .overlay(alignment: .leading) {
            // The rail drops from the middle of the mark, so the message reads as hanging from its line.
            RoundedRectangle(cornerRadius: 1, style: .continuous).fill(Theme.bg4).frame(width: 2).padding(.leading, Relay.mark / 2 - 1)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("relay-body")
    }
}

@MainActor
enum Relay {
    /// The round mark that says which way the message went.
    static var mark: CGFloat { Theme.mac ? 18 : 22 }
    /// The line's size, and the open message's.
    static var size: CGFloat { Theme.mac ? 13 : 16 }

    private static var marks: Regex<Substring> { /[*_`#>]+/ }

    /// A message's first line without its Markdown marks, for the line at rest.
    static func gist(_ text: String) -> String {
        let line = text.split(separator: "\n").first { !$0.allSatisfy(\.isWhitespace) } ?? ""
        return Prose.plain(String(line)).replacing(marks, with: "").trimmingCharacters(in: .whitespaces)
    }
}
