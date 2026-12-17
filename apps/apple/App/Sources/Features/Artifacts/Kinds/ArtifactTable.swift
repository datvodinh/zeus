import CoreFFI
import DesignSystem
import SwiftUI

/// A table: numbers at the end of their cells in figures of one width, a pin at the end of a row with comments, and
/// in comment mode each row tinted as a button that picks it. A long table shows its first rows and the rest on
/// asking, so a big one never stalls the screen.
struct ArtifactTable: View {
    let t: TableVm
    let marks: ArtifactMarks
    @State private var all = false

    private static let first = 300

    private var rows: [TableRowVm] { all ? t.rows : Array(t.rows.prefix(Self.first)) }

    var body: some View {
        let shown = rows
        let widths = Self.widths(t, shown)
        let pinned = !marks.pins.isEmpty
        VStack(alignment: .leading, spacing: 14) {
            ScrollView(.horizontal, showsIndicators: false) {
                VStack(alignment: .leading, spacing: 0) {
                    head(widths, pinned)
                    ForEach(Array(shown.enumerated()), id: \.offset) { _, r in row(r, widths, pinned) }
                }
            }
            if shown.count < t.rows.count {
                Button("Show All \(t.rows.count.formatted()) Rows") { all = true }
                    .buttonStyle(.pill)
                    .frame(maxWidth: .infinity)
                    .accessibilityIdentifier("table-all")
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("table")
    }

    private func head(_ widths: [CGFloat], _ pinned: Bool) -> some View {
        HStack(spacing: 0) {
            ForEach(Array(t.columns.enumerated()), id: \.offset) { j, c in
                Text(c.label)
                    .font(.scaled(size: 13, weight: .semibold))
                    .foregroundStyle(Theme.text2)
                    .lineLimit(1)
                    .frame(width: widths[j], alignment: c.numeric ? .trailing : .leading)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 8)
                    .accessibilityAddTraits(.isHeader)
            }
            if pinned { Color.clear.frame(width: 40, height: 1) }
        }
        .overlay(alignment: .bottom) { Rectangle().fill(Theme.sep).frame(height: 1) }
    }

    private func row(_ r: TableRowVm, _ widths: [CGFloat], _ pinned: Bool) -> some View {
        HStack(alignment: .top, spacing: 0) {
            ForEach(Array(r.cells.prefix(widths.count).enumerated()), id: \.offset) { j, cell in
                Text(cell)
                    .font(.scaled(size: 15))
                    .monospacedDigit()
                    .foregroundStyle(Theme.text)
                    .multilineTextAlignment(t.columns[j].numeric ? .trailing : .leading)
                    .fixedSize(horizontal: false, vertical: true)
                    .frame(width: widths[j], alignment: t.columns[j].numeric ? .trailing : .leading)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 9)
            }
            if pinned { marks.pin(r.anchor).frame(width: 40, alignment: .trailing).padding(.vertical, 5) }
        }
        .background(marks.picking ? Theme.overlay(0.03) : Color.clear)
        .overlay(alignment: .bottom) { Rectangle().fill(Theme.sep).frame(height: 0.5) }
        .overlay {
            if marks.picking {
                Button {
                    marks.pick(ArtifactAnchor(anchor: r.anchor, label: r.label))
                } label: {
                    Color.clear.contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Comment on \(r.label)")
                .accessibilityIdentifier("artifact-pick")
            }
        }
        .accessibilityElement(children: .contain)
    }

    /// Each column as wide as its longest words, at about half the type size a letter, from 48 to 260 points.
    static func widths(_ t: TableVm, _ rows: [TableRowVm]) -> [CGFloat] {
        t.columns.indices.map { j in
            let longest = rows.reduce(t.columns[j].label.count) { m, r in j < r.cells.count ? max(m, r.cells[j].count) : m }
            return min(260, max(48, CGFloat(longest) * 8.4))
        }
    }
}
