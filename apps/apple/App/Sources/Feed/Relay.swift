import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A message the coordinator sent a thread, or a thread sent the coordinator, on the sender's side (design system
/// 68, Relays): a gray bubble that says where it went ("To Fix currency") over the message in the second text tone,
/// two lines of it and then Show more. The label opens the thread.
struct RelayRow: View {
    @Environment(Nav.self) private var nav
    let id: String
    /// The thread on the other end; empty when it is the coordinator.
    var thread = ""
    var title = ""
    let text: String
    let project: String

    private var who: String { thread.isEmpty ? "the coordinator" : title.isEmpty ? "Thread" : title }

    var body: some View {
        GrayBubble {
            if thread.isEmpty {
                to
            } else {
                Button {
                    nav.open(.thread(thread))
                } label: {
                    to
                        // The line is short for a finger: its touch reaches 6 past it, and takes no more room for that.
                        .padding(.vertical, 6)
                        .contentShape(Rectangle())
                        .padding(.vertical, -6)
                }
                .buttonStyle(.plain)
                .threadLinkMenu(thread)
                .accessibilityIdentifier("relay-open-thread")
            }
        } content: {
            BriefText(id: id, text: text, project: project, lines: BriefFold.relayLines, more: "relay-more")
                .environment(\.proseInk, Theme.text2)
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("relay-body")
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("relay-sent")
    }

    private var to: some View {
        HStack(spacing: 6) {
            Image(systemName: "arrow.up.right")
                .font(.scaled(size: Theme.mac ? 9 : 10, weight: .bold))
                .accessibilityHidden(true)
            Text("To \(who)").lineLimit(1)
        }
        .font(.scaled(size: Theme.mac ? 12 : 13, weight: .semibold))
        .foregroundStyle(Theme.text2)
        .frame(minHeight: 18)
    }
}

extension EnvironmentValues {
    /// The color of a message's plain words: the text color, or the second tone for a message that is quoted.
    @Entry var proseInk = Theme.text
}
