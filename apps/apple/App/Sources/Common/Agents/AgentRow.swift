import AppRules
import DesignSystem
import SwiftUI

struct AgentRow<Right: View>: View {
    let harness: String
    var line = ""
    var signIn = false
    var action: (() -> Void)?
    @ViewBuilder var right: Right

    private static var mark: CGFloat { Kit.pick(28, pad: 26, mac: 22) }
    private static var gap: CGFloat { Kit.pick(15, pad: 13, mac: 12) }

    var body: some View {
        Group {
            if let action {
                Button(action: action) { row }.buttonStyle(.row)
            } else {
                row
            }
        }
        .lineInset(Kit.now.rowSide + Self.mark + Self.gap)
    }

    private var row: some View {
        HStack(spacing: Self.gap) {
            AgentMark(harness: harness).frame(width: Self.mark)
            VStack(alignment: .leading, spacing: 0) {
                Text(Fmt.harness(harness)).words(.strong).foregroundStyle(Theme.text)
                if !line.isEmpty { Text(line).words(.sub).monospacedDigit().foregroundStyle(Theme.text2) }
            }
            .lineLimit(1)
            .frame(maxWidth: .infinity, alignment: .leading)
            if signIn { ActWords("Sign In") } else { right }
        }
        .row(min: Kit.pick(72, pad: 56, mac: 44))
    }
}

extension AgentRow where Right == EmptyView {
    init(harness: String, line: String = "", signIn: Bool = false, action: (() -> Void)? = nil) {
        self.init(harness: harness, line: line, signIn: signIn, action: action) { EmptyView() }
    }
}

struct ActWords: View {
    @Environment(\.ground) private var ground
    private let words: String

    init(_ words: String) {
        self.words = words
    }

    var body: some View {
        Text(words)
            .font(.role(.sub, Kit.pointer ? .medium : .semibold))
            .foregroundStyle(Theme.text)
            .lineLimit(1)
            .fixedSize()
            .padding(.horizontal, Kit.pick(16, pad: 16, mac: 12))
            .frame(height: Kit.now.smallButton.grown)
            .background(ground.button, in: .capsule)
    }
}
