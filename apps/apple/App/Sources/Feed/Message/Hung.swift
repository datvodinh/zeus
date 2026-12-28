import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A line under the coordinator's words, for a thread it started or for what it told one.
struct Hung: View {
    /// From the words over them to the first one, from one to the next, and what is free under the last.
    static let under: CGFloat = 9
    static let apart: CGFloat = 7
    static let low: CGFloat = 7
    /// Over a first line. It is the same before the words about it come, so that it does not jump then.
    static let over: CGFloat = 2

    let line: Turn.Line

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            switch line.item {
            case .thread(_, _, let t): ThreadName(thread: t.id, title: t.title, side: .below, state: t.state)
            case .relay(let id, let ts, let thread, let title, let text): ToldLine(id: id, ts: ts, thread: thread, title: title, text: text)
            default: EmptyView()
            }
        }
        .background(alignment: .topLeading) { if !line.last { stem } }
        .padding(.top, line.n == 0 ? Self.over : Self.apart - FeedStand.gap)
        .padding(.bottom, line.hasRoom ? Self.low : 0)
    }

    /// From its curve down to the next one, over whatever stands open between them.
    private var stem: some View {
        let from = Curved.high / 2 - Curve.starts
        return Theme.text3
            .frame(width: Curve.line)
            .padding(.leading, Curved.left + 1 - Curve.line / 2)
            .padding(.top, from)
            .padding(.bottom, -Self.apart - from)
            .accessibilityHidden(true)
    }
}

/// What the coordinator told a thread. It opens in place.
private struct ToldLine: View {
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    let id: String
    let ts: Int64
    let thread: String
    let title: String
    let text: String
    @State private var open = false

    var body: some View {
        let name = [place.titles[thread] ?? "", title].first { !$0.isEmpty } ?? "the thread"
        FoldButton(open: $open) { Curved(words: "Told \(name)", side: .below, open: open) }
            .buttonStyle(.lightPress)
            .accessibilityIdentifier("relay-sent")
        Unfold(open: open, gap: 7) { said }
    }

    private var said: some View {
        VStack(alignment: .leading, spacing: 6) {
            MarkdownText(text)
                .environment(\.ink, Theme.text2)
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("relay-body")
            if !thread.isEmpty {
                Button {
                    nav.openThread(thread, at: ThreadTarget(thread: thread, kind: .sent, message: id, ts: ts))
                } label: {
                    Text("Open Thread")
                        .font(.drawn(Curved.font, .semibold))
                        .foregroundStyle(Theme.text)
                        .frame(height: Curved.high)
                        .contentShape(Rectangle().inset(by: -6))
                }
                .buttonStyle(.lightPress)
                .accessibilityIdentifier("relay-open")
            }
        }
        .modifier(KeepsLines(beside: Curved.inset, cuts: true))
        .padding(.leading, Curved.inset)
        .padding(.bottom, 2)
    }
}
