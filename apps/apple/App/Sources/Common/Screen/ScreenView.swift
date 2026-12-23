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
    var input: ((ScreenInputEvent) -> Void)?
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
        .overlay { if let input { ScreenInputLayer(size: pixels, send: input) } }
        .region("live-screen")
        .task(id: on ? run : "") {
            if let last = client.lastFrame(run) { show(last) }
            guard on else { return }
            for await f in client.screenFrames(run) { show(f) }
        }
    }

    private var pixels: CGSize { CGSize(width: frame?.width ?? 1280, height: frame?.height ?? 800) }

    private func show(_ f: ScreenFrame) {
        frame = f
        image = PlatformImage(data: f.jpeg) ?? image
    }
}
