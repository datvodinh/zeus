import ClientKit
import DesignSystem
import SwiftUI

struct ScreenView: View {
    @Environment(Client.self) private var client
    let run: String
    var on = true
    var frozen = false
    var radius: CGFloat = 0
    var waits = ""
    @State private var frame: ScreenFrame?
    @State private var image: PlatformImage?

    var body: some View {
        ZStack {
            Rectangle().fill(Theme.bg2)
            if let image {
                Image(platform: image)
                    .resizable()
                    .scaledToFit()
                    .saturation(frozen ? 0 : 1)
                    .brightness(frozen ? -0.3 : 0)
                    .accessibilityLabel("Screen")
                    .accessibilityIdentifier("live-frame")
            } else if !waits.isEmpty {
                Text(waits).words(.sub).foregroundStyle(Theme.text3)
            }
        }
        .aspectRatio(pixels.width / max(pixels.height, 1), contentMode: .fit)
        .pictured(radius)
        .region("live-screen")
        .onAppear {
            guard image == nil, let last = client.lastFrame(run) else { return }
            frame = last
            image = PlatformImage(data: last.jpeg)
        }
        .task(id: on ? run : "") {
            guard on else { return }
            for await f in client.screenFrames(run) {
                guard let next = await PlatformImage.ready(f.jpeg) else { continue }
                frame = f
                image = next
            }
        }
    }

    private var pixels: CGSize { CGSize(width: frame?.width ?? 1280, height: frame?.height ?? 800) }
}
