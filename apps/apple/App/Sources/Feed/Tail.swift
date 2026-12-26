import Components
import DesignSystem
import Mochi
import SwiftUI

struct Tail<Aside: View>: View {
    private static var least: Double { 0.9 }
    private static var fade: Double { 0.18 }

    @Environment(\.connecting) private var connecting
    let now: Now
    let look: Look
    var open = false
    var onOpen: (() -> Void)?
    @ViewBuilder let aside: Aside
    @State private var stands: Now?
    @State private var since = Date.distantPast
    @State private var clear = false

    var body: some View {
        let now = connecting && now.works ? Now() : now
        let shown = stands ?? now
        VStack(spacing: 0) {
            if !shown.isEmpty {
                HStack(spacing: 12) {
                    line(shown)
                    aside
                }
                .animation(.settle, value: shown)
                .opacity(clear ? 0 : 1)
                .animation(.fade, value: clear)
                .padding(.top, FeedStand.gap)
                .onAppear { clear = false }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .onChange(of: now) { _, now in
            FeedLog.say("tail wants \(now.words), stands \(stands?.words ?? "nil")")
            if FeedLog.tries("c"), stands?.isEmpty == true, !now.isEmpty { (since, clear, stands) = (Date(), true, now) }
        }
        .task(id: now) { await turns(to: now) }
        .onDisappear { stands = nil }
    }

    private func turns(to now: Now) async {
        guard let was = stands else {
            stands = now
            return
        }
        if !now.isEmpty, !was.isEmpty { clear = false }
        guard now != was else { return }
        if was.works, now.works {
            guard await waits(Self.least + since.timeIntervalSinceNow) else { return }
        } else if now.isEmpty, !was.isEmpty {
            guard await waits(was.works ? now.lingers : 0) else { return }
            clear = true
            guard await waits(Self.fade) else { return }
        }
        FeedLog.say("tail turns to \(now.words)")
        since = Date()
        clear = was.isEmpty
        stands = now
    }

    private func waits(_ seconds: Double) async -> Bool {
        if seconds > 0 { try? await Task.sleep(for: .seconds(seconds)) }
        return !Task.isCancelled
    }

    private func line(_ now: Now) -> some View {
        let size: CGFloat = Kit.pick(40, pad: 40, mac: 34)
        let opens = now.works ? onOpen : nil
        return Button {
            opens?()
        } label: {
            HStack(spacing: 0) {
                if let mood = now.mood {
                    Face(look, mood: mood, size: size, seat: now.item.isEmpty ? .head : .hand, item: now.item)
                        .padding(.leading, Kit.pointer ? -2 : 0)
                        .padding(.trailing, Kit.pick(15, pad: 15, mac: 13))
                        .transition(.scale(scale: 0.6, anchor: .leading).combined(with: .opacity))
                }
                HStack(spacing: 6) {
                    Text(verbatim: now.words)
                        .font(.system(size: TextScale.shared.font(Kit.pick(15, pad: 15, mac: 13)), weight: .medium))
                        .foregroundStyle(now.works ? Theme.text : Theme.text3)
                        .lineLimit(1)
                        .contentTransition(.opacity)
                    if opens != nil, !Kit.wide { FoldMark(open: open).foregroundStyle(Theme.text2) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .frame(minHeight: size)
            .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .allowsHitTesting(opens != nil)
        .accessibilityLabel(now.words)
        .accessibilityValue(opens == nil ? "" : open ? "Shown" : "Hidden")
        .accessibilityRemoveTraits(opens == nil ? .isButton : [])
        .accessibilityIdentifier("tail")
    }
}
