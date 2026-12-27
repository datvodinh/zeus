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
    @State private var opening = 0

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                page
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
                if stand.moves(now), stand.left > 1 { proxy.scrollTo("bottom", anchor: .bottom) }
                if now == .interacting { stand.lets() }
            }
            .onScrollGeometryChange(for: FeedGeometry.self) {
                FeedGeometry($0)
            } action: { was, now in
                logged(
                    "G",
                    "\(stand.number) wide \(was.wide) \(now.wide) high \(was.high) \(now.high) left \(was.left) \(now.left) low \(was.low) \(now.low) room \(now.room) page \(now.page), \(stand.word)"
                )
                stand.page = now.page
                settle(proxy)
                if was.wide > 0, was.wide != now.wide { hold(proxy) }
                if stand.holds {
                    if now.left > 1 { proxy.scrollTo("bottom", anchor: .bottom) }
                } else if was.low != now.low, stand.follows, reveal == nil {
                    follows(now, proxy)
                } else {
                    stands(now, rose: now.rose(from: was), proxy)
                }
            }
            .onScrollGeometryChange(for: Bool.self) { g in
                FeedLaying.adrift(content: g.contentSize.height, top: g.visibleRect.minY, bottom: g.visibleRect.maxY)
            } action: { _, lost in
                if lost, !stand.moving { proxy.scrollTo("bottom", anchor: .bottom) }
            }
            .onAppear {
                stand.onFold = { [$unfolding] in $unfolding.wrappedValue = $0 }
                stand.onNews = { [$fresh, $far] in withAnimation(.settle) { ($fresh.wrappedValue, $far.wrappedValue) = (true, true) } }
                #if DEBUG && os(iOS)
                    ChromeProbe.shared.keeps(stand)
                #endif
                opens(proxy)
            }
            .onDisappear {
                stand.pointed?.leaves()
                stand.leaves()
                marked = nil
            }
            .task(id: opening) {
                var rested = false
                while stand.sinceOpenMs < FeedLaying.settleMs {
                    try? await Task.sleep(for: .milliseconds(FeedLaying.tickMs))
                    if Task.isCancelled { return }
                    stand.ticks()
                    if FeedLaying.looksMs.contains(stand.sinceOpenMs) { settle(proxy, look: true) }
                    if stand.rests, !rested { stand.looks.again() }
                    rested = stand.rests
                }
                stand.bar(shows: true)
            }
            .onChange(of: last) { _, _ in
                if stand.near { withAnimation(stand.ends ? nil : .settle) { proxy.scrollTo("bottom", anchor: .bottom) } }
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
            .transaction {
                if $0.unfolds { stand.goesAlone() }
                let rides = $0.feeds && stand.rides
                if rides { $0.kept = $0.animation }
                let stops = rides || !stand.rests || !without("old") && stand.turns && !$0.unfolds
                if let moves = $0.animation {
                    let marks = "\($0.feeds ? " feeds" : "")\($0.unfolds ? " unfolds" : "")"
                    logged("X", "\(stand.number) \(stops ? "stopped" : "goes")\(marks) \(moves), \(stand.word)")
                }
                if stops { $0.animation = nil }
            }
            .modifier(TopDim())
            .overlay(alignment: .top) { FindBar(stream: stream, items: items, proxy: proxy, stand: stand).padding(.top, 8) }
            .overlay(alignment: .bottom) {
                if far {
                    DownButton(fresh: fresh) { toBottom(proxy) }
                        .padding(.bottom, 4)
                        .transition(.scale(scale: 0.86).combined(with: .offset(y: 10)).combined(with: .opacity))
                }
            }
        }
        .modifier(OnlyMoves(on: !slim))
    }

    @ViewBuilder private var page: some View {
        let column = column.unpinned().coordinateSpace(.named(FeedStand.column)).pins { !$0.unfolds }
        #if os(iOS)
            ZStack(alignment: .bottom) {
                FeedFloor(stand: stand)
                column
            }
        #else
            column.frame(minHeight: room, alignment: .bottom).modifier(Quieted(quiet: stand.quiet))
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
        .background(ScrollHook(stand: stand).frame(width: 0, height: 0).accessibilityHidden(true))
        .frame(maxWidth: Kit.wide && !slim ? FeedStand.widest : .infinity)
        .frame(maxWidth: .infinity)
        .contentShape(Rectangle())
        .modifier(TouchClosesKeyboard())
    }

    /// On a Mac a page you go back to was out of the window, and opens on its end like a new one. On a phone it lay under
    /// another, and stands where you left it.
    private func opens(_ proxy: ScrollViewProxy) {
        if Kit.pointer, reveal == nil {
            stand.goesToItsEnd()
            (far, fresh) = (false, false)
        } else {
            stand.opens()
        }
        settle(proxy)
    }

    private func settle(_ proxy: ScrollViewProxy, look: Bool = false) {
        let done = look ? 0 : stand.settled
        guard FeedLaying.settle(touched: stand.touched, revealing: reveal != nil, sinceOpenMs: stand.sinceOpenMs, done: done) else { return }
        if !look { stand.settled += 1 }
        proxy.scrollTo("bottom", anchor: .bottom)
    }

    private func hold(_ proxy: ScrollViewProxy) {
        guard FeedLaying.holds(near: stand.near, moving: stand.moving, revealing: reveal != nil, unfolding: stand.unfolding) else { return }
        stand.holds { proxy.scrollTo("bottom", anchor: .bottom) }
    }

    private func follows(_ now: FeedGeometry, _ proxy: ScrollViewProxy) {
        #if os(iOS)
            if Glide.follows(stand, left: now.left) {
                Task { @MainActor in proxy.scrollTo("bottom", anchor: .bottom) }
                return
            }
        #endif
        logged("A", "follows")
        withAnimation(.keyboard) { proxy.scrollTo("bottom", anchor: .bottom) }
    }

    private func stands(_ now: FeedGeometry, rose: Bool, _ proxy: ScrollViewProxy) {
        stand.stands(left: now.left, rose: rose)
        stand.returns { if reveal == nil { proxy.scrollTo("bottom", anchor: .bottom) } }
        if stand.near, fresh { withAnimation(.settle) { fresh = false } }
        let away = !stand.near && (fresh || FeedLaying.far(left: stand.left, room: now.room))
        if away != far {
            logged("A", "far \(away)")
            withAnimation(.settle) { far = away }
        }
    }

    private func toBottom(_ proxy: ScrollViewProxy) {
        stand.goesToItsEnd()
        opening += 1
        withAnimation(.settle) {
            far = false
            fresh = false
        }
        let glide = Glide(stand, over: ground.back)
        if let last = stand.last { proxy.scrollTo(last, anchor: .bottom) }
        Task { @MainActor in
            for _ in 0..<3 {
                try? await Task.sleep(for: .milliseconds(16))
                proxy.scrollTo("bottom", anchor: .bottom)
            }
            glide?.runs(stand)
        }
    }
}

/// Beside its column a wide page has nothing. On a Mac all of it moves as one (`Room`). What stands around the feed asks how
/// small it could be, and all of its rows would be laid out for the answer.
private struct OnlyMoves: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            if on, Kit.wide { content.modifier(KeepsWidth(least: FeedStand.widest)) } else if Kit.wide { content.steady() } else { content }
        #else
            content.steady()
        #endif
    }
}
