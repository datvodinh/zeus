import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct DiffLines: View {
    private struct Held: Equatable {
        let right: Bool
        let from: Int
        var to: Int
        var done = false

        var rows: ClosedRange<Int> { min(from, to)...max(from, to) }
    }

    let file: Protocol_V1_ChangedFile
    let split: Bool
    @State private var held: Held?

    var body: some View {
        let lines = PatchCache.lines(file.patch)
        if lines.isEmpty {
            says(ChangeWords.noLines(binary: file.binary, cut: file.truncated, was: file.oldPath))
        } else {
            let rows = split ? Patch.pairs(lines) : lines.map { PatchPair(left: $0, right: $0) }
            let gutter = CodeLine.gutter(lines)
            let ruler = LineRuler(
                rows.enumerated().map { i, row in row.hunk.map { HunkLine.high($0.text, first: i == 0) } ?? CodeLine.high })
            VStack(alignment: .leading, spacing: 0) {
                Group {
                    if split {
                        HStack(alignment: .top, spacing: 0) {
                            column(rows, ruler, gutter, right: false)
                            column(rows, ruler, gutter, right: true).overlay(alignment: .leading) { Theme.sep.frame(width: 0.5) }
                        }
                    } else {
                        LineScroll { column(rows, ruler, gutter, right: false) }
                    }
                }
                .overlay(alignment: .topLeading) { mark(rows, ruler) }
                if file.truncated || lines.count >= Patch.most { says("The rest is too large to show") }
            }
            #if os(iOS)
                .sensoryFeedback(.impact(weight: .medium), trigger: held != nil) { _, now in now }
            #endif
            .onChange(of: split) { _, _ in held = nil }
            .region("diff")
        }
    }

    private func says(_ words: String) -> some View {
        Text(words)
            .words(.sub)
            .foregroundStyle(Theme.text2)
            .padding(EdgeInsets(top: Kit.pick(4, pad: 3, mac: 2), leading: Kit.now.rowSide, bottom: Kit.pick(8, pad: 7, mac: 6), trailing: Kit.now.rowSide))
            .accessibilityIdentifier("diff-none")
    }

    private func column(_ rows: [PatchPair], _ ruler: LineRuler, _ gutter: CGFloat, right: Bool) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            ForEach(rows.indices, id: \.self) { i in
                if let hunk = rows[i].hunk {
                    HunkLine(words: right ? "" : hunk.text, inset: gutter, first: i == 0)
                        .frame(height: HunkLine.high(hunk.text, first: i == 0), alignment: .top)
                } else if let line = right ? rows[i].right : rows[i].left {
                    CodeLine(line: line, gutter: gutter, old: split && !right, held: held?.right == right && held?.rows.contains(i) == true)
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("diff-line")
                } else {
                    Color.clear.frame(height: CodeLine.high)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
        .modifier(
            HoldLines(
                gutter: gutter,
                began: { y in
                    let i = ruler.row(at: y)
                    guard rows[i].hunk == nil, (right ? rows[i].right : rows[i].left) != nil else { return }
                    held = Held(right: right, from: i, to: i)
                },
                moved: { y in
                    guard let now = held, now.right == right, !now.done else { return }
                    let i = ruler.row(at: y)
                    if i != now.to { held?.to = i }
                },
                ended: { if held?.right == right { held?.done = true } }))
    }

    @ViewBuilder private func mark(_ rows: [PatchPair], _ ruler: LineRuler) -> some View {
        if let held, held.done {
            let span = ruler.span(held.rows)
            Color.clear
                .frame(maxWidth: .infinity)
                .frame(height: span.height)
                .anchorPreference(key: HeldLines.Key.self, value: .bounds) { box in
                    HeldLines(box: box, path: file.path, lines: held.rows.compactMap { held.right ? rows[$0].right : rows[$0].left }) {
                        self.held = nil
                    }
                }
                .offset(y: span.top)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
        }
    }
}

@MainActor
private enum PatchCache {
    private static var parsed: [String: [PatchLine]] = [:]

    static func lines(_ patch: String) -> [PatchLine] {
        if let found = parsed[patch] { return found }
        let lines = Patch.lines(patch)
        if parsed.count >= 64 { parsed.removeAll(keepingCapacity: true) }
        parsed[patch] = lines
        return lines
    }
}
