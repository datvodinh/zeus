import SwiftUI

public struct ItemPicture: View {
    private static let places: [String: (zoom: CGFloat, x: CGFloat, y: CGFloat)] = [
        "mug": (1.3, 0.581, 0.678), "laptop": (1.02, 0.501, 0.631), "books": (1.16, 0.487, 0.718), "plant": (0.98, 0.495, 0.47),
        "bulb": (1.22, 0.5, 0.438), "pencil": (1.24, 0.523, 0.456), "brush": (1.24, 0.501, 0.474), "wrench": (1.16, 0.482, 0.48),
        "magnifier": (1.04, 0.431, 0.452), "camera": (1.12, 0.499, 0.625), "gamepad": (1.02, 0.523, 0.679), "duck": (1.16, 0.491, 0.589),
        "gift": (1.12, 0.504, 0.592), "balloon": (1.02, 0.5, 0.491)
    ]

    private let item: String
    private let size: CGFloat
    @Environment(\.colorScheme) private var scheme

    public init(_ item: String, size: CGFloat) {
        self.item = item
        self.size = size
    }

    public var body: some View {
        let place = Self.places[item] ?? (1.1, 0.5, 0.5)
        let side = size * place.zoom
        ZStack {
            if let image = Pictures.shared.picture("item/\(item)-\(scheme == .dark ? "dark" : "light")", small: true, atOnce: true, then: {}) {
                Image(decorative: image, scale: 1)
                    .resizable()
                    .interpolation(.high)
                    .frame(width: side, height: side)
                    .offset(x: (0.5 - place.x) * side, y: (0.5 - place.y) * side)
            }
        }
        .frame(width: size, height: size)
        .clipped()
    }
}
