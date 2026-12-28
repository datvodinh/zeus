import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FeedItem: View, Equatable {
    let turn: Turn
    var continued = false
    var waits = false
    var live = FeedLive()
    var asking: Set<String> = []
    @Environment(AppModel.self) private var model
    @Environment(\.feedPlace) private var place

    nonisolated static func == (a: Self, b: Self) -> Bool {
        a.turn == b.turn && a.continued == b.continued && a.waits == b.waits && a.live == b.live && a.asking == b.asking
    }

    var body: some View {
        VStack(alignment: .leading, spacing: FeedStand.gap) {
            if turn.isYours, !isNote {
                Yours(turn: turn, waits: waits)
            } else {
                switch turn {
                case .item(let it): item(it)
                case .calls(let id, let entries): Steps(id: id, entries: entries, live: live)
                case .threads(_, let threads): StartedThreads(threads: threads, asking: asking)
                case .time(_, let at, let first): TimeLine(at: at, first: first)
                case .post: EmptyView()
                }
            }
        }
    }

    private var isNote: Bool { if case .item(.you(_, _, _, _, "coordinator", _, _)) = turn { true } else { false } }

    private func ref(_ id: String, _ text: String) -> MessageRef {
        MessageRef(stream: place.stream, id: id, text: text, mine: false, project: place.project)
    }

    @ViewBuilder private func item(_ it: Item) -> some View {
        switch it {
        case .message(let id, let ts, let author, let name, let text, _, _, let outputs, let files, let artifacts, let thread, let title, let marks):
            if !text.isEmpty {
                Says(
                    m: ref(id, text), marks: marks,
                    speaker: author == "thread"
                        ? place.inThread || continued ? nil : speaker(thread, title, .report, id, ts)
                        : author == "peer" ? Speaker(words: "From \(name)") : nil,
                    id: author == "thread" ? "thread-post" : "coordinator-message")
            }
            Outputs(outputs: outputs)
            if !files.isEmpty || !artifacts.isEmpty { Made(project: place.project, files: files, artifacts: artifacts) }
        case .you(_, _, let text, _, _, _, _): Brief(text: text, by: model.name(of: place.project))
        case .agent(let id, _, let text, let marks): Says(m: ref(id, text), marks: marks, plain: true, id: "agent-text")
        case .started(_, let ts, let by, let title, let from, _, let brief):
            QuietLine(StartLine.words(title, by: by, ms: ts)).accessibilityIdentifier("thread-start-line")
            Started(from: from, brief: brief, by: by)
        case .artifact(_, _, let a):
            Made(project: place.project, artifacts: [ArtifactRefVm(name: a.name, version: a.version, title: a.title, kind: a.kind)])
        case .quiet(_, _, let text): QuietLine(Fmt.nice(text)).accessibilityIdentifier("quiet")
        case .turnEnd(_, _, let reason): QuietLine(TurnEnds.words(reason)).accessibilityIdentifier("quiet")
        case .decision(let id, _, let question, let options, let recommended, let chosen):
            Decision(id: id, question: question, options: options, recommended: recommended, chosen: chosen)
        case .approval(_, _, let a): Waits(a: a)
        case .question(_, _, let q): answered(q)
        case .finished(_, _, let summary, let failed, let outputs):
            if !summary.isEmpty, failed || !place.inThread { Finished(summary: summary) }
            Outputs(outputs: outputs)
        case .output(_, _, let o): Outputs(outputs: [o])
        case .relay(let id, let ts, let thread, let title, let text): Relay(id: id, ts: ts, thread: thread, title: title, text: text)
        case .tool, .thought, .thread: EmptyView()
        }
    }

    private func speaker(_ thread: String, _ title: String, _ kind: ThreadTarget.Kind, _ id: String, _ ts: Int64) -> Speaker {
        let now = place.titles[thread] ?? title
        return Speaker(words: now.isEmpty ? "Thread" : now, target: thread.isEmpty ? nil : ThreadTarget(thread: thread, kind: kind, message: id, ts: ts))
    }

    private func answered(_ q: QuestionVm) -> some View {
        Answered(
            q: q, from: place.inThread ? .thread : .chat,
            speaker: place.inThread || q.from == "coordinator" ? nil : speaker(q.thread, q.threadTitle, .report, q.id, q.createdMs))
    }
}

private struct StartedThreads: View {
    let threads: [ThreadVm]
    let asking: Set<String>

    var body: some View {
        Theirs {
            Lined {
                ForEach(threads) { t in
                    ThreadRow(t: t, asked: asking.contains(t.id), bare: false, id: "thread-chip")
                        .modifier(HoldsThread(t: t, asked: asking.contains(t.id), inChat: true))
                }
            }
            .card()
        }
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
                MarkdownText(summary).padding(.horizontal, 2)
            } else {
                Theirs { SaysCard { MarkdownText(summary) } }
            }
        }
        .region("finished")
    }
}
