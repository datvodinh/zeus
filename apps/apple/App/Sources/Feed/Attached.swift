import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// What a message brings along: what was made, then what leads somewhere.
struct Attached: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    var outputs: [OutputVm] = []
    var files: [FileRefVm] = []
    var artifacts: [ArtifactRefVm] = []
    /// Whether words stand over it.
    var under = false

    var body: some View {
        let shown = place.inThread ? outputs.filter { place.pulls.named($0)?.thread.isEmpty ?? true } : outputs
        let made = shown.filter { $0.path != nil }
        let leads = shown.filter { $0.path == nil }
        let brings = !artifacts.isEmpty || !files.isEmpty || !made.isEmpty
        if brings {
            FileBoxes(along: true) {
                ForEach(artifacts, id: \.name) { artifact($0) }
                ForEach(files, id: \.path) { f in
                    file(f.path, FileWords.base(f.path), FileWords.about(f.path, mime: f.mime, size: f.size), icon: FileKind.icon(f.path, mime: f.mime), id: "file-chip")
                }
                ForEach(made) { o in
                    if let path = o.path { file(path, o.name, FileKind.word(path), icon: FileKind.icon(path), id: "output-chip") }
                }
            }
            .padding(.top, under ? Self.near : 0)
        }
        if !leads.isEmpty {
            FileBoxes {
                ForEach(leads) { o in
                    if let pull = place.pulls.named(o) { PullBox(pull: pull, stream: place.stream) } else { LeadBox(output: o) }
                }
            }
            .padding(.top, under || brings ? Self.near : 0)
        }
    }

    /// The gap of the feed around it is larger.
    private static var near: CGFloat { 8 - FeedStand.gap }

    private func artifact(_ a: ArtifactRefVm) -> some View {
        let title = client.chat(place.project).artifacts.first { $0.name == a.name }?.title ?? a.title
        let from = "made:artifact:\(a.name)"
        return Button {
            nav.open(.artifact(place.project, a.name), from: from)
        } label: {
            FileBox(icon: ArtifactWords.icon(a.kind), name: title, line: ArtifactWords.kind(a.kind))
        }
        .buttonStyle(.press)
        .zooms(from: from)
        .accessibilityIdentifier("artifact-card")
    }

    private func file(_ path: String, _ name: String, _ line: String, icon: KindIcon, id: String) -> some View {
        let from = "made:\(path)"
        return Button {
            nav.open(.file(FileSpot(project: place.project, path: path)), from: from)
        } label: {
            FileBox(icon: icon, name: name, line: line, file: true)
        }
        .buttonStyle(.press)
        .zooms(from: from)
        .accessibilityIdentifier(id)
    }
}

extension OutputVm {
    /// The file of the project that it is.
    fileprivate var path: String? { url.hasPrefix("project:") ? String(url.dropFirst("project:".count)) : nil }

    fileprivate var run: (schedule: String, id: String)? {
        let parts = url.split(separator: ":", maxSplits: 2).map(String.init)
        return parts.count == 3 && parts[0] == "schedule" ? (parts[1], parts[2]) : nil
    }
}

private struct LeadBox: View {
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    @Environment(\.openURL) private var openURL
    let output: OutputVm

    var body: some View {
        if let run = output.run {
            box(.clock, "Schedule") { nav.open(.scheduleRun(place.project, run.schedule, run.id)) }
        } else if let url = URL(string: output.url), url.scheme != nil {
            box(output.kind == "pr" ? .pull : .link, url.host() ?? "") { openURL(url) }
        } else {
            box(.file, "") {}.disabled(true)
        }
    }

    private func box(_ icon: KindIcon, _ line: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) { FileBox(icon: icon, name: output.name, line: line) }.buttonStyle(.press).accessibilityIdentifier("output-chip")
    }
}

struct PullBox: View {
    @Environment(Nav.self) private var nav
    let pull: PullVm
    let stream: String

    var body: some View {
        Button {
            nav.open(.change(.pull(project: pull.project, repo: pull.repo, number: pull.number, stream: stream)))
        } label: {
            FileBox(icon: .pull, name: pull.title.isEmpty ? "Pull request #\(pull.number)" : pull.title, line: FileWords.line([pull.said, pull.counts]))
        }
        .buttonStyle(.press)
        .accessibilityValue(pull.state)
        .accessibilityIdentifier("pull-row")
    }
}

/// At the end of a thread's page: its pull requests, or what it changed before there is one.
struct ChangeRows: View {
    @Environment(Nav.self) private var nav
    @Environment(\.feedPlace) private var place
    let t: ThreadVm

    var body: some View {
        let opened = place.pulls.filter { $0.thread == t.id }
        if !opened.isEmpty || t.changes.files > 0 {
            FileBoxes {
                if opened.isEmpty { changed } else { ForEach(opened, id: \.key) { PullBox(pull: $0, stream: place.stream) } }
            }
            .region("git-row")
        }
    }

    private var changed: some View {
        Button {
            nav.open(.change(.work(thread: t.id)))
        } label: {
            FileBox(
                icon: .code, name: "What changed",
                line: FileWords.line([Fmt.count(Int(t.changes.files), "file"), GitWords.counts(t.changes.additions, t.changes.deletions)]))
        }
        .buttonStyle(.press)
        .accessibilityIdentifier("changes-chip")
    }
}
