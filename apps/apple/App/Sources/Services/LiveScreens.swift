import ClientKit
import DesignSystem
import LiveKit
import Observation
import SwiftUI

/// Live screens as LiveKit video: joins a run's room when the broker hands out a token, and asks for JPEG frames
/// instead when no video arrives within ten seconds or the room drops.
@MainActor
@Observable
final class LiveScreens {
    static let shared = LiveScreens()

    private(set) var tracks: [String: VideoTrack] = [:]
    @ObservationIgnored private var rooms: [String: (room: Room, watch: RoomWatch, timer: Task<Void, Never>)] = [:]
    @ObservationIgnored private weak var client: Client?

    func attach(_ client: Client) {
        self.client = client
        client.onScreenLive = { [weak self] run, live in self?.join(run, live) }
        client.onScreenStop = { [weak self] run in self?.leave(run) }
    }

    func detach() {
        for run in Array(rooms.keys) { leave(run) }
        client = nil
    }

    private func join(_ run: String, _ live: Protocol_V1_ScreenLive) {
        leave(run)
        let watch = RoomWatch(
            video: { [weak self] track in Task { @MainActor in self?.show(run, track) } },
            dropped: { [weak self] in Task { @MainActor in self?.fallback(run) } }
        )
        let room = Room(delegate: watch, roomOptions: RoomOptions(adaptiveStream: false, dynacast: false))
        let timer = Task { @MainActor [weak self] in
            try? await Task.sleep(for: .seconds(10))
            guard !Task.isCancelled, let self, self.tracks[run] == nil, self.rooms[run]?.room === room else { return }
            self.fallback(run)
        }
        rooms[run] = (room, watch, timer)
        Task {
            do {
                try await room.connect(url: live.url, token: live.token)
            } catch {
                await MainActor.run { [weak self] in
                    if self?.rooms[run]?.room === room { self?.fallback(run) }
                }
            }
        }
    }

    private func show(_ run: String, _ track: VideoTrack) {
        guard let r = rooms[run] else { return }
        r.timer.cancel()
        tracks[run] = track
    }

    private func fallback(_ run: String) {
        guard rooms[run] != nil else { return }
        leave(run)
        client?.fallbackToFrames(run)
    }

    private func leave(_ run: String) {
        tracks[run] = nil
        guard let r = rooms.removeValue(forKey: run) else { return }
        r.timer.cancel()
        Task { await r.room.disconnect() }
    }
}

/// Room events for one live screen, handed back to the main actor.
final class RoomWatch: NSObject, RoomDelegate, @unchecked Sendable {
    private let video: @Sendable (VideoTrack) -> Void
    private let dropped: @Sendable () -> Void

    init(video: @escaping @Sendable (VideoTrack) -> Void, dropped: @escaping @Sendable () -> Void) {
        self.video = video
        self.dropped = dropped
    }

    func room(_ room: Room, participant: RemoteParticipant, didSubscribeTrack publication: RemoteTrackPublication) {
        if let track = publication.track as? VideoTrack { video(track) }
    }

    func room(_ room: Room, didDisconnectWithError error: LiveKitError?) {
        dropped()
    }
}

/// A run's live video, sized like its screen. The video is a UIKit view, which a button around it (the screen strip)
/// hides from the UI tests, so the name is on a marker.
struct LiveVideo: View {
    let track: VideoTrack

    var body: some View {
        SwiftUIVideoView(track, layoutMode: .fit)
            .region("live-video")
    }
}
