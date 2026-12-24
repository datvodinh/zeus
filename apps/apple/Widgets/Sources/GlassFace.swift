import Components
import Mochi
import SwiftUI
import WidgetKit

struct GlassFace: View {
    @Environment(\.colorScheme) private var scheme
    let look: String
    let mood: String
    let size: CGFloat

    var body: some View {
        if let drawn {
            Image(decorative: drawn, scale: 3)
                .widgetAccentedRenderingMode(.fullColor)
                .frame(width: size, height: size)
        }
    }

    private var drawn: CGImage? {
        let face = Face(look.isEmpty ? nil : Look(id: "", avatar: look), mood: Mood(rawValue: mood) ?? .ready, size: size)
        let renderer = ImageRenderer(content: face.environment(\.stillGlass, true).environment(\.displayScale, 3).environment(\.colorScheme, scheme))
        renderer.scale = 3
        return renderer.cgImage
    }
}
