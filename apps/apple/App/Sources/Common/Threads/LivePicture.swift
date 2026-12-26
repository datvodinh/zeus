import ClientKit
import DesignSystem
import SwiftUI

struct LivePicture<Without: View>: View {
    @Environment(Client.self) private var client
    let run: String
    let size: CGSize
    let radius: CGFloat
    var live = true
    @ViewBuilder let without: Without
    @State private var image: PlatformImage?
    @Environment(\.displayScale) private var scale

    var body: some View {
        Group {
            if let image {
                Image(platform: image)
                    .resizable()
                    .scaledToFill()
                    .frame(width: size.width, height: size.height)
                    .clipShape(Theme.rounded(radius))
                    .accessibilityLabel("Using an app")
            } else {
                without
            }
        }
        .task(id: "\(run) \(live)") {
            if let last = client.lastFrame(run) { await show(last) }
            guard live else { return }
            for await frame in client.screenFrames(run) { await show(frame) }
        }
    }

    private func show(_ frame: ScreenFrame) async { image = await PlatformImage.ready(frame.jpeg, most: size.width * scale * 1.2) ?? image }
}
