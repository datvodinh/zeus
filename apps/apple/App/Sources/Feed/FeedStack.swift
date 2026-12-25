import AppRules
import DesignSystem
import SwiftUI

struct FeedStack<Row: Identifiable, Drawn: View, End: View>: View where Row.ID == String {
    @Environment(\.feedStand) private var stand
    let rows: [Row]
    let lines: (Row) -> Int
    @ViewBuilder let row: (Row) -> Drawn
    @ViewBuilder let end: End
    @State private var first: Row.ID?

    var body: some View {
        let was = rows.lastIndex { $0.id == first }
        let cut = FeedLaying.cut(rows: rows.count, was: was, atEnd: stand?.near ?? true) { lines(rows[$0]) }
        if Trial.on("lazy"), rows.count > FeedLaying.whole {
            LazyVStack(alignment: .leading, spacing: FeedStand.gap) {
                ForEach(rows, content: row)
                end
            }
        } else {
            VStack(alignment: .leading, spacing: FeedStand.gap) {
                if cut > 0 { OlderRows(rows: rows[..<cut], lines: lines, row: row) }
                ForEach(rows[cut...], content: row)
                end
            }
            .onChange(of: rows.indices.contains(cut) ? rows[cut].id : nil, initial: true) { _, now in first = now }
        }
    }
}
