import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A feed that keeps to the bottom while you're at the bottom. Scrolled more than a screen's worth away, a glass arrow
/// takes you back; new activity while you're away turns it into the New activity capsule.
struct FeedScroll<Content: View, Top: View>: View {
    let last: String
    /// A thread fades out under its pinned live screen.
    var fade = false
    /// A question off screen: the white capsule above the composer scrolls to it.
    var jump: (id: String, title: String)?
    /// A row search found: the feed scrolls it to the middle, then calls `revealed`.
    var reveal: String?
    var revealed: (String) -> Void = { _ in }
    @ViewBuilder var content: Content
    @ViewBuilder var header: (ScrollViewProxy) -> Top
    @State private var nearBottom = true
    @State private var far = false
    @State private var fresh = false
    @State private var opened = Date()
    @State private var touched = false
    @State private var settled = 0
    @State private var idle = true

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: Theme.mac ? 10 : 12) {
                    content
                    Color.clear.frame(height: 1).id("bottom")
                }
                .padding(.horizontal, Theme.mac ? 28 : Theme.S.edge)
                .padding(.top, fade ? Self.fadeHeight : 8)
                .frame(maxWidth: Theme.mac ? 720 : .infinity)
                .frame(maxWidth: .infinity)
                .contentShape(Rectangle())
                .modifier(TouchClosesKeyboard())
            }
            .modifier(TouchClosesKeyboard(alone: false))
            .screen()
            .modifier(TopFade(on: fade, height: Self.fadeHeight))
            .defaultScrollAnchor(.bottom, for: .initialOffset)
            .defaultScrollAnchor(.bottom, for: .sizeChanges)
            .defaultScrollAnchor(.bottom, for: .alignment)
            .scrollDismissesKeyboard(.immediately)
            .onScrollPhaseChange { _, now in
                if now == .interacting { touched = true }
                idle = now == .idle
            }
            .onScrollGeometryChange(for: [CGFloat].self) { g in
                // Its height, the room it has under the bars, and how far it stands from its end: a change in any may have moved it.
                let fromEnd = g.contentSize.height - g.visibleRect.maxY
                return [g.contentSize.height, g.containerSize.height, g.contentInsets.bottom, fromEnd].map { $0.rounded() }
            } action: { _, now in
                settle(proxy)
                stand(fromEnd: now[3], room: now[1])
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
                if nearBottom {
                    withAnimation(.fade) { proxy.scrollTo("bottom", anchor: .bottom) }
                } else {
                    withAnimation(.fade) { fresh = true }
                }
            }
            .modifier(RevealScroll(proxy: proxy, id: reveal, done: revealed))
            .overlay(alignment: .top) { header(proxy).padding(.top, 8) }
            .overlay(alignment: .bottom) {
                if let jump {
                    Button {
                        withAnimation(.move) { proxy.scrollTo(jump.id, anchor: .center) }
                    } label: {
                        HStack(spacing: 8) {
                            RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.onAccent).frame(width: 9, height: 9)
                            Text(jump.title).font(.scaled(size: 16, weight: .semibold)).lineLimit(1)
                            Image(systemName: "arrow.down").font(.scaled(size: 14, weight: .semibold)).accessibilityHidden(true)
                        }
                        .foregroundStyle(Theme.onAccent)
                        .padding(.horizontal, 16)
                        .frame(height: 40)
                        .background(Capsule().fill(Theme.accent))
                    }
                    .buttonStyle(.plain)
                    .padding(.bottom, 12)
                    .transition(.opacity.combined(with: .scale(scale: 0.95)))
                    .accessibilityIdentifier("jump-to-question")
                } else if fresh {
                    Button {
                        toBottom(proxy)
                        fresh = false
                    } label: {
                        ActivityCapsule(text: "New activity", spinning: false, icon: "arrow.down")
                    }
                    .buttonStyle(.plain)
                    .padding(.bottom, 12)
                    .transition(.opacity.combined(with: .scale(scale: 0.95)))
                    .accessibilityIdentifier("new-activity")
                } else if far {
                    Button {
                        toBottom(proxy)
                    } label: {
                        Image(systemName: "arrow.down")
                            .font(.scaled(size: Theme.mac ? 13 : 17, weight: .semibold))
                            .foregroundStyle(Theme.text)
                            .frame(width: Theme.mac ? 30 : 44, height: Theme.mac ? 30 : 44)
                            .contentShape(Circle())
                            .glassEffect(Theme.glassOverContent.interactive(), in: .circle)
                    }
                    .buttonStyle(.plain)
                    .padding(.bottom, 12)
                    .transition(.opacity.combined(with: .scale(scale: 0.8)))
                    .accessibilityLabel("Scroll to Bottom")
                    .accessibilityIdentifier("scroll-to-bottom")
                }
            }
        }
    }
}

