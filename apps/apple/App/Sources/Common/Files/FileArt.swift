import AppRules
import ClientKit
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

    var body: some View {
        Paper {
            if text.isEmpty {
                BlankPaper(name: kind == .pdf || kind == .other ? ext : FileWords.base(path))
            } else {
                switch kind {
                case .doc: MarkdownText(String(text.prefix(1200))).environment(\.reading, .paper).environment(\.ink, Theme.text2)
                case .table: PaperTable(text: text)
                default: lines
                }
            }
        }
        .task(id: url) {
            guard let url else { return }
            text = await Peek.text(url)
        }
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
    let text: String

    var body: some View {
        let lines = text.split(separator: "\n", omittingEmptySubsequences: false).prefix(7)
        let cut: Character = lines.first?.contains("\t") == true ? "\t" : ","
        VStack(spacing: 0) {
            ForEach(Array(lines.enumerated()), id: \.offset) { row, line in
                HStack(spacing: 12) {
                    let cells = line.split(separator: cut, omittingEmptySubsequences: false).prefix(3)
                    ForEach(Array(cells.enumerated()), id: \.offset) { n, cell in
                        Text(verbatim: String(cell.replacing("\"", with: "")))
                            .lineLimit(1)
                            .frame(width: n == 0 ? 114 : 81, alignment: n == 0 ? .leading : .trailing)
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
        .padding(.horizontal, -30)
        .padding(.top, -10)
    }
}
