import AppRules
import DesignSystem
import Observation
import SwiftUI

/// Which folded words are open. Kept outside the rows: a row that scrolls away and back is the size it was left at.
@MainActor
@Observable
final class BriefFolds {
    static let shared = BriefFolds()
    private(set) var open: Set<String> = []

    func toggle(_ id: String) {
        if open.contains(id) { open.remove(id) } else { open.insert(id) }
    }
}

/// Long words in a gray bubble (design system 67 and 68): the coordinator's brief and a note it sends later show six
/// lines, a message sent on to a thread two, fading out, with Show more under them; Show less folds them again.
/// Words that fit, or run a line or two over, are whole with no button.
struct BriefText: View {
    let id: String
    let text: String
    let project: String
    var lines = BriefFold.briefLines
    /// The button's name for the UI tests.
    var more = "brief-more"
    @State private var whole = CGFloat.zero

    private var fade: CGFloat { lines > 3 ? 36 : 20 }
    private var cap: CGFloat { (CGFloat(lines) * 80 / 3).grown }
    private var folds: Bool {
        whole == 0 ? BriefFold.likely(text, lines: lines) : BriefFold.folds(whole: whole, cap: cap)
    }

    var body: some View {
        let open = BriefFolds.shared.open.contains(id)
        let cut = folds && !open
        VStack(alignment: .leading, spacing: 4) {
            ProseText(text: text, project: project, hug: true)
                .fixedSize(horizontal: false, vertical: true)
                .onGeometryChange(for: CGFloat.self) {
                    $0.size.height
                } action: {
                    whole = $0
                }
                .frame(height: cut ? cap : nil, alignment: .top)
                .clipped()
                // A clip alone leaves the words cut away taking touches over the button and the rows under it.
                .contentShape(Rectangle())
                .mask {
                    VStack(spacing: 0) {
                        Theme.mask
                        LinearGradient(colors: [Theme.mask, cut ? .clear : Theme.mask], startPoint: .top, endPoint: .bottom)
                            .frame(height: fade)
                    }
                }
            if folds {
                Button {
                    withAnimation(.settle) { BriefFolds.shared.toggle(id) }
                } label: {
                    Text(open ? "Show less" : "Show more")
                        .font(.scaled(size: Theme.mac ? 13 : 15, weight: .medium))
                        .foregroundStyle(Theme.text2)
                        .frame(minHeight: 28)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier(more)
            }
        }
    }
}
