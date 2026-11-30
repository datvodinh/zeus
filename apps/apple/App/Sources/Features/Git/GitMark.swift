import DesignSystem
import SwiftUI

/// A pull request's mark: its shape and color are the state, and nothing else in the app is in these colors (design
/// system 55). An unknown state is neutral.
struct GitMark: View {
    let state: String
    var size: CGFloat = 16

    var body: some View {
        Self.glyph(state)
            .font(.scaled(size: size * 0.875, weight: .semibold))
            .foregroundStyle(Self.color(state))
            .frame(width: size.grown, height: size.grown)
            .accessibilityLabel(Self.word(state))
            .accessibilityIdentifier("git-mark")
    }

    static func glyph(_ state: String) -> Image {
        switch state {
        case "merged": Image(systemName: "arrow.triangle.merge")
        case "closed": Image("git.closed")
        case "draft": Image("git.draft")
        default: Image(systemName: "arrow.triangle.pull")
        }
    }

    static func color(_ state: String) -> Color {
        switch state {
        case "open": Theme.gitOpen
        case "merged": Theme.gitMerged
        case "closed": Theme.gitClosed
        default: Theme.text2
        }
    }

    static func word(_ state: String) -> String {
        switch state {
        case "open": "Open"
        case "merged": "Merged"
        case "closed": "Closed"
        case "draft": "Draft"
        default: ""
        }
    }
}

enum GitWords {
    static func counts(_ additions: Int32, _ deletions: Int32) -> String { "+\(additions) \u{2212}\(deletions)" }

    static func files(_ n: Int32) -> String { n == 1 ? "1 file" : "\(n) files" }

    static func name(_ path: String) -> String { (path as NSString).lastPathComponent }

    static func folder(_ path: String) -> String { (path as NSString).deletingLastPathComponent }
}
