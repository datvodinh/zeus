import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

@MainActor
@Observable
final class StepPictures {
    static let shared = StepPictures()
    private(set) var images: [String: PlatformImage] = [:]
    private(set) var gone: Set<String> = []

    static func key(_ thread: String, _ index: Int32) -> String { "\(thread)#\(index)" }

    func load(_ url: URL, key: String) async {
        guard images[key] == nil, !gone.contains(key), let (data, response) = try? await URLSession.shared.data(from: url) else { return }
        guard (response as? HTTPURLResponse)?.statusCode == 200, let image = await PlatformImage.ready(data, most: 1600) else {
            gone.insert(key)
            return
        }
        if images.count >= 40 { images.removeAll() }
        images[key] = image
    }
}

struct StepPicture: View {
    @Environment(Client.self) private var client
    let thread: String
    let step: StepRowVm

    var body: some View {
        let key = StepPictures.key(thread, step.index)
        let pictures = StepPictures.shared
        Group {
            if let image = pictures.images[key] {
                Image(platform: image)
                    .resizable()
                    .scaledToFit()
                    .pictured()
                    .accessibilityLabel(step.label)
                    .accessibilityIdentifier("step-picture")
            } else if !pictures.gone.contains(key) {
                Theme.well.aspectRatio(16 / 10, contentMode: .fit).pictured()
            }
        }
        .task(id: key) { await pictures.load(client.stepPicture(thread, index: step.index), key: key) }
    }
}
