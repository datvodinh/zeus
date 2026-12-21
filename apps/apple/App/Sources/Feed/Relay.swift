import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Observation
import SwiftUI

/// A message the coordinator sent a thread, or a thread sent the coordinator.
struct RelayNote: Identifiable {
    let id: String
    let ts: Int64
    /// The thread on the other end; empty when it is the coordinator.
    let thread: String
    let title: String
    let text: String

    init?(_ row: FeedRow) {
        guard case .item(.relay(let id, let ts, let thread, let title, let text)) = row else { return nil }
        self.id = id
        self.ts = ts
        self.thread = thread
        self.title = title
        self.text = text
    }

    var who: String { thread.isEmpty ? "the coordinator" : title.isEmpty ? "Thread" : title }
}

/// Which message sent on is open, for each row. Kept outside the rows, as the folds are: a row that scrolls away and
/// back is as it was left.
@MainActor
@Observable
final class RelayPanels {
    static let shared = RelayPanels()
    private(set) var open: [String: String] = [:]

    func toggle(_ relay: String, in row: String) {
        open[row] = open[row] == relay ? nil : relay
    }
}

/// Where the coordinator's messages to threads went (design system 62): "Sent to" in `text3`, then a capsule for each
/// thread, which wrap and never cut a name. A capsule opens what was sent in a panel under the row; nothing above it
/// moves.
struct SentRow: View {
    let row: String
    let relays: [RelayNote]
    let project: String

    var body: some View {
        let open = RelayPanels.shared.open[row]
        VStack(alignment: .leading, spacing: 8) {
            WrapChips(spacing: 6) {
                Text("Sent to")
                    .font(.scaled(size: Theme.mac ? 12 : 14))
                    .foregroundStyle(Theme.text3)
                    .frame(minHeight: RelayMark.height)
                ForEach(relays) { r in
                    Button {
                        withAnimation(.move) { RelayPanels.shared.toggle(r.id, in: row) }
                    } label: {
                        RelayMark(title: r.who, on: open == r.id)
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Sent to \(r.who)")
                    .accessibilityAddTraits(open == r.id ? .isSelected : [])
                    .accessibilityIdentifier("relay-capsule")
                }
            }
            if let r = relays.first(where: { $0.id == open }) {
                RelayPanel(relay: r, project: project)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("sent-to")
    }
}

/// A thread's message to the coordinator, on its own page (design system 62): the capsule, then its first words in
/// `text3` on one line. A tap opens the whole message under it.
struct RelayLine: View {
    let relay: RelayNote
    let project: String

    var body: some View {
        let open = RelayPanels.shared.open[relay.id] == relay.id
        VStack(alignment: .leading, spacing: 8) {
            Button {
                withAnimation(.move) { RelayPanels.shared.toggle(relay.id, in: relay.id) }
            } label: {
                HStack(spacing: 8) {
                    RelayMark(title: "Coordinator", on: open)
                    Text(SentTo.firstWords(relay.text))
                        .font(.scaled(size: Theme.mac ? 12 : 14.5))
                        .foregroundStyle(Theme.text3)
                        .lineLimit(1)
                        .truncationMode(.tail)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel("Sent to the coordinator: \(SentTo.firstWords(relay.text))")
            .accessibilityAddTraits(open ? .isSelected : [])
            .accessibilityIdentifier("relay-capsule")
            if open { RelayPanel(relay: relay, project: project) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("relay-sent")
    }
}

/// One capsule: the `bg2` fill, a round mark in `bg3` with an arrow up and out, and the name in semibold `text2`. An
/// open one steps up a gray.
struct RelayMark: View {
    static var height: CGFloat { CGFloat(Theme.mac ? 26 : 30).grown }
    let title: String
    var on = false

    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: "arrow.up.right")
                .font(.scaled(size: Theme.mac ? 9 : 10, weight: .bold))
                .foregroundStyle(Theme.text2)
                .frame(width: CGFloat(Theme.mac ? 18 : 21).grown, height: CGFloat(Theme.mac ? 18 : 21).grown)
                .background(Circle().fill(on ? Theme.bg4 : Theme.bg3))
                .accessibilityHidden(true)
            Text(title)
                .font(.scaled(size: Theme.mac ? 13 : 15, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .fixedSize()
        }
        .padding(.leading, 5)
        .padding(.trailing, 11)
        .frame(minHeight: Self.height)
        .background(Capsule().fill(on ? Theme.bg3 : Theme.bg2))
        .contentShape(Capsule())
    }
}

/// What was sent, opened from its capsule: who it went to and when in `text3`, the message as Markdown in `text2` a
/// size under the chat's, and Open thread.
struct RelayPanel: View {
    @Environment(Nav.self) private var nav
    let relay: RelayNote
    let project: String

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Theme.timed("To \(relay.who) · \(Fmt.clock(relay.ts))", Theme.mac ? 11 : 13)
                .font(.scaled(size: Theme.mac ? 11 : 13))
                .foregroundStyle(Theme.text3)
                .lineLimit(1)
            ProseText(text: relay.text, project: project, size: Theme.mac ? 13 : 16)
                .environment(\.proseInk, Theme.text2)
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("relay-body")
            if !relay.thread.isEmpty {
                Button {
                    nav.open(.thread(relay.thread))
                } label: {
                    HStack(spacing: 4) {
                        Text("Open thread")
                        Image(systemName: "chevron.right").font(.scaled(size: Theme.mac ? 10 : 12, weight: .semibold)).accessibilityHidden(true)
                    }
                    .font(.scaled(size: Theme.mac ? 13 : 15, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .frame(minHeight: 28)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .threadLinkMenu(relay.thread)
                .accessibilityIdentifier("relay-open-thread")
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 11)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.bg2))
        .transition(.opacity)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("relay-panel")
    }
}
