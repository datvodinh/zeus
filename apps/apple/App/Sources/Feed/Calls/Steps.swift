import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FeedLive: Equatable {
    var inTurn = false
    var blocked = false
}

@MainActor
@Observable
final class OpenSteps {
    private(set) var ids: Set<String> = []

    func has(_ id: String) -> Bool { ids.contains(id) }

    func set(_ id: String, _ on: Bool) {
        if on { ids.insert(id) } else { ids.remove(id) }
    }

    func binding(_ id: String) -> Binding<Bool> { Binding(get: { self.has(id) }, set: { self.set(id, $0) }) }

    func hasAll(_ id: String) -> Bool { has("all \(id)") }

    func setAll(_ id: String) { set("all \(id)", true) }
}

struct Steps: View {
    @Environment(Client.self) private var client
    @Environment(OpenSteps.self) private var opened
    @Environment(\.feedPlace) private var place
    let id: String
    let entries: [CallEntry]
    let live: FeedLive

    var body: some View {
        let line = CallWords.line(entries.map(\.words), inTurn: live.inTurn, counted: place.inThread)
        let open = opened.has(id)
        VStack(alignment: .leading, spacing: 0) {
            if let line {
                FoldLine(words: line.said, open: opened.binding(id))
                    .accessibilityIdentifier("calls-line")
            }
            Unfold(open: open, gap: line == nil ? 0 : Kit.pick(12, pad: 14, mac: 14)) {
                Theirs {
                    StepsBody(entries: entries.filter { CallWords.shown($0.words, inTurn: live.inTurn) }, live: live, alone: line != nil)
                }
            }
        }
    }
}

private struct StepsBody: View {
    @Environment(Client.self) private var client
    @Environment(\.feedPlace) private var place
    let entries: [CallEntry]
    let live: FeedLive
    let alone: Bool

    var body: some View {
        let steps = place.inThread ? client.steps(place.thread) : nil
        let known = Dictionary((steps?.rows ?? []).filter { !$0.call.isEmpty }.map { ($0.call, $0) }) { a, _ in a }
        let missing = steps?.more == true && entries.contains { $0.call != nil && known[$0.id] == nil }
        Group {
            if entries.count == 1, alone, let only = entries.first {
                StepBody(entry: only, step: known[only.id], live: live, thread: place.thread)
            } else {
                VStack(spacing: 0) {
                    ForEach(StepRuns.of(entries.map(\.words), inTurn: live.inTurn), id: \.lowerBound) { run in
                        if run.count == 1 {
                            StepRow(entry: entries[run.lowerBound], step: known[entries[run.lowerBound].id], live: live, thread: place.thread)
                        } else {
                            StepRun(id: "run:\(entries[run.lowerBound].id)", entries: Array(entries[run]), steps: known, live: live, thread: place.thread)
                        }
                    }
                }
                .padding(.vertical, 6)
                .environment(\.onCard, true)
                .card()
                .accessibilityElement(children: .contain)
                .accessibilityIdentifier("calls-list")
            }
        }
        .task(id: missing ? steps?.rows.count ?? 0 : -1) {
            if missing { await StepPaging.shared.page(client, place.thread, first: false) }
        }
    }
}

@MainActor
final class StepPaging {
    static let shared = StepPaging()
    private var busy: Set<String> = []

    func page(_ client: Client, _ thread: String, first: Bool) async {
        let view = client.steps(thread)
        guard first ? !view.loaded : view.loaded && view.more, !busy.contains(thread) else { return }
        busy.insert(thread)
        defer { busy.remove(thread) }
        try? await client.pageSteps(thread)
    }
}
