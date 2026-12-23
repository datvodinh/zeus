import DesignSystem
import SwiftUI

struct CodeLines<Row: View>: View {
    let lines: [PatchLine]
    let plain: Bool
    @ViewBuilder let row: (Int, CodeLine) -> Row
    @State private var width: CGFloat = 0

    var body: some View {
        ScrollView(.horizontal) {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(Array(lines.enumerated()), id: \.offset) { n, line in
                    if line.kind == .hunk {
                        HunkLine(words: line.text, plain: plain, first: n == 0)
                    } else {
                        row(n, CodeLine(line: line, plain: plain))
                    }
                }
            }
            .fixedSize(horizontal: true, vertical: false)
            .frame(minWidth: width, alignment: .leading)
        }
        .scrollIndicators(.hidden)
        .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
        .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
    }
}

extension CodeLines where Row == CodeLine {
    init(lines: [PatchLine], plain: Bool = false) {
        self.init(lines: lines, plain: plain) { _, line in line }
    }
}

struct CodeLine: View {
    let line: PatchLine
    let plain: Bool
    var held = false

    static var high: CGFloat { CGFloat(Kit.pick(22, pad: 20, mac: 18)).grown }

    var body: some View {
        let size = TextScale.shared.font(Kit.pick(13, pad: 13, mac: 12))
        let number = line.new > 0 ? line.new : line.old
        HStack(spacing: 0) {
            if plain {
                Color.clear.frame(width: 14, height: 1)
            } else {
                Text(verbatim: number > 0 ? "\(number)" : "")
                    .foregroundStyle(held ? Theme.text : Theme.text3)
                    .padding(.trailing, 10)
                    .frame(width: CGFloat(Kit.pick(38, pad: 36, mac: 34)).grown, alignment: .trailing)
            }
            Text(verbatim: line.text.isEmpty ? " " : line.text)
                .strikethrough(line.kind == .del, color: Theme.text3)
                .foregroundStyle(line.kind == .del ? Theme.text3 : Theme.text)
                .padding(.trailing, 18)
        }
        .font(Theme.code(size))
        .tracking(size * -0.02)
        .lineLimit(1)
        .frame(maxWidth: .infinity, minHeight: Self.high, maxHeight: Self.high, alignment: .leading)
        .background(held ? Theme.lens : line.kind == .add ? Theme.fill : .clear)
        .overlay(alignment: .leading) { if held { Theme.text.frame(width: 3) } }
    }
}

private struct HunkLine: View {
    let words: String
    let plain: Bool
    let first: Bool

    var body: some View {
        if !words.isEmpty {
            Text(verbatim: words)
                .words(.small)
                .foregroundStyle(Theme.text3)
                .lineLimit(1)
                .padding(EdgeInsets(top: 7, leading: plain ? 14 : CGFloat(Kit.pick(38, pad: 36, mac: 34)).grown, bottom: 3, trailing: 14))
        } else if !first {
            Color.clear.frame(height: 10)
        }
    }
}
