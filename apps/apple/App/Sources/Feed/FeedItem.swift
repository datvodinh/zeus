import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FeedItem: View, Equatable {
    let turn: Turn
    var continued = false
    var waits = false
    /// Whether lines hang under it.
    var holds = false
    var live = FeedLive()
    @Environment(AppModel.self) private var model
    @Environment(\.feedPlace) private var place

    nonisolated static func == (a: Self, b: Self) -> Bool {
        a.turn == b.turn && a.continued == b.continued && a.waits == b.waits && a.holds == b.holds && a.live == b.live
    }

    var body: some View {
        VStack(alignment: .leading, spacing: FeedStand.gap) {
            if turn.isYours, !isNote {
                Yours(turn: turn, waits: waits)
            } else {
                switch turn {
                case .item(let it): item(it)
                case .calls(let id, let entries): Steps(id: id, entries: entries, live: live)
                case .line(let line): Hung(line: line)
                case .time(_, let at, let first): TimeLine(at: at, first: first)
                case .post: EmptyView()
                }
            }
        }
        .padding(.bottom, holds ? Hung.under - Hung.over - FeedStand.gap : 0)
    }

    private var isNote: Bool { if case .item(.you(_, _, _, _, "coordinator", _, _)) = turn { true } else { false } }

    private func ref(_ id: String, _ text: String) -> MessageRef {
        MessageRef(stream: place.stream, id: id, text: text, mine: false, project: place.project)
    }

    @ViewBuilder private func item(_ it: Item) -> some View {
        switch it {
        case .message(let id, let ts, let author, let name, let text, _, _, let outputs, let files, let artifacts, let thread, let title, let marks):
            if author == "thread", !place.inThread, !continued {
                From(thread: thread, title: title, message: id, ts: ts)
            } else if author == "peer" {
                From(title: "From \(name)")
            }
            if !text.isEmpty { Says(m: ref(id, text), marks: marks, id: author == "thread" ? "thread-post" : "coordinator-message") }
            Attached(outputs: outputs, files: files, artifacts: artifacts, under: !text.isEmpty)
        case .you(_, _, let text, _, _, _, _): Brief(text: text, by: model.name(of: place.project))
        case .agent(let id, _, let text, let marks): Says(m: ref(id, text), marks: marks, plain: true, id: "agent-text")
        case .started(_, let ts, let by, let title, let from, _, let brief):
            QuietLine(StartLine.words(title, by: by, ms: ts)).accessibilityIdentifier("thread-start-line")
            Started(from: from, brief: brief, by: by)
        case .artifact(_, _, let a):
            Attached(artifacts: [ArtifactRefVm(name: a.name, version: a.version, title: a.title, kind: a.kind)])
        case .quiet(_, _, let text): QuietLine(Fmt.nice(text)).accessibilityIdentifier("quiet")
        case .turnEnd(_, _, let reason): QuietLine(TurnEnds.words(reason)).accessibilityIdentifier("quiet")
        case .decision(let id, _, let question, let options, let recommended, let chosen):
            Decision(id: id, question: question, options: options, recommended: recommended, chosen: chosen)
        case .approval(_, _, let a): Waits(a: a)
        case .question(_, _, let q): answered(q)
        case .finished(_, _, let summary, let failed, let outputs):
            let says = !summary.isEmpty && (failed || !place.inThread)
            if says { Finished(summary: summary) }
            Attached(outputs: outputs, under: says)
        case .output(_, _, let o): Attached(outputs: [o])
        case .relay(_, _, _, _, let text): Relay(text: text)
        case .tool, .thought, .thread: EmptyView()
        }
    }

    @ViewBuilder private func answered(_ q: QuestionVm) -> some View {
        if !place.inThread, q.from != "coordinator", q.state != "closed" {
            From(thread: q.thread, title: q.threadTitle, message: q.id, ts: q.createdMs)
        }
        Answered(q: q, from: place.inThread ? .thread : .chat)
    }
}

/// Who says what stands under it, when that is not the coordinator.
private struct From: View {
    var thread = ""
    let title: String
    var message = ""
    var ts: Int64 = 0

    var body: some View {
        Group {
            if thread.isEmpty {
                Curved(words: title.isEmpty ? "Thread" : title, side: .above)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("from-line")
            } else {
                ThreadName(thread: thread, title: title, side: .above, at: ThreadTarget(thread: thread, kind: .report, message: message, ts: ts))
            }
        }
        .padding(.bottom, 8 - FeedStand.gap)
    }
}

private struct Waits: View {
    @Environment(Nav.self) private var nav
    let a: ApprovalVm

    var body: some View {
        QuietLine(a.action == "peer_message" ? "A message needs you, in the Inbox" : "Needs you, in the Inbox") { nav.open(.inboxItem(a.id)) }
            .accessibilityIdentifier("waits-in-inbox")
    }
}

private struct Finished: View {
    @Environment(\.feedPlace) private var place
    let summary: String

    var body: some View {
        Group {
            if place.inThread {
                MarkdownText(summary).modifier(KeepsLines(beside: 4, cuts: true)).padding(.horizontal, 2)
            } else {
                SaysCard(row: MarkdownBlocks.isRow(summary)) { MarkdownText(summary) }
            }
        }
        .region("finished")
    }
}
