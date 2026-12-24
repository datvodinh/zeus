import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct FeedScroll<Content: View>: View {
    @Environment(Client.self) private var client
    @Environment(\.ground) private var ground
    @Environment(\.slim) private var slim
    let stream: String
    let items: [Item]
    let last: String
    var reveal: String?
    var revealed: () -> Void = {}
    @ViewBuilder let content: Content
    @State private var marked: FoundRow?
    @State private var near = true
    @State private var far = false
    @State private var fresh = false
    @State private var opened = Date()
    @State private var touched = false
    @State private var settled = 0
    @State private var idle = true
    @State private var unfolding = 0
    @State private var room: CGFloat = 0
    @State private var held: Date?

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                column.frame(minHeight: room, alignment: .bottom)
            }
            .onGeometryChange(for: CGFloat.self) {
                Kit.pointer ? $0.size.height : 0
            } action: {
                room = $0
            }
            .modifier(TouchClosesKeyboard(alone: false))
            .screen()
            .scrollEdgeEffectStyle(.soft, for: .all)
            .defaultScrollAnchor(.bottom, for: .initialOffset)
            .defaultScrollAnchor(unfolding > 0 ? .top : .bottom, for: .sizeChanges)
            .defaultScrollAnchor(.bottom, for: .alignment)
            .scrollDismissesKeyboard(.immediately)
            .onScrollPhaseChange { _, now in
                if now == .interacting {
                    touched = true
                    held = nil
                }
                idle = now == .idle
            }
            .onScrollGeometryChange(for: [CGFloat].self) { g in
                let fromEnd = g.contentSize.height - g.visibleRect.maxY
                return [g.contentSize.height, g.containerSize.height, g.contentInsets.bottom, fromEnd, g.containerSize.width].map { $0.rounded() }
            } action: { was, now in
                settle(proxy)
                if was[4] > 0, was[4] != now[4] { hold() }
                if held.map({ $0 > Date() }) ?? false {
                    proxy.scrollTo("bottom", anchor: .bottom)
                } else {
                    stand(fromEnd: now[3], room: now[1])
                }
            }
            .task(id: held) {
                guard let until = held else { return }
                try? await Task.sleep(for: .seconds(max(0, until.timeIntervalSinceNow)))
                guard !Task.isCancelled else { return }
                held = nil
                proxy.scrollTo("bottom", anchor: .bottom)
            }
            .onScrollGeometryChange(for: Bool.self) { g in
                FeedLaying.adrift(content: g.contentSize.height, top: g.visibleRect.minY, bottom: g.visibleRect.maxY)
            } action: { _, lost in
                if lost, idle { proxy.scrollTo("bottom", anchor: .bottom) }
            }
            .onAppear { settle(proxy) }
            .task {
                var slept = 0
                for at in FeedLaying.looksMs {
                    try? await Task.sleep(for: .milliseconds(at - slept))
                    slept = at
                    if Task.isCancelled { return }
                    settle(proxy)
                }
            }
            .onChange(of: last) { _, _ in
                if near {
                    withAnimation(.fade) { proxy.scrollTo("bottom", anchor: .bottom) }
                } else {
                    withAnimation(.settle) {
                        fresh = true
                        far = true
                    }
                }
            }
            .modifier(
                RevealScroll(proxy: proxy, id: reveal, key: client.outbox.key) { id in
                    marked = FoundRow(id: id)
                    revealed()
                }
            )
            .environment(\.foundRow, marked)
            .environment(\.unfolds, unfolds)
            .overlay(alignment: .top) { FindBar(stream: stream, items: items, proxy: proxy).padding(.top, 8) }
            .overlay(alignment: .bottom) {
                if far {
                    DownButton(fresh: fresh) { toBottom(proxy) }
                        .padding(.bottom, 4)
                        .transition(.scale(scale: 0.86).combined(with: .offset(y: 10)).combined(with: .opacity))
                }
            }
        }
    }

    private var column: some View {
        let pane = ground == .pane
        return VStack(spacing: 0) {
            content
            Color.clear.frame(height: 1).id("bottom")
        }
        .padding(.horizontal, slim ? 16 : Kit.pick(16, pad: 28, mac: 28))
        .padding(.top, pane ? Kit.pick(10, pad: 18, mac: 14) : Kit.pick(0, pad: 16, mac: 16))
        .padding(.bottom, pane ? 17 : Kit.pick(5, pad: 13, mac: 13))
        .frame(maxWidth: Kit.wide && !slim ? 776 : .infinity)
        .frame(maxWidth: .infinity)
        .contentShape(Rectangle())
        .modifier(TouchClosesKeyboard())
    }

    private func unfolds(_ on: Bool) {
        touched = true
        if on {
            unfolding += 1
        } else {
            Task {
                try? await Task.sleep(for: .milliseconds(120))
                unfolding -= 1
            }
        }
    }

    private func settle(_ proxy: ScrollViewProxy) {
        let since = Int(Date().timeIntervalSince(opened) * 1000)
        guard FeedLaying.settle(touched: touched, revealing: reveal != nil, sinceOpenMs: since, done: settled) else { return }
        settled += 1
        proxy.scrollTo("bottom", anchor: .bottom)
    }

    private func hold() {
        guard FeedLaying.holds(near: near, moving: !idle, revealing: reveal != nil, unfolding: unfolding > 0) else { return }
        held = Date().addingTimeInterval(Double(FeedLaying.holdMs) / 1000)
    }

    private func stand(fromEnd: CGFloat, room: CGFloat) {
        let close = FeedLaying.near(fromEnd: fromEnd)
        if close != near { near = close }
        if close, fresh { withAnimation(.settle) { fresh = false } }
        let away = FeedLaying.far(fromEnd: fromEnd, room: room) || (fresh && !close)
        if away != far { withAnimation(.settle) { far = away } }
    }

    private func toBottom(_ proxy: ScrollViewProxy) {
        guard FeedLaying.jumpAnimated(moving: !idle) else {
            proxy.scrollTo("bottom", anchor: .bottom)
            Task { @MainActor in proxy.scrollTo("bottom", anchor: .bottom) }
            return
        }
        withAnimation(.settle) {
            proxy.scrollTo("bottom", anchor: .bottom)
        } completion: {
            proxy.scrollTo("bottom", anchor: .bottom)
        }
    }
}

private struct DownButton: View {
    let fresh: Bool
    let action: () -> Void

    var body: some View {
        let high: CGFloat = Kit.pick(44, pad: 44, mac: 32)
        Button(action: action) {
            HStack(spacing: 6) {
                Image(systemName: "arrow.down").font(.drawn(Kit.pick(fresh ? 15 : 17, pad: fresh ? 15 : 17, mac: 12), .semibold))
                if fresh { Text("New").font(.drawn(Kit.pick(15, pad: 15, mac: 12), .semibold)).transition(.opacity) }
            }
            .foregroundStyle(Theme.text)
            .frame(width: fresh ? Kit.pick(90, pad: 90, mac: 74) : high, height: high)
            .contentShape(Capsule())
        }
        .buttonStyle(.press)
        .floats(in: .capsule, touch: true)
        .accessibilityLabel(fresh ? "New, Scroll to Bottom" : "Scroll to Bottom")
        .accessibilityIdentifier("scroll-to-bottom")
    }
}
