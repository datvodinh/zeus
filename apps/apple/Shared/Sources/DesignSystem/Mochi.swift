import AVFoundation
import SwiftUI

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

/// Mochi's moods, one per moment with feeling. Each has a poster `mochi-<state>.png` (the loop's first frame) and a
/// seamless 3 s loop `mochi-<state>.mov` (HEVC with alpha) in the bundle; hello also has its 1 s entrance `mochi-hello-in.mov`.
public enum MochiState: String, Sendable {
    case hello, idle, working, offline, error, ask
}

/// Mochi at one size: the loop when motion is allowed, otherwise the poster. The contact shadow is in the art. A change
/// of state cross-fades; `entrance` plays hello's pop-in once before its loop.
public struct Mochi: View {
    public let state: MochiState
    public var size: CGFloat = 200
    public var entrance = false

    public init(state: MochiState, size: CGFloat = 200, entrance: Bool = false) {
        self.state = state
        self.size = size
        self.entrance = entrance
    }
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    public var body: some View {
        MochiFace(state: state, entrance: entrance, motion: !reduceMotion && !ProcessInfo.processInfo.isLowPowerModeEnabled)
            .id(state)
            .transition(.opacity)
            .frame(width: size, height: size)
            .animation(.easeInOut(duration: 0.25), value: state)
            .accessibilityHidden(true)
    }
}

private struct MochiFace: View {
    let state: MochiState
    let entrance: Bool
    let motion: Bool
    @State private var ready = false

    var body: some View {
        let movie = motion ? Bundle.main.url(forResource: "mochi-\(state.rawValue)", withExtension: "mov") : nil
        let intro = movie != nil && entrance && state == .hello ? Bundle.main.url(forResource: "mochi-hello-in", withExtension: "mov") : nil
        ZStack {
            if let poster = MochiPoster.image(state) {
                poster.resizable().interpolation(.high).scaledToFit()
                    .opacity(movie == nil || (!ready && intro == nil) ? 1 : 0)
            }
            if let movie {
                MochiLoop(url: movie, intro: intro, ready: $ready)
            }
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
    /// One muted looping player on a clear layer; it plays while on screen and the app is active. An intro plays once
    /// first and ends on the loop's first frame.
    private struct MochiLoop: UIViewRepresentable {
        let url: URL
        var intro: URL?
        @Binding var ready: Bool
        @Environment(\.scenePhase) private var phase

        func makeUIView(context: Context) -> LoopView {
            let v = LoopView(url: url, intro: intro)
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

            init(url: URL, intro: URL?) {
                super.init(frame: .zero)
                backgroundColor = .clear
                isOpaque = false
                player.isMuted = true
                player.preventsDisplaySleepDuringVideoPlayback = false
                if let intro { player.insert(AVPlayerItem(url: intro), after: nil) }
                looper = AVPlayerLooper(
                    player: player, templateItem: AVPlayerItem(url: url), timeRange: .invalid,
                    existingItemsOrdering: .loopingItemsFollowExistingItems)
                // layerClass makes the layer an AVPlayerLayer.
                // swiftlint:disable:next force_cast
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

#if os(macOS)
    /// The Mac's player: the same loop on a layer-hosting view. It plays while its window is open, active or not.
    private struct MochiLoop: NSViewRepresentable {
        let url: URL
        var intro: URL?
        @Binding var ready: Bool

        func makeNSView(context: Context) -> LoopView {
            let v = LoopView(url: url, intro: intro)
            v.onReady = { ready = true }
            return v
        }

        func updateNSView(_ v: LoopView, context: Context) {}

        static func dismantleNSView(_ v: LoopView, coordinator: ()) {
            v.player.pause()
        }

        final class LoopView: NSView {
            let player = AVQueuePlayer()
            var onReady: (() -> Void)?
            private var looper: AVPlayerLooper?
            private var watch: NSKeyValueObservation?

            init(url: URL, intro: URL?) {
                super.init(frame: .zero)
                let video = AVPlayerLayer()
                layer = video
                wantsLayer = true
                player.isMuted = true
                player.preventsDisplaySleepDuringVideoPlayback = false
                if let intro { player.insert(AVPlayerItem(url: intro), after: nil) }
                looper = AVPlayerLooper(
                    player: player, templateItem: AVPlayerItem(url: url), timeRange: .invalid,
                    existingItemsOrdering: .loopingItemsFollowExistingItems)
                video.player = player
                video.videoGravity = .resizeAspect
                video.pixelBufferAttributes = [kCVPixelBufferPixelFormatTypeKey as String: kCVPixelFormatType_32BGRA]
                watch = video.observe(\.isReadyForDisplay, options: [.new]) { [weak self] l, _ in
                    guard l.isReadyForDisplay else { return }
                    Task { @MainActor in self?.onReady?() }
                }
            }

            required init?(coder: NSCoder) { nil }

            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                window == nil ? player.pause() : player.play()
            }
        }
    }
#endif
