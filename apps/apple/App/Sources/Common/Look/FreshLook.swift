import AppRules
import ClientKit
import Components

extension Look {
    static func fresh(among projects: [Project], start: Int = .random(in: 0..<1_000_000)) -> Look {
        let looks = projects.map(\.look)
        return Look(
            hat: Fewest.pick(autoHats, had: looks.map(\.hat), start: start),
            color: Fewest.pick(colors.map(\.key), had: looks.map(\.color), start: start >> 5),
            item: Fewest.pick(items.map(\.key), had: looks.map(\.item), start: start >> 9))
    }
}
