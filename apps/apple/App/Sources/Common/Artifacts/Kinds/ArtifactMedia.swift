import AVKit
import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ArtifactMediaItem: View {
    @Environment(Client.self) private var client
    let item: MediaItemVm
    let a: ArtifactVm
    var still = false

    private var name: String { item.caption.isEmpty ? item.label : item.caption }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if let url = ArtifactWords.raw(client.base, a.project, a.name, version: a.version, path: item.file) {
                switch item.media {
                case "video":
                    if still { VideoStill(url: url) } else { ArtifactVideo(url: url) }
                case "sound": ArtifactSound(url: url, title: name)
                default: picture(url)
                }
            }
            if !item.caption.isEmpty, item.media != "sound" {
                Text(item.caption).words(.sub).foregroundStyle(Theme.text2).padding(.horizontal, 4)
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
        .background(Theme.well)
        .pictured()
        .accessibilityElement()
        .accessibilityLabel(name)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("media-item")
    }

    static func asset(_ url: URL) -> AVURLAsset {
        AVURLAsset(url: url, options: [AVURLAssetHTTPCookiesKey: HTTPCookieStorage.shared.cookies(for: url) ?? []])
    }
}

private struct VideoStill: View {
    let url: URL
    @State private var image: CGImage?

    var body: some View {
        Color.clear
            .aspectRatio(16 / 9, contentMode: .fit)
            .overlay {
                if let image { Image(decorative: image, scale: 1).resizable().scaledToFit() } else { Theme.well }
            }
            .pictured()
            .task(id: url) {
                let maker = AVAssetImageGenerator(asset: ArtifactMediaItem.asset(url))
                maker.appliesPreferredTrackTransform = true
                image = try? await maker.image(at: .zero).image
            }
    }
}

private struct ArtifactVideo: View {
    let url: URL
    @State private var player: AVPlayer?

    var body: some View {
        VideoPlayer(player: player)
            .aspectRatio(16 / 9, contentMode: .fit)
            .pictured()
            .task(id: url) { player = AVPlayer(playerItem: AVPlayerItem(asset: ArtifactMediaItem.asset(url))) }
            .onDisappear { player?.pause() }
            .accessibilityIdentifier("media-video")
    }
}

private struct ArtifactSound: View {
    let url: URL
    let title: String
    @State private var player: AVPlayer?
    @State private var playing = false

    var body: some View {
        HStack(spacing: 14) {
            RoundButton(playing ? "pause.fill" : "play.fill", label: playing ? "Pause" : "Play", back: .main) {
                if player == nil { player = AVPlayer(playerItem: AVPlayerItem(asset: ArtifactMediaItem.asset(url))) }
                if playing { player?.pause() } else { player?.play() }
                playing.toggle()
            }
            .accessibilityIdentifier("media-sound")
            Text(title).words(.strong).foregroundStyle(Theme.text).lineLimit(2)
            Spacer(minLength: 0)
        }
        .padding(.leading, 10)
        .padding(.trailing, 18)
        .padding(.vertical, 10)
        .card()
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
