import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct DesktopPicture: View {
    @Environment(Client.self) private var client
    let d: DesktopVm
    var thumb = false
    var shut = false
    @State private var image: PlatformImage?

    private var on: Bool { d.state == "ready" && !shut }

    var body: some View {
        Rectangle()
            .fill(Theme.alwaysBg)
            .overlay {
                if on, let image {
                    Image(platform: image)
                        .resizable()
                        .aspectRatio(contentMode: thumb ? .fill : .fit)
                        .allowsHitTesting(false)
                        .accessibilityLabel("Screen")
                        .accessibilityIdentifier(thumb ? "desktop-thumb" : "live-frame")
                } else if !thumb {
                    rest.foregroundStyle(Theme.onPicture)
                }
            }
            .clipped()
            .task(id: on ? "\(d.id) \(d.run)" : "") { if on { await watch() } }
    }

    @ViewBuilder private var rest: some View {
        if shut || d.state == "off" {
            Image(systemName: shut ? "lock" : "display").font(.system(size: 32, weight: .medium)).accessibilityHidden(true)
        } else {
            Text("Starting the screen").words(.sub).accessibilityIdentifier("desktop-wait")
        }
    }

    private func watch() async {
        let own = thumb || d.run.isEmpty
        if let last = own ? client.lastDesktopFrame(d.id) : client.lastFrame(d.run) { show(last) }
        for await frame in own ? client.desktopFrames(d.id, thumb: thumb) : client.screenFrames(d.run) { show(frame) }
    }

    private func show(_ frame: ScreenFrame) { image = PlatformImage(data: frame.jpeg) ?? image }
}
