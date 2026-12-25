import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FileFinds: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let words: String
    var artifacts: [ArtifactVm] = []
    @State private var got: Protocol_V1_FileSearchResult?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let got {
                if got.names.isEmpty, got.lines.isEmpty, artifacts.isEmpty {
                    Text("Nothing for \u{201C}\(words)\u{201D}")
                        .words(.sub)
                        .foregroundStyle(Theme.text2)
                        .padding(.horizontal, Kit.pick(16, pad: 16, mac: 12))
                        .padding(.vertical, 12)
                        .accessibilityIdentifier("files-none")
                }
                ForEach(artifacts, id: \.name) { ArtifactItem(a: $0) }
                ForEach(got.names, id: \.path) { FileItem(project: project, e: $0, line: FileWords.trail($0.path), id: "search-file") }
                if !got.lines.isEmpty { ListHead("Inside files") }
                ForEach(Array(got.lines.enumerated()), id: \.offset) { _, line in row(line) }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .region("file-search")
        .task(id: words) { await find() }
    }

    private func row(_ l: Protocol_V1_FileLine) -> some View {
        Button {
            nav.open(.file(FileSpot(project: project, path: l.path, line: Int(l.line))))
        } label: {
            ThreadLines(title: Text(verbatim: FileWords.line([FileWords.base(l.path), "line \(l.line)"])), line: Text(marked(l))) {
                RowIcon(FileKind.icon(l.path))
            } aside: {
                EmptyView()
            }
        }
        .buttonStyle(.row(Kit.wide ? Kit.now.radius.row : 0))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("search-file-line")
    }

    private func marked(_ l: Protocol_V1_FileLine) -> AttributedString {
        let ranges = l.ranges.filter { $0.end > $0.start }.map { Int($0.start)..<Int($0.end) }
        return Snippet.pieces(l.snippet, ranges).reduce(into: AttributedString()) { out, piece in
            var words = AttributedString(piece.text)
            if piece.found { words.font = .role(.sub, .bold) }
            out += words
        }
    }

    private func find() async {
        try? await Task.sleep(for: .milliseconds(200))
        guard !Task.isCancelled else { return }
        let found = try? await client.call(
            .filesSearch(
                .with {
                    $0.project = project
                    $0.query = words
                    $0.limit = 20
                })
        ) { if case .fileSearch(let x) = $0 { x } else { nil } }
        if !Task.isCancelled { got = found }
    }
}
