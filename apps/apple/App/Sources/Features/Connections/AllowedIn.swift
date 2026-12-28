import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct AllowedIn: View {
    private struct Taking: Identifiable {
        let thread: String
        let title: String
        var id: String { thread }
    }

    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let c: Connection
    @State private var taking: Taking?

    var body: some View {
        TimelineView(.periodic(from: .now, by: 30)) { _ in
            Rows("Threads using it", note: ConnectionWords.keeps) {
                if c.threads.isEmpty, c.schedules.isEmpty { Cell("None yet").accessibilityIdentifier("allowed-none") }
                ForEach(c.threads, id: \.thread) { use in
                    Cell(use.name, sub: ConnectionWords.thread(project: use.projectName, sinceMs: use.sinceMs, running: use.running)) {
                        RoundButton("xmark", label: "Stop \(use.name) Using It", size: Kit.pick(32, pad: 32, mac: 24)) {
                            taking = Taking(thread: use.thread, title: use.name)
                        }
                        .padding(.trailing, Kit.pick(-8, pad: -8, mac: -6))
                        .accessibilityIdentifier("revoke-thread")
                    }
                    .accessibilityElement(children: .contain)
                    .accessibilityIdentifier("allowed-thread")
                }
                ForEach(c.schedules, id: \.schedule) { use in
                    Cell(use.name, sub: ConnectionWords.schedule(project: use.projectName), chevron: true) {
                        nav.open(.schedule(use.project, use.schedule))
                    }
                    .accessibilityIdentifier("allowed-schedule")
                }
                if c.threads.count > 1 {
                    Cell("Stop Every Thread Using It", danger: true) { taking = Taking(thread: "", title: "") }.accessibilityIdentifier("revoke-all")
                }
            }
        }
        .sheet(item: $taking) { taking in
            let all = taking.thread.isEmpty
            let words =
                all
                ? ConnectionWords.takeAll(c.name, threads: c.threads.count, schedules: c.schedules.count)
                : ConnectionWords.take(c.name, from: taking.title)
            ConfirmSheet(
                ask: words.ask, words: words.words, act: all ? "Stop Every Thread Using It" : "Stop This Thread Using It", id: all ? "confirm-revoke-all" : "confirm-revoke"
            ) {
                Task { await model.take(c, from: taking.thread) }
            }
        }
        .region("allowed-in")
    }
}

extension Protocol_V1_ConnectionUse {
    fileprivate var name: String { [title, thread, schedule].first { !$0.isEmpty } ?? "" }
}
