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
    var sent = ""
    var reveal: String?
    var revealed: () -> Void = {}
    @ViewBuilder let content: Content
    @State private var stand = FeedStand()
    @State private var marked: FoundRow?
    @State private var far = false
    @State private var fresh = false
    @State private var unfolding = 0
    @State private var room: CGFloat = 0
    @State private var held: Date?
    @State private var turn = 0
    @State private var spot = ScrollPosition(edge: .bottom)

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView { laid }
            .modifier(Spots(spot: $spot))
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
                stand.moves(now)
                if now == .interacting { held = nil }
            }
            .onScrollGeometryChange(for: FeedGeometry.self) {
                FeedGeometry($0)
            } action: { was, now in
                settle(proxy)
                if was.wide > 0, was.wide != now.wide { hold() }
                if held.map({ $0 > Date() }) ?? false {
                    proxy.scrollTo("bottom", anchor: .bottom)
                } else if was.low != now.low, stand.rides, reveal == nil {
                    Trial.note("f \(was.high),\(was.low),\(was.left)>\(now.high),\(now.low),\(now.left) p\(now.page)")
                    Trial.follows()
                    follows(from: was, to: now, proxy)
                } else {
                    stands(now, rose: now.rose(from: was), proxy)
                }
            }
            .task(id: held) {
                stand.still = held != nil || unfolding > 0
                guard let until = held else { return }
                try? await Task.sleep(for: .seconds(max(0, until.timeIntervalSinceNow)))
                guard !Task.isCancelled else { return }
                held = nil
                proxy.scrollTo("bottom", anchor: .bottom)
            }
            .onScrollGeometryChange(for: Bool.self) { g in
                FeedLaying.adrift(content: g.contentSize.height, top: g.visibleRect.minY, bottom: g.visibleRect.maxY)
            } action: { _, lost in
                if lost, !stand.moving { proxy.scrollTo("bottom", anchor: .bottom) }
            }
            .onAppear {
                stand.unfolds = unfolds
                settle(proxy)
            }
            .task {
                var slept = 0
                for at in FeedLaying.looksMs {
                    try? await Task.sleep(for: .milliseconds(at - slept))
                    slept = at
                    if Task.isCancelled { return }
                    settle(proxy, look: true)
                }
            }
            .onChange(of: last) { _, _ in
                if stand.near {
                    withAnimation(stand.left > 2 ? .settle : nil) { proxy.scrollTo("bottom", anchor: .bottom) }
                } else {
                    withAnimation(.settle) {
                        fresh = true
                        far = true
                    }
                }
            }
            .onChange(of: sent) { _, now in if !now.isEmpty, !stand.near { toBottom(proxy) } }
            .modifier(
                RevealScroll(proxy: proxy, stand: stand, id: reveal, key: client.outbox.key) { id in
                    marked = FoundRow(id: id)
                    revealed()
                }
            )
            .environment(\.foundRow, marked)
            .environment(\.feedStand, stand)
            .id(turn)
            .overlay(alignment: .top) { FindBar(stream: stream, items: items, proxy: proxy, stand: stand).padding(.top, 8) }
            .overlay(alignment: .bottom) {
                if far {
                    DownButton(fresh: fresh) { toBottom(proxy) }
                        .padding(.bottom, 4)
                        .transition(.scale(scale: 0.86).combined(with: .offset(y: 10)).combined(with: .opacity))
                }
            }
            .transaction { if stand.sinceOpenMs < FeedLaying.restsMs { $0.animation = nil } }
        }
    }

    @ViewBuilder private var laid: some View {
        #if os(iOS)
            if Trial.has("K4") {
                column
            } else {
                ZStack(alignment: .bottom) {
                    Color.clear.containerRelativeFrame(.vertical) { high, _ in Trial.has("K3") ? stand.atLeast(high) : high }
                    if Trial.has("K1") || Trial.has("K3") { column } else { column.modifier(Pinned()) }
                }
            }
        #else
            column.frame(minHeight: room, alignment: .bottom)
        #endif
    }

    private var column: some View {
        let pane = ground == .pane
        return VStack(spacing: 0) {
            content
                .padding(.horizontal, slim ? 16 : Kit.pick(16, pad: 28, mac: 28))
                .padding(.top, pane ? Kit.pick(10, pad: 18, mac: 14) : Kit.pick(12, pad: 16, mac: 16))
                .padding(.bottom, pane ? 16 : Kit.pick(4, pad: 12, mac: 12))
            Color.clear.frame(height: 1).id("bottom")
        }
        .coordinateSpace(.named(FeedStand.column))
        .background(ScrollHook(stand: stand).frame(width: 0, height: 0).accessibilityHidden(true))
        .frame(maxWidth: Kit.wide && !slim ? 776 : .infinity)
        .frame(maxWidth: .infinity)
        .contentShape(Rectangle())
        .modifier(TouchClosesKeyboard())
    }

    private func unfolds(_ on: Bool) {
        stand.touched = true
        if on {
            unfolding += 1
            stand.unfolding = true
            stand.still = true
        } else {
            Task {
                try? await Task.sleep(for: .milliseconds(120))
                unfolding -= 1
                stand.unfolding = unfolding > 0
                stand.still = held != nil || unfolding > 0
            }
        }
    }

    private func settle(_ proxy: ScrollViewProxy, look: Bool = false) {
        let done = look ? 0 : stand.settled
        guard FeedLaying.settle(touched: stand.touched, revealing: reveal != nil, sinceOpenMs: stand.sincePlacedMs, done: done) else { return }
        if !look { stand.settled += 1 }
        if Trial.has("A4"), stand.sinceOpenMs > 1500 { return }
        if Trial.has("A2"), stand.sinceOpenMs > 1500, stand.sincePlacedMs < 50, let last = stand.last {
            proxy.scrollTo(last, anchor: .bottom)
            return
        }
        proxy.scrollTo("bottom", anchor: .bottom)
    }

    private func hold() {
        guard FeedLaying.holds(near: stand.near, moving: stand.moving, revealing: reveal != nil, unfolding: unfolding > 0) else { return }
        stand.still = true
        held = Date().addingTimeInterval(Double(FeedLaying.holdMs) / 1000)
    }

    private func follows(from was: FeedGeometry, to now: FeedGeometry, _ proxy: ScrollViewProxy) {
        #if os(iOS)
            let fits = Trial.has("K4") && now.high <= now.page - now.low
            if Glide.follows(stand, left: now.left, by: stand.goes(from: was, to: now), moves: !fits) {
                if !fits { Task { @MainActor in proxy.scrollTo("bottom", anchor: .bottom) } }
                return
            }
        #endif
        withAnimation(.keyboard) { proxy.scrollTo("bottom", anchor: .bottom) }
    }

    private func stands(_ now: FeedGeometry, rose: Bool, _ proxy: ScrollViewProxy) {
        stand.stands(left: now.left, rose: rose)
        stand.returns { if reveal == nil { proxy.scrollTo("bottom", anchor: .bottom) } }
        if stand.near, fresh { withAnimation(.settle) { fresh = false } }
        let away = !stand.near && (fresh || FeedLaying.far(left: now.left, room: now.room))
        if away != far { withAnimation(.settle) { far = away } }
    }

    private func toBottom(_ proxy: ScrollViewProxy) {
        stand.ends()
        withAnimation(.settle) {
            far = false
            fresh = false
        }
        #if DEBUG && os(iOS)
            if !Trial.on.isEmpty { ChromeProbe.shared.arrow() }
        #endif
        if Trial.has("A5") {
            #if os(iOS)
                if let leaving = Glide.leaves(stand, over: ground.back) {
                    stand.leaving = leaving
                    stand.opensAnew()
                    turn += 1
                    return
                }
            #endif
        }
        if Trial.has("A0") {
            if !Glide.toEnd(stand, over: ground.back, jump: nil) { proxy.scrollTo("bottom", anchor: .bottom) }
            Task { @MainActor in proxy.scrollTo("bottom", anchor: .bottom) }
            return
        }
        stand.places()
        let jump = { jumps(proxy) }
        if !Glide.toEnd(stand, over: ground.back, jump: jump) { jump() }
    }

    private func jumps(_ proxy: ScrollViewProxy) {
        if Trial.has("A4") {
            spot.scrollTo(edge: .bottom)
            return
        }
        guard !Trial.has("A1"), let last = stand.last else {
            proxy.scrollTo("bottom", anchor: .bottom)
            Task { @MainActor in proxy.scrollTo("bottom", anchor: .bottom) }
            return
        }
        proxy.scrollTo(last, anchor: .bottom)
        Task { @MainActor in
            try? await Task.sleep(for: .milliseconds(50))
            proxy.scrollTo("bottom", anchor: .bottom)
        }
    }
}

private struct Spots: ViewModifier {
    @Binding var spot: ScrollPosition

    func body(content: Content) -> some View {
        if Trial.has("A4") { content.scrollPosition($spot) } else { content }
    }
}
