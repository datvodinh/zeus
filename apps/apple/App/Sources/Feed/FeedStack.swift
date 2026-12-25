import AppRules
import DesignSystem
import SwiftUI

struct FeedStack<Row: Identifiable, Drawn: View, End: View>: View {
    @Environment(\.feedStand) private var stand
    let rows: [Row]
    let lines: (Row) -> Int
    @ViewBuilder let row: (Row) -> Drawn
    @ViewBuilder let end: End
    @State private var first: Row.ID?

    private struct Part: Identifiable {
        let id: Row.ID
        let range: Range<Int>
    }

    var body: some View {
        let was = rows.lastIndex { $0.id == first }
        let cut = FeedLaying.cut(rows: rows.count, was: was, atEnd: stand?.near ?? true) { lines(rows[$0]) }
        let _ = Trial.says("stack: \(rows.count) rows, \(cut) lazy")
        if Trial.on("lazy"), rows.count > FeedLaying.whole {
            LazyVStack(alignment: .leading, spacing: FeedStand.gap) {
                ForEach(rows) { drawn($0) }
                end
            }
        } else {
            VStack(alignment: .leading, spacing: FeedStand.gap) {
                if cut > 0 { older(cut) }
                ForEach(rows[cut...]) { drawn($0) }
                end
            }
            .onChange(of: rows.indices.contains(cut) ? rows[cut].id : nil, initial: true) { _, now in first = now }
        }
    }

    private func older(_ cut: Int) -> some View {
        LazyVStack(alignment: .leading, spacing: FeedStand.gap) {
            if Trial.on("even") {
                ForEach(even(cut)) { part in
                    VStack(alignment: .leading, spacing: FeedStand.gap) { ForEach(rows[part.range]) { drawn($0) } }
                }
            } else if Trial.on("first") {
                let lead = lead(cut)
                VStack(alignment: .leading, spacing: FeedStand.gap) { ForEach(rows[..<lead]) { drawn($0) } }
                ForEach(rows[lead..<cut]) { drawn($0) }
            } else {
                ForEach(rows[..<cut]) { drawn($0) }
            }
        }
    }

    private func drawn(_ one: Row) -> some View {
        let _ = Trial.says("row \(rows.firstIndex { $0.id == one.id } ?? -1), \(lines(one)) lines")
        return row(one)
    }

    private func even(_ cut: Int) -> [Part] {
        var out: [Part] = []
        var from = 0
        var have = 0
        for n in 0..<cut {
            have += max(2, lines(rows[n]))
            guard have >= 24 || n == cut - 1 else { continue }
            out.append(Part(id: rows[from].id, range: from..<(n + 1)))
            from = n + 1
            have = 0
        }
        return out
    }

    private func lead(_ cut: Int) -> Int {
        let all = rows[..<cut].reduce(0) { $0 + max(2, lines($1)) }
        var have = 0
        for n in 0..<cut {
            have += max(2, lines(rows[n]))
            if have * (cut - n) >= all { return n + 1 }
        }
        return cut
    }
}
