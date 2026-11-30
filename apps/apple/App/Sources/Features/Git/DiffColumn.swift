import ClientKit
import DesignSystem
import SwiftUI

/// Where a diff's rows sit: lines are 22 tall and a hunk's head is 36, in Geist Mono 14.
struct DiffRuler {
    static var font: Font { Theme.mono(14) }
    /// Geist Mono's advance.
    static var letter: CGFloat { TextScale.shared.font(14) * 0.6 }

    /// Where each row starts, then where the last one ends.
    let tops: [CGFloat]

    init(_ rows: [PatchRow]) {
        let line = CGFloat(22).grown
        let hunk = CGFloat(36).grown
        var y: CGFloat = 0
        var tops: [CGFloat] = [0]
        tops.reserveCapacity(rows.count + 1)
        for r in rows {
            y += r.hunk ? hunk : line
            tops.append(y)
        }
        self.tops = tops
    }

    var height: CGFloat { tops.last ?? 0 }

    func height(_ i: Int) -> CGFloat { tops[i + 1] - tops[i] }

    /// The row at a height; the nearest one past either end.
    func row(at y: CGFloat) -> Int {
        var lo = 0
        var hi = tops.count - 2
        while lo < hi {
            let mid = (lo + hi + 1) / 2
            if tops[mid] <= y { lo = mid } else { hi = mid - 1 }
        }
        return max(0, lo)
    }
}

/// One column of a file's changed lines: numbers and signs that stay put, and the code beside them, which scrolls
/// sideways as one block. The bars behind are whole rows, so a short line is colored to the edge.
struct DiffColumn: View, Equatable {
    let rows: [PatchRow]
    /// The left side of a split diff: lines as they were.
    let old: Bool
    /// What the rows are made from: the same text draws the same column.
    let key: String

    nonisolated static func == (a: DiffColumn, b: DiffColumn) -> Bool { a.key == b.key && a.old == b.old && a.rows.count == b.rows.count }

    var body: some View {
        let ruler = DiffRuler(rows)
        HStack(alignment: .top, spacing: 0) {
            gutter(ruler)
            ScrollView(.horizontal, showsIndicators: false) {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(rows.indices, id: \.self) { i in
                        if let l = rows[i].line, !rows[i].hunk {
                            Text(verbatim: l.text.isEmpty ? " " : l.text)
                                .font(DiffRuler.font)
                                .foregroundStyle(Theme.text)
                                .lineLimit(1)
                                .fixedSize()
                                .frame(height: ruler.height(i))
                                .accessibilityIdentifier("diff-line")
                        } else {
                            Color.clear.frame(width: 1, height: ruler.height(i))
                        }
                    }
                }
                .padding(.trailing, 12)
            }
            .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(alignment: .topLeading) { bars(ruler) }
    }

    /// How many digits the longest number has.
    private var digits: Int {
        let most = rows.reduce(Int32(0)) { m, r in max(m, r.line.map { $0.number(old: old) } ?? 0) }
        return max(2, String(most).count)
    }

    private func gutter(_ ruler: DiffRuler) -> some View {
        let digits = self.digits
        return VStack(alignment: .leading, spacing: 0) {
            ForEach(rows.indices, id: \.self) { i in
                Group {
                    if let l = rows[i].line, !rows[i].hunk { number(l, digits) } else { Color.clear }
                }
                .frame(width: CGFloat(digits + 2) * DiffRuler.letter + 4, height: ruler.height(i), alignment: .leading)
            }
        }
        .padding(.leading, 10)
        .padding(.trailing, 6)
        .contentShape(Rectangle())
        .accessibilityHidden(true)
    }

    private func number(_ l: PatchLine, _ digits: Int) -> Text {
        let n = String(l.number(old: old))
        let pad = String(repeating: " ", count: max(0, digits - n.count))
        let sign = l.kind == .add ? "+" : l.kind == .del ? "\u{2212}" : " "
        let tint = l.kind == .add ? Theme.gitOpen : Theme.gitClosed
        return Text("\(Text(verbatim: pad + n + " ").foregroundStyle(Theme.text3))\(Text(verbatim: sign).foregroundStyle(tint))").font(DiffRuler.font)
    }

    @ViewBuilder
    private func bars(_ ruler: DiffRuler) -> some View {
        ZStack(alignment: .topLeading) {
            DiffBars(ruler: ruler, rows: bar { $0.line?.kind == .add && !$0.hunk }).fill(Theme.diffAdded)
            DiffBars(ruler: ruler, rows: bar { $0.line?.kind == .del && !$0.hunk }).fill(Theme.diffRemoved)
            DiffBars(ruler: ruler, rows: bar(\.hunk)).fill(Color.white.opacity(0.04))
            ForEach(bar(\.hunk), id: \.self) { i in
                if let l = rows[i].line {
                    Text(verbatim: "@@ \(l.text)")
                        .font(DiffRuler.font)
                        .foregroundStyle(Theme.text3)
                        .lineLimit(1)
                        .padding(.horizontal, 12)
                        .frame(height: ruler.height(i))
                        .offset(y: ruler.tops[i])
                }
            }
        }
        .frame(maxWidth: .infinity, minHeight: ruler.height, alignment: .topLeading)
        .accessibilityHidden(true)
    }

    private func bar(_ on: (PatchRow) -> Bool) -> [Int] { rows.indices.filter { on(rows[$0]) } }
}

/// Whole rows filled edge to edge, in one shape.
private struct DiffBars: Shape {
    let ruler: DiffRuler
    let rows: [Int]

    nonisolated func path(in rect: CGRect) -> Path {
        var p = Path()
        for i in rows {
            p.addRect(CGRect(x: rect.minX, y: rect.minY + ruler.tops[i], width: rect.width, height: ruler.tops[i + 1] - ruler.tops[i]))
        }
        return p
    }
}
