import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct FileDocument: View {
    @Environment(\.barPlace) private var place
    let name: String
    let path: String
    let load: FileLoad
    let line: Int?
    let share: FileShare?
    @Binding var past: Bool

    var body: some View {
        switch load.kind {
        case .doc: MarkdownDoc(name: name, text: load.text, line: line, past: $past)
        case .text: TextDoc(name: name, text: load.text, line: line, past: $past)
        case .table:
            if line == nil, let table = artifactBody(kind: "table", entry: "table.csv", text: load.text).table {
                TableDoc(name: name, table: table, past: $past)
            } else {
                TextDoc(name: name, text: load.text, line: line, past: $past)
            }
        case .pdf: PDFDoc(data: load.data ?? Data()).modifier(PaneFrame(on: place == .pane))
        case .picture: PictureDoc(data: load.data ?? Data(), name: name).modifier(PaneFrame(on: place == .pane))
        case .archive, .other: nothing
        case nil: EmptyView()
        }
    }

    private var nothing: some View {
        let ext = FileKind.ext(path)
        return Nothing("No preview for .\(ext.isEmpty ? "file" : ext)", item: "magnifier", size: 128) { share?.buttonStyle(.quiet) }
            .region("file-no-preview")
    }
}

private struct PaneFrame: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        if on { content.clipShape(Theme.rounded(10)).padding(.horizontal, 8).padding(.bottom, 8) } else { content }
    }
}

private struct MarkdownDoc: View {
    let name: String
    let doc: DocParts
    let at: Int?
    @Binding var past: Bool

    init(name: String, text: String, line: Int?, past: Binding<Bool>) {
        self.name = name
        doc = DocParts(text)
        at = doc.part(at: line)
        _past = past
    }

    var body: some View {
        DocPage(past: $past, at: at) {
            DocTitle(doc.title ?? name)
            ForEach(Array(doc.parts.enumerated()), id: \.element.line) { n, part in
                MarkdownText(part.text)
                    .environment(\.reading, .document)
                    .environment(\.ink, Theme.text2)
                    .background { if part.line == at { Theme.rounded(4).fill(Theme.lens).padding(-8) } }
                    .padding(.top, part.isHead ? 26 : n > 0 && doc.parts[n - 1].isHead ? 8 : 12)
                    .id(part.line)
            }
        }
        .region("file-markdown")
    }
}

private struct TextDoc: View {
    let name: String
    let lines: [Substring]
    let at: Int?
    @Binding var past: Bool

    init(name: String, text: String, line: Int?, past: Binding<Bool>) {
        self.name = name
        lines = (text.hasSuffix("\n") ? text.dropLast() : text[...]).split(separator: "\n", omittingEmptySubsequences: false)
        at = line
        _past = past
    }

    var body: some View {
        DocPage(past: $past, at: at) {
            DocTitle(name)
            LazyVStack(alignment: .leading, spacing: 0) {
                ForEach(lines.indices, id: \.self) { n in
                    Text(verbatim: lines[n].isEmpty ? " " : String(lines[n]))
                        .words(.code)
                        .foregroundStyle(Theme.text)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding(.horizontal, 18)
                        .background(n + 1 == at ? Theme.lens : .clear)
                        .id(n + 1)
                }
            }
            .textSelection(.enabled)
            .padding(.vertical, 14)
            .card()
            .padding(.top, 18)
        }
        .region("file-text")
    }
}

private struct TableDoc: View {
    let name: String
    let table: TableVm
    @Binding var past: Bool

    var body: some View {
        DocPage(past: $past) {
            DocTitle(name)
            ArtifactTable(t: table)
                .padding(.horizontal, Kit.pick(18, pad: 14, mac: 14))
                .padding(.vertical, Kit.pick(4, pad: 2, mac: 2))
                .card()
                .padding(.top, 18)
        }
        .region("file-table")
    }
}
