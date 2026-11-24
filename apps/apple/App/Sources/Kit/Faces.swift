import ClientKit
import CoreFFI
import LiveKit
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
    var onInput: ((ScreenInputEvent) -> Void)?
    @State private var frame: ScreenFrame?
    @State private var image: PlatformImage?

    var body: some View {
        let video = on ? LiveScreens.shared.tracks[run] : nil
        ZStack(alignment: .topLeading) {
            Rectangle().fill(Theme.surface2)
            if let video {
                LiveVideo(track: video)
                    .saturation(frozen ? 0.4 : 1)
            } else if let image {
                Image(platform: image)
                    .resizable()
                    .aspectRatio(contentMode: .fit)
                    .saturation(frozen ? 0.4 : 1)
            }
            if liveBadge, image != nil || video != nil {
                HStack(spacing: 5) {
                    Circle().fill(driving ? Color.white : Theme.danger).frame(width: 6, height: 6)
                    Text(driving ? "YOU" : "LIVE").font(.caption2.weight(.bold))
                }
                .padding(.horizontal, 8)
                .padding(.vertical, 4)
                .background(Capsule().fill(.black.opacity(0.55)))
                .padding(8)
            }
            if !caption.isEmpty {
                VStack {
                    Spacer()
                    Text(caption)
                        .font(.caption)
                        .lineLimit(1)
                        .padding(.horizontal, 10)
                        .padding(.vertical, 5)
                        .background(Capsule().fill(.black.opacity(0.55)))
                        .padding(8)
                }
                .frame(maxWidth: .infinity)
            }
        }
        .aspectRatio(aspect(video), contentMode: .fit)
        .clipShape(RoundedRectangle(cornerRadius: Theme.radius))
        .overlay {
            if let onInput {
                ScreenInputLayer(size: pixels(on ? LiveScreens.shared.tracks[run] : nil), send: onInput)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("live-screen")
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
        .accessibilityIdentifier("screen-input")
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

/// A code thread's face: its last command and output lines.
struct TerminalFace: View {
    let caption: String
    let lines: [String]
    var busy = false
    var small = false

    var body: some View {
        ZStack(alignment: .topTrailing) {
            VStack(alignment: .leading, spacing: 2) {
                ForEach(Array(lines.enumerated()), id: \.offset) { _, l in
                    Text(l)
                        .font(.system(size: small ? 8 : 10, design: .monospaced))
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                }
                Spacer(minLength: 0)
                if !small, !caption.isEmpty {
                    Text(caption).font(.caption).foregroundStyle(Theme.text2).lineLimit(1)
                }
            }
            .padding(small ? 6 : 10)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            if busy {
                ProgressView().controlSize(.small).padding(8).accessibilityIdentifier("face-spin")
            }
        }
        .background(RoundedRectangle(cornerRadius: small ? 10 : Theme.radius).fill(Theme.surface2))
        .aspectRatio(16 / 10, contentMode: .fit)
        .accessibilityIdentifier("terminal-face")
    }
}

/// A thread's face: its screen (live during a turn, its last frame between turns), a code thread's last terminal
/// output, otherwise a state mark.
struct ThreadFace: View {
    @Environment(Client.self) private var client
    let thread: ThreadVm
    var live = true

    var body: some View {
        let tv = client.thread(thread.id)
        Group {
            if thread.state == "paused" {
                mark("pause.fill")
            } else if let sc = tv.screen {
                ScreenView(run: sc.run, on: live && sc.live, liveBadge: thread.inTurn && sc.live, frozen: !thread.active)
            } else {
                let term = Feed.lastTerminal(tv)
                if !term.caption.isEmpty, thread.state != "done" {
                    TerminalFace(caption: term.caption, lines: term.lines, busy: thread.inTurn, small: true)
                } else if thread.state == "working" {
                    if thread.inTurn { ProgressView() } else { Color.clear }
                } else if thread.state == "needs_you" || thread.state == "failed" {
                    mark("exclamationmark.triangle.fill")
                } else {
                    mark("checkmark")
                }
            }
        }
        .task(id: thread.id) { await client.watching([Streams.thread(thread.id)]) }
    }

    private func mark(_ s: String) -> some View {
        Image(systemName: s).font(.title2).foregroundStyle(Theme.text2).frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

/// The card for a thread in grids and inspectors.
struct ThreadCard: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Button {
                nav.open(.thread(thread.id))
            } label: {
                VStack(alignment: .leading, spacing: 6) {
                    ThreadFace(thread: thread)
                        .frame(maxWidth: .infinity)
                        .aspectRatio(16 / 10, contentMode: .fit)
                        .background(RoundedRectangle(cornerRadius: 10).fill(Theme.surface2))
                        .clipShape(RoundedRectangle(cornerRadius: 10))
                    Text(thread.title).font(.subheadline.weight(.semibold)).lineLimit(1)
                    Text(thread.stateLine).font(.caption).foregroundStyle(Theme.text2).lineLimit(1)
                }
                .padding(8)
                .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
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

    var body: some View {
        if thread.state == "needs_you", !thread.signIn.isEmpty {
            Chip(title: "Open Sign In", primary: true) { nav.open(.approval(thread.signIn)) }
                .accessibilityIdentifier("open-sign-in")
        }
    }
}
