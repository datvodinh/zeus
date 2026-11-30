import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The daily brief in a project chat (design system 53): its name and time, then one line per item with the state
/// glyph the rest of the app uses. A chat holds one brief at a time; a new one takes its place.
struct BriefCard: View {
    let name: String
    let ts: Int64
    let items: [StepVm]

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                Text(name).font(.scaled(size: 16, weight: .semibold)).foregroundStyle(Theme.text2)
                Text(verbatim: Fmt.clock(ts)).font(Theme.mono(16)).foregroundStyle(Theme.text3)
            }
            ForEach(Array(items.enumerated()), id: \.offset) { _, it in
                let needs = it.state == "now"
                HStack(alignment: .firstTextBaseline, spacing: 12) {
                    MarkGlyph(mark: mark(it.state))
                        .opacity(it.state == "todo" ? 0.35 : 1)
                        .foregroundStyle(Theme.text2)
                        .alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + 6 }
                    Text(it.text)
                        .font(.scaled(size: 19))
                        .foregroundStyle(needs ? Theme.text : Theme.text2)
                        .fixedSize(horizontal: false, vertical: true)
                }
            }
        }
        .padding(.top, 6)
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("brief")
    }

    /// The broker's item states: "now" needs you, "done" finished, "todo" is under way or just so you know.
    private func mark(_ state: String) -> Mark {
        switch state {
        case "now": return .needsYou
        case "done": return .done
        case "working": return .running
        case "failed": return .failed
        default: return .offline
        }
    }
}
