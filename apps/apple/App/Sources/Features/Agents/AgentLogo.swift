import CoreFFI
import DesignSystem
import SwiftUI

/// An agent's logo drawn plain, in the color of the words beside it (design system 04, Icons).
struct AgentLogo: View {
    let harness: String
    var size: CGFloat = 24

    static func asset(_ harness: String) -> String {
        switch harness {
        case "codex": "agent-openai"
        case "opencode": "agent-opencode"
        case "grok-build": "agent-grok"
        case "gemini-cli": "agent-gemini"
        default: "agent-claude"
        }
    }

    var body: some View {
        Image(Self.asset(harness))
            .renderingMode(.template)
            .resizable()
            .scaledToFit()
            .frame(width: size, height: size)
            .accessibilityHidden(true)
    }
}

/// How much of a subscription's window is used, as a still ring: the track, then the used part from the top. It
/// never turns, so it never reads as loading.
struct UsageRing<Center: View>: View {
    let used: Double
    var size: CGFloat = 28
    var line: CGFloat = 3
    @ViewBuilder var center: Center

    var body: some View {
        ZStack {
            Circle().stroke(Theme.fill, lineWidth: line)
            Circle()
                .trim(from: 0, to: min(1, max(0, used)))
                .stroke(Theme.text, style: StrokeStyle(lineWidth: line, lineCap: .round))
                .rotationEffect(.degrees(-90))
            center
        }
        .frame(width: size, height: size)
    }
}

/// The share of a window as whole percent: 0.42 is "42%".
func percent(_ used: Double) -> String { "\(Int((used * 100).rounded()))%" }

/// An agent's subscription windows, the five-hour session first.
func usageWindows(_ harness: String, _ us: [UsageVm]) -> (session: UsageVm?, week: UsageVm?) {
    let mine = us.filter { $0.login.hasPrefix("\(harness):subscription") }
    let week = mine.first { $0.window == "7d" || $0.window == "week" }
    let session = mine.first { $0.window != "7d" && $0.window != "week" }
    return (session, week)
}
