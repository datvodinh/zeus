import Components
import DesignSystem
import Mochi
import SwiftUI

struct Tail<Aside: View>: View {
    private static var least: TimeInterval { 0.9 }

    let now: Now
    let look: Look
    var open = false
    var onOpen: (() -> Void)?
    @ViewBuilder let aside: Aside
    @State private var last: Now?
    @State private var since = Date.distantPast

    private var shown: Now { if now.live, let last, last.live { last } else { now } }

    var body: some View {
        let shown = shown
        Group {
            if shown.live, let onOpen {
                Button(action: onOpen) { line(shown).contentShape(Rectangle()) }
                    .buttonStyle(.press)
                    .accessibilityValue(open ? "Shown" : "Hidden")
                    .accessibilityIdentifier("tail")
            } else {
                HStack(spacing: 12) {
                    line(shown).accessibilityIdentifier("tail")
                    aside
                }
            }
        }
        .padding(.leading, Kit.pointer ? -2 : 0)
        .animation(.fade, value: shown)
        .task(id: now) {
            guard last != now else { return }
            if now.live, last?.live == true {
                let left = Self.least - Date().timeIntervalSince(since)
                if left > 0 { try? await Task.sleep(for: .seconds(left)) }
                if Task.isCancelled { return }
            }
            since = Date()
            last = now
        }
    }

    private func line(_ now: Now) -> some View {
        let size: CGFloat = Kit.pick(40, pad: 40, mac: 34)
        return HStack(spacing: Kit.pick(15, pad: 15, mac: 13)) {
            Face(look, mood: now.mood, size: size, seat: now.item.isEmpty ? .head : .hand, item: now.item)
            HStack(spacing: 6) {
                Text(verbatim: now.words)
                    .font(.system(size: TextScale.shared.font(Kit.pick(15, pad: 15, mac: 13)), weight: .medium))
                    .foregroundStyle(now.live ? Theme.text : Theme.text3)
                    .lineLimit(1)
                    .contentTransition(.opacity)
                if now.live, onOpen != nil, !Kit.wide { FoldMark(open: open).foregroundStyle(Theme.text2) }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .frame(minHeight: size)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(now.words.isEmpty ? now.mood.rawValue : now.words)
    }
}
