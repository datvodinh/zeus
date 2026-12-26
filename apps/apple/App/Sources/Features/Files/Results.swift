import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Results: View {
    fileprivate struct Tile: Identifiable {
        let id: String
        let output: Protocol_V1_Output
        var threads: [(id: String, title: String)]
        let createdMs: Int64
    }

    @Environment(Client.self) private var client
    let project: String
    @State private var tiles: [Tile] = []

    var body: some View {
        let pulls = tiles.filter { $0.output.kind == "pr" }
        let links = tiles.filter { $0.output.kind != "pr" }
        Group {
            if !pulls.isEmpty { ListHead("Pull Requests") }
            ForEach(pulls) { PullLine(project: project, tile: $0) }
            if !links.isEmpty { ListHead("Links") }
            ForEach(links) { ResultLine(project: project, tile: $0, title: $0.output.name, line: $0.threads.first?.title ?? "") }
        }
        .task(id: project) { await load() }
    }

    private func load() async {
        let got = try? await client.call(.outputList(.with { $0.project = project })) { if case .outputs(let x) = $0 { x } else { nil } }
        if let got { tiles = Self.tiles(got.outputs) }
    }

    private static func tiles(_ all: [Protocol_V1_OutputItem]) -> [Tile] {
        var out: [Tile] = []
        for item in all.sorted(by: { $0.createdMs > $1.createdMs }) where item.hasOutput && item.output.kind != "file" {
            let link = item.output.kind == "pr" ? item.output.url : ""
            if !link.isEmpty, let same = out.firstIndex(where: { $0.id == link }) {
                if !out[same].threads.contains(where: { $0.id == item.thread }) { out[same].threads.append((item.thread, item.threadTitle)) }
                continue
            }
            out.append(
                Tile(
                    id: link.isEmpty ? "\(item.thread):\(item.output.id)" : link, output: item.output, threads: [(item.thread, item.threadTitle)],
                    createdMs: item.createdMs))
        }
        return out
    }
}

private struct ResultLine: View {
    @Environment(Nav.self) private var nav
    @Environment(\.openURL) private var openURL
    let project: String
    let tile: Results.Tile
    let title: String
    let line: String

    var body: some View {
        Button(action: open) {
            ThreadLines(title: Text(verbatim: title), line: Text(verbatim: line)) {
                Text(Fmt.when(tile.createdMs)).words(.sub).monospacedDigit().foregroundStyle(Theme.text3)
            }
        }
        .buttonStyle(.row(Kit.wide ? Kit.now.radius.row : 0))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("library-tile")
    }

    private func open() {
        let link = tile.output.url
        if let (repo, number) = Names.pull(link) {
            nav.open(.change(.pull(project: project, repo: repo, number: number, stream: Streams.chat(project))))
        } else if let run = link.wholeMatch(of: /schedule:([^:]+):(.+)/) {
            nav.open(.scheduleRun(project, String(run.output.1), String(run.output.2)))
        } else if let url = URL(string: link), url.scheme != nil {
            openURL(url)
        } else if let thread = tile.threads.first {
            nav.open(.thread(thread.id))
        }
    }
}

private struct PullLine: View {
    @Environment(Client.self) private var client
    let project: String
    let tile: Results.Tile
    @State private var pull: Protocol_V1_PullRequest?

    var body: some View {
        let from = tile.threads.count > 1 ? Fmt.count(tile.threads.count, "thread") : tile.threads.first?.title ?? ""
        let title = pull.map(\.title) ?? ""
        ResultLine(
            project: project, tile: tile, title: title.isEmpty ? tile.output.name : title,
            line: FileWords.line([pull.map { "#\($0.number)" } ?? "", pull.map { $0.state.capitalized } ?? "", from])
        )
        .task(id: tile.id) { await load() }
    }

    private func load() async {
        guard let (repo, number) = Names.pull(tile.output.url) else { return }
        pull = try? await client.call(
            .prGet(
                .with {
                    $0.project = project
                    $0.repo = repo
                    $0.number = number
                })
        ) { if case .pullRequest(let x) = $0 { x } else { nil } }
    }
}
