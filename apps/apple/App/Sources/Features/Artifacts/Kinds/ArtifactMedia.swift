import AVKit
import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// One picture, video or sound of a media artifact, from the version's own files, with its caption under it.
struct ArtifactMediaItem: View {
    @Environment(Client.self) private var client
    let item: MediaItemVm
    let a: ArtifactVm

    private var name: String { item.caption.isEmpty ? item.label : item.caption }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if let url = ArtifactWords.raw(client.base, a.project, a.name, version: a.version, path: item.file) {
                switch item.media {
                case "video": ArtifactVideo(url: url)
                case "sound": ArtifactSound(url: url, title: name)
                default: picture(url)
                }
            }
            if !item.caption.isEmpty {
                Text(item.caption).font(.scaled(size: 15)).foregroundStyle(Theme.text2).padding(.horizontal, 4)
            }
        }
    }

    private func picture(_ url: URL) -> some View {
        AsyncImage(url: url) { phase in
            if let image = phase.image {
                image.resizable().scaledToFit()
            } else {
                Color.clear.frame(height: 200)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: 560)
        .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.bg))
        .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
        .accessibilityElement()
        .accessibilityLabel(name)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("media-item")
    }

    /// The file's address with the session's cookie, which a player sends only when it is handed it.
    static func asset(_ url: URL) -> AVURLAsset {
        AVURLAsset(url: url, options: [AVURLAssetHTTPCookiesKey: HTTPCookieStorage.shared.cookies(for: url) ?? []])
    }
}

/// A video with the system's controls; it stops when it leaves the screen.
private struct ArtifactVideo: View {
    let url: URL
    @State private var player: AVPlayer?

    var body: some View {
        VideoPlayer(player: player)
            .aspectRatio(16 / 9, contentMode: .fit)
            .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            .task(id: url) { player = AVPlayer(playerItem: AVPlayerItem(asset: ArtifactMediaItem.asset(url))) }
            .onDisappear { player?.pause() }
            .accessibilityIdentifier("media-video")
    }
}

/// A sound: play and pause, and what it is.
private struct ArtifactSound: View {
    let url: URL
    let title: String
    @State private var player: AVPlayer?
    @State private var playing = false

    var body: some View {
        HStack(spacing: 12) {
            Button {
                if player == nil { player = AVPlayer(playerItem: AVPlayerItem(asset: ArtifactMediaItem.asset(url))) }
                if playing { player?.pause() } else { player?.play() }
                playing.toggle()
            } label: {
                Image(systemName: playing ? "pause.fill" : "play.fill")
                    .font(.scaled(size: 17, weight: .semibold))
                    .foregroundStyle(Theme.onAccent)
                    .frame(width: 44, height: 44)
                    .background(Circle().fill(Theme.accent))
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(playing ? "Pause" : "Play")
            .accessibilityIdentifier("media-sound")
            Text(title).font(.scaled(size: 16, weight: .medium)).foregroundStyle(Theme.text).lineLimit(2)
            Spacer(minLength: 0)
        }
        .padding(8)
        .background(Capsule().fill(Theme.bg))
        .onReceive(NotificationCenter.default.publisher(for: AVPlayerItem.didPlayToEndTimeNotification)) { n in
            guard let item = n.object as? AVPlayerItem, item === player?.currentItem else { return }
            item.seek(to: .zero, completionHandler: nil)
            playing = false
        }
        .onDisappear {
            player?.pause()
            playing = false
        }
    }
}
