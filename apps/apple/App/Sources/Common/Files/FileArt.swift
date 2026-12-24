import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FileArt: View {
    @Environment(Client.self) private var client
    let project: String
    let path: String
    var mime = ""
    var size: Int64 = 0
    var version: Int32 = 0

    var body: some View {
        let kind = FileKind(path, mime: mime)
        if kind == .picture {
            AsyncImage(url: FileLink.thumb(client.base, project, path)) { image in
                image.resizable().scaledToFill()
            } placeholder: {
                Theme.fill
            }
        } else {
            let reads = kind != .pdf && kind != .other && size <= Peek.most
            FilePaper(kind: kind, path: path, url: reads ? FileLink.raw(client.base, project, path, version: version) : nil)
        }
    }
}

private struct FilePaper: View {
    let kind: FileKind
    let path: String
    let url: URL?
    @State private var text = ""
    @State private var table: TableVm?

    var body: some View {
        Paper {
            if text.isEmpty {
                BlankPaper(name: kind == .pdf || kind == .other ? ext : FileWords.base(path))
            } else if kind == .doc {
                MarkdownText(String(text.prefix(1200))).environment(\.reading, .paper).environment(\.ink, Theme.text2)
            } else if let table {
                PaperTable(t: table)
            } else {
                lines
            }
        }
        .task(id: url) {
            guard let url else { return }
            let words = await Peek.text(url)
            table = kind == .table ? Self.table(words) : nil
            text = words
        }
    }

    private static func table(_ text: String) -> TableVm? {
        let read = { artifactBody(kind: "table", entry: "table.csv", text: $0).table }
        return read(text) ?? text.lastIndex(of: "\n").flatMap { read(String(text[..<$0])) }
    }

    private var ext: String {
        let ext = FileKind.ext(path)
        return ext.isEmpty ? "FILE" : ext.uppercased()
    }

    private var lines: some View {
        Text(verbatim: text.split(separator: "\n", omittingEmptySubsequences: false).prefix(18).joined(separator: "\n"))
            .font(Theme.code(13))
            .lineSpacing(3)
            .foregroundStyle(Theme.text2)
            .fixedSize()
    }
}

private struct PaperTable: View {
    let t: TableVm

    var body: some View {
        VStack(spacing: 0) {
            line(t.columns.map(\.label), 0)
            ForEach(Array(t.rows.prefix(6).enumerated()), id: \.offset) { n, row in line(row.cells, n + 1) }
        }
        .padding(.horizontal, -30)
        .padding(.top, -10)
    }

    private func line(_ cells: [String], _ row: Int) -> some View {
        HStack(spacing: 12) {
            ForEach(Array(zip(cells, t.columns).prefix(3).enumerated()), id: \.offset) { n, cell in
                Text(verbatim: cell.0)
                    .lineLimit(1)
                    .frame(width: n == 0 ? 114 : 81, alignment: cell.1.numeric ? .trailing : .leading)
            }
            Spacer(minLength: 0)
        }
        .font(.system(size: 15))
        .foregroundStyle(row == 0 ? Theme.text3 : Theme.text)
        .padding(.horizontal, 30)
        .frame(width: 360, height: 42)
        .background(row % 2 == 1 ? Theme.hover : .clear)
    }
}
