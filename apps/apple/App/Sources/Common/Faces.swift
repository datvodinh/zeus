import ClientKit
import CoreFFI
import LiveKit
import DesignSystem
import SwiftUI

#if os(iOS)
typealias PlatformImage = UIImage
extension Image {
    init(platform: PlatformImage) { self.init(uiImage: platform) }
}
#else
typealias PlatformImage = NSImage
extension Image {
    init(platform: PlatformImage) { self.init(nsImage: platform) }
}
#endif

/// A run's screen: LiveKit video when the broker has it, else the frames it sends; the last picture stays when the
/// screen stops.
struct ScreenView: View {
    @Environment(Client.self) private var client
    let run: String
    var on = true
    var liveBadge = false
    var caption = ""
    var driving = false
    var frozen = false
    var radius: CGFloat = Theme.R.screen
    var captionInset: CGFloat = 0
    /// Fills its frame (the screen strip's picture); a portrait screen stays letterboxed on the matte.
    var fill = false
    var onInput: ((ScreenInputEvent) -> Void)?
    @State private var frame: ScreenFrame?
    @State private var image: PlatformImage?

    var body: some View {
        let video = on ? LiveScreens.shared.tracks[run] : nil
        ZStack {
            Rectangle().fill(Theme.bg2)
            if let video {
                LiveVideo(track: video)
                    .saturation(frozen ? 0 : 1)
                    .brightness(frozen ? -0.3 : 0)
            } else if let image {
                Image(platform: image)
                    .resizable()
                    .aspectRatio(contentMode: .fit)
                    .saturation(frozen ? 0 : 1)
                    .brightness(frozen ? -0.3 : 0)
                    .accessibilityIdentifier("live-frame")
            }
        }
        .overlay(alignment: .topTrailing) {
            if liveBadge, image != nil || video != nil {
                ScreenTag(text: driving ? "YOU" : "LIVE", dot: true).padding(8)
            }
        }
        .overlay(alignment: .bottomLeading) {
            if !caption.isEmpty { ScreenTag(text: caption).padding(8).padding(.trailing, captionInset) }
        }
        .aspectRatio(aspect(video), contentMode: fill && aspect(video) >= 1 ? .fill : .fit)
        .clipShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
        .overlay {
            if driving {
                RoundedRectangle(cornerRadius: radius, style: .continuous).strokeBorder(Color.white, lineWidth: 2.5)
            }
        }
        .overlay {
            if let onInput {
                ScreenInputLayer(size: pixels(on ? LiveScreens.shared.tracks[run] : nil), send: onInput)
            }
        }
        .region("live-screen")
        .task(id: on ? run : "") {
            if let last = client.lastFrame(run) { show(last) }
            guard on else { return }
            for await f in client.screenFrames(run) { show(f) }
        }
    }

    private func pixels(_ video: VideoTrack?) -> CGSize {
        if let d = video?.dimensions, d.height > 0 { return CGSize(width: Int(d.width), height: Int(d.height)) }
        return CGSize(width: frame?.width ?? 1280, height: frame?.height ?? 800)
    }

    private func aspect(_ video: VideoTrack?) -> CGFloat {
        let p = pixels(video)
        return p.width / max(p.height, 1)
    }

    private func show(_ f: ScreenFrame) {
        frame = f
        if let i = PlatformImage(data: f.jpeg) { image = i }
    }
}

struct ScreenInputEvent {
    var action: String
    var x: Int = 0
    var y: Int = 0
    var text = ""
    var dy = 0
    var toX = 0
    var toY = 0
    var button = ""
    var mods: [String] = []
}

/// Taps, drags and typing on a screen you drive, in the screen's own pixels.
struct ScreenInputLayer: View {
    let size: CGSize
    let send: (ScreenInputEvent) -> Void
    @State private var typed = ""
    @FocusState private var typing: Bool

    var body: some View {
        GeometryReader { g in
            Color.clear
                .contentShape(Rectangle())
                .gesture(
                    SpatialTapGesture().onEnded { e in
                        let p = map(e.location, g.size)
                        send(ScreenInputEvent(action: "click", x: p.x, y: p.y))
                        typing = true
                    }
                )
                .simultaneousGesture(
                    DragGesture(minimumDistance: 12).onEnded { e in
                        let p = map(e.startLocation, g.size)
                        send(ScreenInputEvent(action: "scroll", x: p.x, y: p.y, dy: Int(-e.translation.height)))
                    }
                )
            TextField("", text: $typed)
                .focused($typing)
                .opacity(0.01)
                .frame(width: 1, height: 1)
                .onChange(of: typed) { _, v in
                    guard !v.isEmpty else { return }
                    send(ScreenInputEvent(action: "type", text: v))
                    typed = ""
                }
                .onSubmit { send(ScreenInputEvent(action: "key", text: "Return")) }
                .accessibilityIdentifier("screen-keys")
        }
        .region("screen-input")
    }

    private func map(_ p: CGPoint, _ view: CGSize) -> (x: Int, y: Int) {
        let scale = min(view.width / size.width, view.height / size.height)
        let w = size.width * scale
        let h = size.height * scale
        let ox = (view.width - w) / 2
        let oy = (view.height - h) / 2
        return (Int(((p.x - ox) / scale).rounded()), Int(((p.y - oy) / scale).rounded()))
    }
}

