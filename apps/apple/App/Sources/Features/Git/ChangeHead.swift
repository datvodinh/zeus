import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ChangeHead: View {
    @Environment(Client.self) private var client
    let change: ChangeModel
    let pull: PullVm?
    let title: String
    let justMerged: Bool
    @State private var open: Bool?

    private var checks: String {
        guard let pull, pull.open, !change.denied else { return "" }
        return ChangeWords.checks(pull.checks, change.checks.map(\.state))
    }

    private var said: String {
        if let pull { return ChangeWords.pull(pull.number, into: pull.base, state: pull.state, justMerged: justMerged) }
        guard let work = change.work else { return "" }
        return ChangeWords.work(
            on: work.branch, pushed: work.pushed, machine: work.machineName, online: work.machineOnline, asOfMs: work.asOfMs)
    }

    var body: some View {
        let checks = checks
        let shown = !checks.isEmpty && !change.checks.isEmpty && (open ?? (pull?.checks == "failed"))
        VStack(alignment: .leading, spacing: Kit.pick(12, pad: 10, mac: 10)) {
            VStack(alignment: .leading, spacing: 7) {
                Text(title)
                    .words(.title)
                    .foregroundStyle(Theme.text)
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityAddTraits(.isHeader)
                    .accessibilityIdentifier("change-title")
                state(checks, shown)
            }
            .padding(EdgeInsets(top: 4, leading: 2, bottom: 2, trailing: 2))
            if shown { list.transition(.opacity) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .region("change-head")
    }

    private func state(_ checks: String, _ shown: Bool) -> some View {
        let said = said
        let draft = pull?.state == "draft"
        let counted = change.files.count > 1
        let files = counted ? "\(Fmt.count(change.files.count, "file")) \(change.counts(client))" : ""
        let first = checks.isEmpty ? counted && !said.isEmpty && !said.hasSuffix(".") ? "." : "" : draft ? "," : ""
        let says = draft ? checks.lowercased() : checks
        return Wrap(spacing: Kit.pick(4, pad: 4, mac: 3), lines: 0) {
            if !said.isEmpty { Text(said + first).words(.sub) }
            if !says.isEmpty {
                if change.checks.isEmpty {
                    Text(says + (counted ? "." : "")).words(.sub).accessibilityIdentifier("checks-row")
                } else {
                    Button {
                        withAnimation(.settle) { open = !shown }
                    } label: {
                        Text("\(Text(says).underline(color: Theme.text3))\(counted ? "." : "")").words(.sub).contentShape(Rectangle())
                    }
                    .buttonStyle(.press)
                    .accessibilityLabel(says)
                    .accessibilityValue(shown ? "Shown" : "Hidden")
                    .accessibilityIdentifier("checks-row")
                }
            }
            if counted { Text(files).words(.sub).monospacedDigit().accessibilityIdentifier("change-counts") }
        }
        .foregroundStyle(Theme.text2)
        .accessibilityElement(children: .contain)
        .accessibilityLabel([said + first, says, files].filter { !$0.isEmpty }.joined(separator: " "))
        .accessibilityIdentifier("change-state")
    }

    private var list: some View {
        let sorted = change.checks.enumerated().sorted { a, b in
            (ChangeWords.rank(a.element.state), a.offset) < (ChangeWords.rank(b.element.state), b.offset)
        }
        return Rows {
            ForEach(sorted, id: \.offset) { _, check in CheckRow(check: check) }
        }
        .region("checks")
    }
}

private struct CheckRow: View {
    @Environment(\.openURL) private var openURL
    let check: Protocol_V1_CheckRun

    var body: some View {
        let url = check.url.isEmpty ? nil : URL(string: check.url)
        Cell(
            check.name, value: check.detail.isEmpty ? ChangeWords.check(check.state) : check.detail, chevron: url != nil,
            action: url.map { url in { openURL(url) } }
        )
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("check")
    }
}
