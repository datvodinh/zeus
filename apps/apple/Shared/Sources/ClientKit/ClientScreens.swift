import CoreFFI
import Foundation
import Observation
import SwiftProtobuf
import Wire

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// Live screens: JPEG frames over the socket, and who watches which run or desktop.
extension Client {
    /// The last picture of a run, kept after its screen stops so a card shows its final frame.
    public func lastFrame(_ run: String) -> ScreenFrame? { lastFrames[run] }

    /// Frames of a run until the calling task is cancelled.
    public func screenFrames(_ run: String) -> AsyncStream<ScreenFrame> {
        watchFrames(Self.runKey(run), thumb: false, last: lastFrames[run])
    }

    /// A desktop's pictures until the calling task is cancelled: thumbnails for a tile, or the full view (JPEG frames;
    /// an agent's desktop also has video through `screenFrames` by its run).
    public func desktopFrames(_ desktop: String, thumb: Bool) -> AsyncStream<ScreenFrame> {
        watchFrames(desktop, thumb: thumb, last: lastDesktopFrames[desktop])
    }

    /// The last picture of a desktop, full or thumbnail.
    public func lastDesktopFrame(_ desktop: String) -> ScreenFrame? { lastDesktopFrames[desktop] }

    public static func runKey(_ run: String) -> String { "run:\(run)" }

    func watchFrames(_ key: String, thumb: Bool, last: ScreenFrame?) -> AsyncStream<ScreenFrame> {
        AsyncStream { cont in
            let id = UUID()
            frameWatchers[key, default: [:]][id] = FrameWatch(thumb: thumb, send: { cont.yield($0) })
            if let last { cont.yield(last) }
            syncWatch(key)
            cont.onTermination = { [weak self] _ in
                Task { @MainActor in self?.unwatch(key, id) }
            }
        }
    }

    /// 0 nothing, 1 thumbnails, 2 the full view.
    func wantedMode(_ key: String) -> Int {
        guard let ws = frameWatchers[key], !ws.isEmpty else { return 0 }
        return ws.values.contains { !$0.thumb } ? 2 : 1
    }

    /// Tells the broker what this app wants of a desktop now; asking for less waits a second, so a view that is
    /// rebuilt does not drop and rejoin the video.
    func syncWatch(_ key: String, frames: Bool = false) {
        let want = wantedMode(key)
        let sent = sentModes[key] ?? 0
        if want < sent {
            Task { [weak self] in
                try? await Task.sleep(for: .seconds(1))
                guard let self, self.wantedMode(key) < (self.sentModes[key] ?? 0) else { return }
                self.apply(key, self.wantedMode(key), frames: false)
            }
            return
        }
        if want == sent && !frames { return }
        apply(key, want, frames: frames)
    }

    func apply(_ key: String, _ mode: Int, frames: Bool) {
        let before = sentModes[key] ?? 0
        sentModes[key] = mode
        let run = key.hasPrefix("run:") ? String(key.dropFirst(4)) : ""
        if before == 2, mode < 2, !run.isEmpty { onScreenStop?(run) }
        var w = Protocol_V1_ScreenWatch()
        if run.isEmpty { w.desktop = key } else { w.run = run }
        w.on = mode > 0
        w.thumb = mode == 1
        w.frames = mode == 2 && (frames || run.isEmpty || onScreenLive == nil)
        Task {
            guard let r = try? await send(.screenWatch(w)) else { return }
            if case .screenLive(let live)? = r.result, mode == 2, wantedMode(key) == 2, let f = onScreenLive {
                f(run, live)
            }
        }
    }

    /// Whether anything still watches a run's screen.
    public func isWatching(_ run: String) -> Bool { wantedMode(Self.runKey(run)) == 2 }

    /// Asks for JPEG frames for a run whose video could not be shown.
    public func fallbackToFrames(_ run: String) {
        guard isWatching(run) else { return }
        syncWatch(Self.runKey(run), frames: true)
    }

    func unwatch(_ key: String, _ id: UUID) {
        frameWatchers[key]?[id] = nil
        if frameWatchers[key]?.isEmpty ?? false { frameWatchers[key] = nil }
        syncWatch(key)
    }
}
