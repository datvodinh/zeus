import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactTable: View {
    @Environment(\.onPaper) private var onPaper
    let t: TableVm
    var most = 300
    var preview = false
    var parts = Parts()
    @State private var all = false
    @State private var room: CGFloat = 0
    @State private var sizes = TableSizes()

    private var role: Role { Kit.pick(.sub, pad: .body, mac: .body) }
    private var points: CGFloat { onPaper ? 15 : TextScale.shared.font(role.size) }
    private var small: CGFloat { onPaper ? 13 : TextScale.shared.font(Role.small.size) }

    var body: some View {
        let shown = all ? t.rows : Array(t.rows.prefix(most))
        let widths = sizes.widths(t, shown, cell: points, head: small, room: room)
        VStack(spacing: 0) {
            ScrollView(.horizontal, showsIndicators: false) {
                VStack(alignment: .leading, spacing: 0) {
                    head(widths)
                    ForEach(Array(shown.enumerated()), id: \.offset) { _, r in row(r, widths) }
                }
            }
            .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
            .scrollDisabled(preview)
            .scrollClipDisabled(widths.reduce(0, +) + TableSizes.gap * CGFloat(max(0, widths.count - 1)) <= room + 1)
            if !preview, shown.count < t.rows.count {
                Button("Show all \(t.rows.count.formatted()) rows") { all = true }
                    .buttonStyle(.quiet.small)
                    .padding(.vertical, 12)
                    .accessibilityIdentifier("table-all")
            }
        }
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            room = $0
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("table")
    }

    private func head(_ widths: [CGFloat]) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: TableSizes.gap) {
            ForEach(Array(t.columns.enumerated()), id: \.offset) { j, c in
                Text(c.label)
                    .font(.system(size: small, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .lineLimit(1)
                    .frame(width: widths[j], alignment: c.numeric ? .trailing : .leading)
                    .accessibilityAddTraits(.isHeader)
            }
        }
        .padding(.vertical, Kit.pick(11, pad: 9, mac: 8))
    }

    private func row(_ r: TableRowVm, _ widths: [CGFloat]) -> some View {
        Part(parts: parts, anchor: r.anchor, label: r.label, at: .trailing, shift: CGSize(width: 23, height: 0)) {
            HStack(alignment: .firstTextBaseline, spacing: TableSizes.gap) {
                ForEach(Array(r.cells.prefix(widths.count).enumerated()), id: \.offset) { j, cell in
                    let numeric = t.columns[j].numeric
                    Text(cell)
                        .font(.system(size: points, weight: j == 0 ? .semibold : Kit.reading))
                        .monospacedDigit()
                        .foregroundStyle(j == 0 ? Theme.text : Theme.text2)
                        .multilineTextAlignment(numeric ? .trailing : .leading)
                        .lineLimit(numeric ? 1 : nil)
                        .fixedSize(horizontal: false, vertical: true)
                        .frame(width: widths[j], alignment: numeric ? .trailing : .leading)
                }
            }
            .padding(.vertical, Kit.pick(11, pad: 9, mac: 8))
            .overlay(alignment: .top) { Hairline() }
            .contentShape(Rectangle())
        }
    }
}