/// A code thread's face: its last command and output lines on a dark terminal.
struct TerminalFace: View {
    let caption: String
    let lines: [String]
    var busy = false
    var small = false
    var radius: CGFloat?
    var captionInset: CGFloat = 0

    var body: some View {
        ZStack(alignment: .topTrailing) {
            VStack(alignment: .leading, spacing: small ? 2 : 3) {
                ForEach(Array(lines.enumerated()), id: \.offset) { i, l in
                    Text(l)
                        .font(.scaled(size: small ? 7 : 10, design: .monospaced))
                        .foregroundStyle(i == 0 ? Theme.text : Theme.text2)
                        .lineLimit(1)
                }
                Spacer(minLength: 0)
            }
            .padding(small ? 6 : 12)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            .background(RoundedRectangle(cornerRadius: small ? 4 : 6).fill(Color(red: 0x2c / 255, green: 0x2c / 255, blue: 0x30 / 255)))
            .padding(.horizontal, small ? 5 : 12)
            .padding(.top, small ? 6 : 12)
            .padding(.bottom, small ? 4 : 10)
            if busy {
                ProgressView().controlSize(.small).padding(10).accessibilityIdentifier("face-spin")
            }
        }
        .background(Theme.bg2)
        .overlay(alignment: .bottomLeading) {
            if !small, !caption.isEmpty { ScreenTag(text: caption).padding(8).padding(.trailing, captionInset) }
        }
        .aspectRatio(16 / 10, contentMode: .fit)
        .clipShape(RoundedRectangle(cornerRadius: radius ?? (small ? Theme.R.face : Theme.R.screen), style: .continuous))
        .region("terminal-face")
    }
}

/// A thread's face: its screen (live during a turn, its last frame between turns), a code thread's last terminal
/// output, otherwise a state mark.
struct ThreadFace: View {
    @Environment(Client.self) private var client
    let thread: ThreadVm
    var live = true
    var radius: CGFloat = Theme.R.face

    var body: some View {
        let tv = client.thread(thread.id)
        Group {
            if thread.state == "paused" {
                mark("pause.fill")
            } else if let sc = tv.screen {
                ScreenView(run: sc.run, on: live && sc.live, liveBadge: thread.inTurn && sc.live, frozen: !thread.active, radius: radius)
            } else {
                let term = Feed.lastTerminal(tv)
                if !term.caption.isEmpty, thread.state != "done" {
                    TerminalFace(caption: term.caption, lines: term.lines, busy: thread.inTurn, small: true)
                } else if thread.state == "working" {
                    if thread.inTurn { ProgressView().controlSize(.small).frame(maxWidth: .infinity, maxHeight: .infinity) } else { Color.clear }
                } else if thread.state == "needs_you" || thread.state == "failed" {
                    mark("exclamationmark")
                } else {
                    mark("checkmark")
                }
            }
        }
        .task(id: thread.id) { await client.watching([Streams.thread(thread.id)]) }
    }

    private func mark(_ s: String) -> some View {
        Image(systemName: s)
            .font(.scaled(size: 22, weight: .medium))
            .foregroundStyle(Theme.text2)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

/// The card for a thread in grids and inspectors: its face, title and state, on a gray card.
struct ThreadCard: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm

    var body: some View {
        let inv = thread.state == "needs_you"
        VStack(alignment: .leading, spacing: 8) {
            Button {
                nav.open(.thread(thread.id))
            } label: {
                VStack(alignment: .leading, spacing: 2) {
                    ThreadFace(thread: thread, radius: Theme.mac ? 13 : 17)
                        .frame(maxWidth: .infinity)
                        .aspectRatio(16 / 10, contentMode: .fit)
                        .background(RoundedRectangle(cornerRadius: Theme.mac ? 13 : 17, style: .continuous).fill(inv ? Color.black : Theme.bg3))
                        .clipShape(RoundedRectangle(cornerRadius: Theme.mac ? 13 : 17, style: .continuous))
                        .padding(.bottom, 8)
                    Text(thread.title)
                        .font(Theme.F.cardTitle)
                        .lineLimit(1)
                        .padding(.horizontal, 6)
                    StatusLine(thread: thread, inverted: inv)
                        .padding(.horizontal, 6)
                }
                .foregroundStyle(inv ? Color.black : Theme.text)
                .padding(.horizontal, 8)
                .padding(.top, 8)
                .padding(.bottom, 12)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(RoundedRectangle(cornerRadius: Theme.mac ? 20 : 24, style: .continuous).fill(inv ? Color.white : Theme.card))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("thread-card")
            if thread.state == "needs_you", !thread.signIn.isEmpty {
                OpenSignIn(thread: thread)
            }
        }
    }
}

struct OpenSignIn: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm
    @State private var open = false

    var body: some View {
        if thread.state == "needs_you", !thread.signIn.isEmpty {
            if let h = SignIn.shared(thread.signIn) {
                Chip(title: "Sign In", primary: true) { open = true }
                    .accessibilityIdentifier("open-sign-in")
                    .sheet(isPresented: $open) { SignInSheet(harness: h) }
            } else {
                Chip(title: "Open Sign In", primary: true) { nav.open(.approval(thread.signIn)) }
                    .accessibilityIdentifier("open-sign-in")
            }
        }
    }
}
