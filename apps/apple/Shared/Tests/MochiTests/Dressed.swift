@testable import Mochi

enum Dressed {
    private static let all = [("crown", "", false), ("propeller", "pencil", true), ("halo", "balloon", false), ("scarf", "mug", false)]

    static func shots(_ mood: Mood, pixels: Int = 178) -> [Shot] {
        all.map { hat, item, hand in
            Shot(
                look: HeadLook(hat: hat, color: "honey", item: item, mood: mood, hand: hand),
                paper: Paper(pixels: pixels, dots: 3, dark: true))
        }
    }
}
