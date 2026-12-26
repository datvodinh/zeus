import AppRules
import DesignSystem
import SwiftUI

/// Trial only: the mask can be left out.
private struct Fades<Mask: View>: ViewModifier {
    let on: Bool
    @ViewBuilder let mask: Mask

    func body(content: Content) -> some View { if on { content.mask { mask } } else { content } }
}

struct Brief: View {
    @Environment(\.reading) private var given
    let text: String
    var mine = false
    var by = ""
    var id = "coordinator-note"
    var moreId = "note-more"
    @State private var whole: CGFloat = 0
    @State private var open = false

    var body: some View {
        let cap = (given ?? .chat).high * CGFloat(BriefFold.briefLines)
        let long = whole > 0 ? BriefFold.folds(whole: whole, cap: cap) : BriefFold.likely(text)
        let cut = long && !open
        Sided(.trailing, most: Kit.wide ? .infinity : mine ? 312 : 330, part: Kit.wide ? 0.84 : mine ? 0.88 : 0.92) {
            VStack(spacing: 0) {
                MarkdownText(text)
                    .fixedSize(horizontal: false, vertical: true)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        whole = $0
                    }
                    .frame(height: cut ? cap : long && whole > 0 ? whole : nil, alignment: .top)
                    .clippedHigh()
                    .modifier(Fades(on: !without("brief")) { fade(cut).padding(.horizontal, -Kit.now.gap) })
                if long { more }
            }
            .environment(\.onCard, true)
            .environment(\.hugs, true)
            .environment(\.ink, mine ? Theme.onAccent : Theme.text)
            .padding(.horizontal, Kit.pick(16, pad: 16, mac: 14))
            .padding(.vertical, Kit.pick(9.5, pad: 9.5, mac: 8))
            .background(mine ? Theme.accent : Theme.bubble, in: Theme.rounded(Kit.now.radius.card))
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier(id)
        if !by.isEmpty { Under { Text(by) }.accessibilityIdentifier("bubble-label") }
    }

    private func fade(_ cut: Bool) -> some View {
        VStack(spacing: 0) {
            Theme.mask
            LinearGradient(colors: [Theme.mask, cut ? .clear : Theme.mask], startPoint: .top, endPoint: .bottom).frame(height: 44)
        }
    }

    private var more: some View {
        FoldButton(open: $open) {
            Text(open ? "Less" : "More")
                .words(.sub)
                .foregroundStyle(mine ? Theme.onAccent.opacity(0.7) : Theme.text2)
                .frame(maxWidth: .infinity)
                .padding(.top, Kit.pick(7, pad: 6, mac: 5))
                .padding(.bottom, Kit.pick(4, pad: 3, mac: 2))
                .contentShape(Rectangle())
        }
        .buttonStyle(.lightPress)
        .accessibilityIdentifier(moreId)
    }
}
