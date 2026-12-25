import AppRules
import DesignSystem
import SwiftUI

struct Relay: View {
    @Environment(Nav.self) private var nav
    @Environment(OpenSteps.self) private var opened
    let id: String
    let ts: Int64
    let thread: String
    let title: String
    let text: String

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            FoldLine(words: "Told \(thread.isEmpty ? "the coordinator" : title.isEmpty ? "the thread" : title)", open: opened.binding(id))
                .accessibilityIdentifier("relay-sent")
            Unfold(open: opened.has(id), gap: Kit.pick(12, pad: 14, mac: 14)) {
                Theirs { told }
            }
        }
    }

    private var told: some View {
        VStack(alignment: .leading, spacing: 10) {
            MarkdownText(text)
                .environment(\.onCard, true)
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("relay-body")
            if !thread.isEmpty {
                Button("Open Thread") { nav.openThread(thread, at: ThreadTarget(thread: thread, kind: .sent, message: id, ts: ts)) }
                    .buttonStyle(.quiet.small)
                    .accessibilityIdentifier("relay-open")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, Kit.pick(18, pad: 16, mac: 14))
        .padding(.top, Kit.pick(14, pad: 11, mac: 9))
        .padding(.bottom, Kit.pick(16, pad: 14, mac: 12))
        .card()
    }
}
