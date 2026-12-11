#if os(macOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// The live screen in its own window (mac-spec, The live screen): the thread's name as the title, the screen, and a
    /// bottom row with the current step, the x/y count and the picture in picture button. It only watches. Dark in both
    /// modes, as Full Screen is (design system, Always dark).
    struct MacScreenWindow: View {
        @Environment(Client.self) private var client
        @Environment(\.openWindow) private var openWindow
        @Environment(\.dismissWindow) private var dismissWindow
        let id: String

        var body: some View {
            let tv = client.thread(id)
            VStack(spacing: 0) {
                MacScreenFace(tv: tv)
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))
                    .padding(.horizontal, 11)
                HStack(spacing: 11) {
                    MacScreenStep(tv: tv, size: 15)
                    Button {
                        openWindow(id: MacScenes.pip, value: id)
                        dismissWindow(id: MacScenes.screen, value: id)
                    } label: {
                        Image(systemName: "pip.enter").font(.mac(size: 15, weight: .medium)).foregroundStyle(Theme.text)
                            .frame(width: 32, height: 32)
                            .background(Circle().fill(Theme.overlay(0.1)))
                            .contentShape(Circle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel("Picture in Picture")
                    .accessibilityIdentifier("screen-pip")
                }
                .padding(.leading, 20)
                .padding(.trailing, 13)
                .frame(height: 54)
            }
            .frame(minWidth: 480, minHeight: 360)
            .background(Theme.bg.ignoresSafeArea())
            .alwaysDark()
            .navigationTitle(tv.thread?.title ?? "")
            .region("screen-window")
            .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
        }
    }

    /// Picture in picture (mac-spec, The live screen): the screen window made small. A 306 tile, the screen and one
    /// caption row, floating over every app. Drag it and it settles in the nearest corner of the display; a double
    /// click brings the full window back, and the pointer over it fades in two glass circles: close and full size.
    struct MacPipTile: View {
        @Environment(Client.self) private var client
        @Environment(\.openWindow) private var openWindow
        @Environment(\.dismissWindow) private var dismissWindow
        let id: String
        @State private var hover = false

        var body: some View {
            let tv = client.thread(id)
            VStack(spacing: 0) {
                MacScreenFace(tv: tv).frame(height: 191)
                    .overlay(alignment: .top) {
                        HStack {
                            control("xmark", "Close", "pip-close") { dismissWindow(id: MacScenes.pip, value: id) }
                            Spacer()
                            control("arrow.up.left.and.arrow.down.right", "Open Screen", "pip-open", expand)
                        }
                        .padding(8)
                        .opacity(hover ? 1 : 0)
                    }
                MacScreenStep(tv: tv, size: 14, strong: true)
                    .padding(.horizontal, 13)
                    .frame(height: 40)
                    .background(Theme.bg2)
            }
            .frame(width: 306)
            .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            .contentShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            .onTapGesture(count: 2, perform: expand)
            .onHover { over in withAnimation(.easeOut(duration: 0.15)) { hover = over } }
            .contextMenu {
                Button("Open Screen", systemImage: "arrow.up.left.and.arrow.down.right", action: expand)
                Button("Close", systemImage: "xmark") { dismissWindow(id: MacScenes.pip, value: id) }
            }
            .region("pip")
            .background(MacCornerSettle())
            .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
        }

        private func expand() {
            openWindow(id: MacScenes.screen, value: id)
            dismissWindow(id: MacScenes.pip, value: id)
        }

        private func control(_ symbol: String, _ label: String, _ id: String, _ action: @escaping () -> Void) -> some View {
            Button(action: action) {
                Image(systemName: symbol).font(.mac(size: 12, weight: .semibold)).foregroundStyle(Theme.onPicture)
                    .frame(width: 30, height: 30)
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
            .glassEffect(.clear.interactive(), in: .circle)
            .accessibilityLabel(label)
            .accessibilityIdentifier(id)
        }
    }

    /// The thread's screen, its terminal when it has no screen, or the shimmer before the first frame.
    private struct MacScreenFace: View {
        let tv: ThreadView

        var body: some View {
            let term = Feed.lastTerminal(tv)
            let over = ["failed", "done", "review_ready"].contains(tv.thread?.state ?? "")
            ZStack {
                Theme.bg2
                if let sc = tv.screen {
                    ScreenView(run: sc.run, on: sc.live, driving: sc.driving == "you", radius: 0)
                } else if !term.caption.isEmpty {
                    TerminalFace(caption: "", lines: term.lines, radius: 0)
                } else {
                    PictureShimmer()
                }
            }
            .opacity(over ? 0.45 : 1)
        }
    }

    /// What the agent does now, and where it is in its plan.
    private struct MacScreenStep: View {
        let tv: ThreadView
        let size: CGFloat
        var strong = false

        var body: some View {
            let now = tv.plan.firstIndex(where: PlanCard.isNow)
            HStack(spacing: 7) {
                if tv.thread?.inTurn == true { PulseDot() }
                Text(ScreenStrip.doing(tv, terminal: Feed.lastTerminal(tv).caption))
                    .font(.mac(size: size, weight: strong ? .semibold : .regular))
                    .foregroundStyle(strong ? Theme.text : Theme.text2)
                    .lineLimit(1)
                Spacer(minLength: 8)
                if let now {
                    Text(verbatim: "\(now + 1)/\(tv.plan.count)").font(Theme.mono(13)).foregroundStyle(Theme.text3)
                }
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("screen-step")
        }
    }

    /// Opens the screen window for a thread when the live frame asks for full size, in place of the iPhone's cover.
    struct MacScreenOpener: ViewModifier {
        @Environment(\.openWindow) private var openWindow
        @Binding var isPresented: Bool
        let thread: String

        func body(content: Content) -> some View {
            content.onChange(of: isPresented) { _, on in
                guard on else { return }
                isPresented = false
                if !thread.isEmpty { openWindow(id: MacScenes.screen, value: thread) }
            }
        }
    }
#endif
