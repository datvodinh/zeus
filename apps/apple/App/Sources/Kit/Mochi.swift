import AVFoundation
import SwiftUI
#if os(iOS)
import UIKit
#else
import AppKit
#endif

/// Mochi's moods, one per moment with feeling. Each has a poster `mochi-<state>.png` and, once the animated assets
/// land, a looping `mochi-<state>.mov` (HEVC with alpha) beside it in the bundle.
enum MochiState: String {
    case hello, idle, working, offline, error, ask
}

/// Mochi at one size: the loop when its movie is bundled and motion is allowed, otherwise the poster. A soft contact
/// shadow sits under the feet, and a change of state cross-fades.
struct Mochi: View {
    let state: MochiState
    var size: CGFloat = 200
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        ZStack {
            Ellipse()
                .fill(Color.black.opacity(0.45))
                .frame(width: size * 0.56, height: size * 0.07)
                .blur(radius: 8)
                .offset(y: size * 0.375)
            MochiFace(state: state, motion: !reduceMotion && !ProcessInfo.processInfo.isLowPowerModeEnabled)
                .id(state)
                .transition(.opacity)
        }
        .frame(width: size, height: size)
        .animation(.easeInOut(duration: 0.25), value: state)
        .accessibilityHidden(true)
    }
}

private struct MochiFace: View {
    let state: MochiState
    let motion: Bool
    @State private var ready = false

    var body: some View {
        let movie = motion ? Bundle.main.url(forResource: "mochi-\(state.rawValue)", withExtension: "mov") : nil
        ZStack {
            if let poster = MochiPoster.image(state) {
                poster.resizable().interpolation(.high).scaledToFit()
                    .opacity(movie == nil || !ready ? 1 : 0)
            }
            #if os(iOS)
            if let movie {
                MochiLoop(url: movie, ready: $ready)
            }
            #endif
        }
    }
}

@MainActor
private enum MochiPoster {
    private static var cache: [MochiState: Image] = [:]

    static func image(_ state: MochiState) -> Image? {
        if let hit = cache[state] { return hit }
        guard let url = Bundle.main.url(forResource: "mochi-\(state.rawValue)", withExtension: "png") else { return nil }
        #if os(iOS)
        guard let ui = UIImage(contentsOfFile: url.path) else { return nil }
        let img = Image(uiImage: ui)
        #else
        guard let ns = NSImage(contentsOf: url) else { return nil }
        let img = Image(nsImage: ns)
        #endif
        cache[state] = img
        return img
    }
}

#if os(iOS)
/// One muted looping player on a clear layer; it plays while on screen and the app is active.
private struct MochiLoop: UIViewRepresentable {
    let url: URL
    @Binding var ready: Bool
    @Environment(\.scenePhase) private var phase

    func makeUIView(context: Context) -> LoopView {
        let v = LoopView(url: url)
        v.onReady = { ready = true }
        return v
    }

    func updateUIView(_ v: LoopView, context: Context) {
        phase == .active ? v.player.play() : v.player.pause()
    }

    static func dismantleUIView(_ v: LoopView, coordinator: ()) {
        v.player.pause()
    }

    final class LoopView: UIView {
        override static var layerClass: AnyClass { AVPlayerLayer.self }
        let player = AVQueuePlayer()
        var onReady: (() -> Void)?
        private var looper: AVPlayerLooper?
        private var watch: NSKeyValueObservation?

        init(url: URL) {
            super.init(frame: .zero)
            backgroundColor = .clear
            isOpaque = false
            player.isMuted = true
            player.preventsDisplaySleepDuringVideoPlayback = false
            looper = AVPlayerLooper(player: player, templateItem: AVPlayerItem(url: url))
            let layer = self.layer as! AVPlayerLayer
            layer.player = player
            layer.videoGravity = .resizeAspect
            layer.pixelBufferAttributes = [kCVPixelBufferPixelFormatTypeKey as String: kCVPixelFormatType_32BGRA]
            watch = layer.observe(\.isReadyForDisplay, options: [.new]) { [weak self] l, _ in
                guard l.isReadyForDisplay else { return }
                Task { @MainActor in self?.onReady?() }
            }
        }

        required init?(coder: NSCoder) { nil }

        override func didMoveToWindow() {
            super.didMoveToWindow()
            window == nil ? player.pause() : player.play()
        }
    }
}
#endif
