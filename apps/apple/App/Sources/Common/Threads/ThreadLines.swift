import AppRules
import DesignSystem
import SwiftUI

struct ThreadLines<Lead: View, Aside: View>: View {
    private let title: Text
    private let line: Text?
    private let red: Bool
    private let bare: Bool
    private let centered: Bool
    private let lines: Int
    private let cut: Text.TruncationMode
    private let lead: Lead
    private let aside: Aside

    init(
        title: Text, line: Text?, red: Bool = false, bare: Bool = true, centered: Bool = false, lines: Int = 1,
        cut: Text.TruncationMode = .tail, @ViewBuilder lead: () -> Lead = { EmptyView() }, @ViewBuilder aside: () -> Aside
    ) {
        self.title = title
        self.line = line
        self.red = red
        self.bare = bare
        self.centered = centered
        self.lines = lines
        self.cut = cut
        self.lead = lead()
        self.aside = aside()
    }

    static func high(lines: Int) -> CGFloat {
        let free = 2 * RowSpace.high + 1
        let words = Role.strong.line + CGFloat(lines) * Role.sub.line
        return max(Kit.pointer ? 44 : 0, free + words)
    }

    var body: some View {
        HStack(alignment: lines > 1 ? .top : .center, spacing: RowIcon.gap) {
            lead
            HStack(alignment: centered ? .center : .firstTextBaseline, spacing: 12) {
                VStack(alignment: .leading, spacing: 1) {
                    title.words(.strong).foregroundStyle(Theme.text).lineLimit(1).truncationMode(cut)
                    line?
                        .words(.sub)
                        .foregroundStyle(red ? Theme.danger : Theme.text2)
                        .lineLimit(lines)
                        .multilineTextAlignment(.leading)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                aside.layoutPriority(1)
            }
        }
        .padding(.horizontal, bare ? RowSpace.side : Kit.pick(18, pad: 16, mac: 14))
        .padding(.vertical, bare ? RowSpace.high : Kit.pick(13, pad: 11, mac: 8))
        .frame(minHeight: Kit.pointer ? 44 : nil)
    }
}

/// The free room in a row of a list, around its words.
enum RowSpace {
    static var side: CGFloat { Kit.wide ? Kit.tileSide : 16 }
    static var high: CGFloat { Kit.pick(11, pad: 8, mac: 7) }
}

struct RowIcon: View {
    static var wide: CGFloat { Kit.pick(26, pad: 24, mac: 20) }
    static var gap: CGFloat { Kit.pick(12, pad: 12, mac: 8) }
    private let name: String

    init(_ name: String) {
        self.name = name
    }

    var body: some View {
        Image(systemName: name)
            .font(.system(size: Kit.pick(19, pad: 18, mac: 14)))
            .foregroundStyle(Theme.text2)
            .frame(width: Self.wide)
            .accessibilityHidden(true)
    }
}

struct RowTime: View {
    private let words: String

    init(_ words: String) {
        self.words = words
    }

    init(_ ms: Int64) {
        words = ms > 0 ? Fmt.when(ms) : ""
    }

    var body: some View { if !words.isEmpty { Text(verbatim: words).words(.sub).monospacedDigit().foregroundStyle(Theme.text3) } }
}

extension View {
    func iconInset() -> some View { lineInset(Kit.now.rowSide + RowIcon.wide + RowIcon.gap) }
}
