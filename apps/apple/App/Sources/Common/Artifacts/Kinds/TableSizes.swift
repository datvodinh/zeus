import CoreFFI
import DesignSystem
import SwiftUI

#if os(iOS)
    import UIKit
    private typealias PlatformFont = UIFont
#else
    import AppKit
    private typealias PlatformFont = NSFont
#endif

@MainActor
final class TableSizes {
    static let gap: CGFloat = 16
    private static let widest: CGFloat = 260
    private static let least: CGFloat = 110
    private var key = ""
    private var full: [CGFloat] = []
    private var low: [CGFloat] = []

    func widths(_ t: TableVm, _ rows: [TableRowVm], cell: CGFloat, head: CGFloat, room: CGFloat) -> [CGFloat] {
        let now = "\(rows.count) \(t.columns.count) \(cell)"
        if now != key {
            key = now
            measure(t, rows, cell, head)
        }
        let room = room - Self.gap * CGFloat(max(0, full.count - 1))
        let wants = full.reduce(0, +)
        let needs = low.reduce(0, +)
        guard room > 0, wants > 0 else { return full }
        if wants <= room { return full.map { $0 * room / wants } }
        if needs >= room { return low }
        return zip(low, full).map { $0 + ($1 - $0) * (room - needs) / (wants - needs) }
    }

    private func measure(_ t: TableVm, _ rows: [TableRowVm], _ cell: CGFloat, _ head: CGFloat) {
        let bold = PlatformFont.monospacedDigitSystemFont(ofSize: cell, weight: .semibold)
        let plain = PlatformFont.monospacedDigitSystemFont(ofSize: cell, weight: .medium)
        let title = PlatformFont.systemFont(ofSize: head, weight: .semibold)
        full = []
        low = []
        for (j, column) in t.columns.enumerated() {
            let top = wide(column.label, title)
            let font = j == 0 ? bold : plain
            let longest = rows.lazy.compactMap { j < $0.cells.count ? $0.cells[j] : nil }.sorted { $0.count > $1.count }.prefix(12)
            let most = max(top, longest.map { wide($0, font) }.max() ?? 0)
            full.append(column.numeric ? most : min(max(top, Self.widest), most))
            low.append(column.numeric ? most : max(top, min(Self.least, most)))
        }
    }

    private func wide(_ words: String, _ font: PlatformFont) -> CGFloat {
        ceil(NSAttributedString(string: words, attributes: [.font: font]).size().width) + 1
    }
}
