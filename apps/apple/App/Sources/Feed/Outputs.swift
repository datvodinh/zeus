import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Outputs: View {
    @Environment(\.feedPlace) private var place
    let outputs: [OutputVm]

    var body: some View {
        let shown = place.inThread ? outputs.filter { place.pulls.named($0)?.thread.isEmpty ?? true } : outputs
        if !shown.isEmpty {
            Theirs {
                Lined {
                    ForEach(shown) { o in
                        if let pull = place.pulls.named(o) { PullRow(pull: pull, stream: place.stream) } else { OutputRow(output: o) }
                    }
                }
                .card()
            }
        }
    }
}

private struct OutputRow: View {
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    @Environment(\.openURL) private var openURL
    let output: OutputVm

    var body: some View {
        if let run {
            row("clock", "Schedule") { nav.open(.scheduleRun(place.project, run.0, run.1)) }
        } else if let path {
            row(FileKind.icon(path), FileWords.trail(path)) { nav.open(.file(FileSpot(project: place.project, path: path)), from: "output:\(path)") }
                .zooms(from: "output:\(path)")
        } else if let url = URL(string: output.url), url.scheme != nil {
            row("link", url.host() ?? "") { openURL(url) }
        } else {
            row("doc", "") {}.disabled(true)
        }
    }

    private var run: (String, String)? {
        let parts = output.url.split(separator: ":", maxSplits: 2).map(String.init)
        return parts.count == 3 && parts[0] == "schedule" ? (parts[1], parts[2]) : nil
    }

    private var path: String? {
        guard output.url.hasPrefix("project:") else { return nil }
        return String(output.url.dropFirst("project:".count))
    }

    private func row(_ icon: String, _ from: String, _ action: @escaping () -> Void) -> some View {
        FileRow(icon: icon, name: output.name, line: from, bare: false, action: action).accessibilityIdentifier("output-chip")
    }
}

struct PullRow: View {
    @Environment(Nav.self) private var nav
    let pull: PullVm
    let stream: String

    var body: some View {
        Button {
            nav.open(.change(.pull(project: pull.project, repo: pull.repo, number: pull.number, stream: stream)))
        } label: {
            ThreadLines(
                title: Text(verbatim: pull.title.isEmpty ? "Pull request #\(pull.number)" : pull.title), line: Text(verbatim: pull.said), bare: false,
                centered: true
            ) {
                RowIcon("arrow.triangle.pull")
            } aside: {
                ChangeCounts(words: pull.counts)
            }
        }
        .buttonStyle(.lightRow)
        .iconInset()
        .accessibilityElement(children: .combine)
        .accessibilityValue(pull.state)
        .accessibilityIdentifier("pull-row")
    }
}

struct ChangeCounts: View {
    let words: String

    var body: some View {
        if !words.isEmpty { Text(verbatim: words).words(.sub).monospacedDigit().foregroundStyle(Theme.text2) }
    }
}

struct ChangeRows: View {
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    let t: ThreadVm

    var body: some View {
        let opened = place.pulls.filter { $0.thread == t.id }
        if !opened.isEmpty || t.changes.files > 0 {
            Theirs {
                Lined {
                    if opened.isEmpty { changed } else { ForEach(opened, id: \.key) { PullRow(pull: $0, stream: place.stream) } }
                }
                .card()
            }
            .region("git-row")
        }
    }

    private var changed: some View {
        Button {
            nav.open(.change(.work(thread: t.id)))
        } label: {
            ThreadLines(title: Text("What changed"), line: Text(Fmt.count(Int(t.changes.files), "file")), bare: false, centered: true) {
                RowIcon("plus.forwardslash.minus")
            } aside: {
                ChangeCounts(words: GitWords.counts(t.changes.additions, t.changes.deletions))
            }
        }
        .buttonStyle(.lightRow)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("changes-chip")
    }
}