extension FeedScroll {
    static var fadeHeight: CGFloat { 24 }

    /// A feed opens on its end. The scroll view's own anchor does that for a stack whose heights it knows; a lazy
    /// stack's are guesses that change as it draws, so while the feed opens each change moves it to its end again.
    private func settle(_ proxy: ScrollViewProxy) {
        let since = Int(Date().timeIntervalSince(opened) * 1000)
        guard FeedLaying.settle(touched: touched, revealing: reveal != nil, sinceOpenMs: since, done: settled) else { return }
        settled += 1
        proxy.scrollTo("bottom", anchor: .bottom)
    }

    /// Where the feed stands, read from the numbers that settle it. An observer of its own for each answer missed
    /// the move to the end when a long chat opened, and the arrow stayed up over a feed at its end.
    private func stand(fromEnd: CGFloat, room: CGFloat) {
        let near = FeedLaying.near(fromEnd: fromEnd)
        if near != nearBottom { nearBottom = near }
        if near, fresh { fresh = false }
        let away = FeedLaying.far(fromEnd: fromEnd, room: room)
        if away != far { withAnimation(.fade) { far = away } }
    }

    /// One tap all the way down. The feed lays its rows out lazily, so the animated jump aims at an estimated end and
    /// can stop short; once it lands, the rows near the end are real and a second, instant jump finishes on them.
    func toBottom(_ proxy: ScrollViewProxy) {
        // A glide from a flick keeps its own motion over an animated jump: an instant one stops it, and a second one
        // on the next turn lands on the real rows.
        guard idle else {
            proxy.scrollTo("bottom", anchor: .bottom)
            Task { @MainActor in proxy.scrollTo("bottom", anchor: .bottom) }
            return
        }
        withAnimation(.move) {
            proxy.scrollTo("bottom", anchor: .bottom)
        } completion: {
            proxy.scrollTo("bottom", anchor: .bottom)
        }
    }
}

/// Content fading out under a bottom bar. It starts 12 above the bar's area, under the last item at rest, and is solid by the bar's top edge.
struct BottomFade: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        content.overlay {
            if on {
                GeometryReader { g in
                    let h = g.safeAreaInsets.bottom + 12
                    VStack(spacing: 0) {
                        Spacer(minLength: 0)
                        LinearGradient(
                            stops: [.init(color: Theme.bg.opacity(0), location: 0), .init(color: Theme.bg, location: min(1, 20 / h))],
                            startPoint: .top, endPoint: .bottom
                        )
                        .frame(height: h)
                    }
                    .ignoresSafeArea(edges: .bottom)
                }
                .allowsHitTesting(false)
                .accessibilityHidden(true)
            }
        }
    }
}

/// Content fading out over its top edge, for a feed pinned under something that isn't a bar.
private struct TopFade: ViewModifier {
    let on: Bool
    let height: CGFloat

    func body(content: Content) -> some View {
        if on {
            content.mask {
                VStack(spacing: 0) {
                    LinearGradient(colors: [.clear, Theme.mask], startPoint: .top, endPoint: .bottom).frame(height: height)
                    Theme.mask.ignoresSafeArea(edges: [.horizontal, .bottom])
                }
            }
        } else {
            content
        }
    }
}

extension FeedScroll where Top == EmptyView {
    init(
        last: String, jump: (id: String, title: String)? = nil, reveal: String? = nil, revealed: @escaping (String) -> Void = { _ in },
        @ViewBuilder content: () -> Content
    ) {
        self.last = last
        self.jump = jump
        self.reveal = reveal
        self.revealed = revealed
        self.content = content()
        header = { _ in EmptyView() }
    }
}
