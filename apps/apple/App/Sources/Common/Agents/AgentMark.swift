import DesignSystem
import SwiftUI

struct AgentMark: View {
    private static let assets = [
        "claude-code": "agent-claude", "codex": "agent-openai", "opencode": "agent-opencode", "grok-build": "agent-grok", "gemini-cli": "agent-gemini"
    ]

    let harness: String
    var size: CGFloat = Kit.pick(26, pad: 24, mac: 20)

    var body: some View {
        Group {
            if let asset = Self.assets[harness] {
                Image(asset).renderingMode(.template).resizable().scaledToFit()
            } else {
                Image(systemName: harness == "computer-use" ? "cursorarrow" : "terminal").font(.system(size: size * 0.82, weight: .medium))
            }
        }
        .foregroundStyle(Theme.text)
        .frame(width: size, height: size)
        .accessibilityHidden(true)
    }
}
