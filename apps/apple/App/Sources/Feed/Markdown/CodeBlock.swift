import DesignSystem
import SwiftUI

private struct BlockGround: ViewModifier {
    @Environment(\.ground) private var ground
    @Environment(\.onCard) private var onCard

    func body(content: Content) -> some View {
        content
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(onCard ? Theme.well : ground.fill, in: Theme.rounded(Kit.now.radius.inner))
            .clipShape(Theme.rounded(Kit.now.radius.inner))
    }
}

struct Sideways<Content: View>: View {
    var side: CGFloat = 14
    @ViewBuilder let content: Content

    var body: some View {
        ViewThatFits(in: .horizontal) {
            content.padding(.horizontal, side)
            ScrollView(.horizontal) { content }
                .contentMargins(.horizontal, side, for: .scrollContent)
                .scrollIndicators(.hidden)
                .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
        }
    }
}

struct CodeBlock: View {
    @Environment(\.reading) private var given
    let lang: String
    let text: String

    var body: some View {
        let head: CGFloat = Kit.pick(28, pad: 28, mac: 24)
        let points = (given ?? .chat).points * 0.84
        let leading = points * (1.5 - 1.32)
        Sideways {
            Text(verbatim: text.isEmpty ? " " : text)
                .font(Theme.code(points))
                .tracking(points * -0.02)
                .lineSpacing(leading)
                .foregroundStyle(Theme.text)
                .textSelection(.enabled)
                .fixedSize()
                .padding(.vertical, leading / 2)
        }
        .padding(.top, 7 + head + 3)
        .padding(.bottom, 12)
        .frame(minWidth: 180, alignment: .leading)
        .modifier(BlockGround())
        .overlay(alignment: .top) {
            HStack(spacing: 12) {
                Text(lang).font(.role(.small, .semibold)).foregroundStyle(Theme.text3).lineLimit(1)
                Spacer(minLength: 0)
                CopyWord(text: text)
            }
            .frame(height: head)
            .padding(.leading, 14)
            .padding(.trailing, 8)
            .padding(.top, 7)
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("markdown-code")
    }
}

struct CopyWord: View {
    let text: String
    @State private var copied = false

    var body: some View {
        Button {
            Clipboard.copy(text)
            copied = true
        } label: {
            Text(copied ? "Copied" : "Copy")
                .font(.role(.small, .semibold))
                .foregroundStyle(Theme.text2)
                .padding(.horizontal, 6)
                .frame(maxHeight: .infinity)
                .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .modifier(CopiedFades(copied: $copied))
        .accessibilityIdentifier("copy")
    }
}

struct CopyIcon: View {
    let text: String
    @State private var copied = false

    var body: some View {
        RoundButton(copied ? "checkmark" : "square.on.square", label: copied ? "Copied" : "Copy", size: Kit.pick(32, pad: 32, mac: 26)) {
            Clipboard.copy(text)
            copied = true
        }
        .modifier(CopiedFades(copied: $copied))
        .accessibilityIdentifier("copy")
    }
}

struct CopiedFades: ViewModifier {
    @Binding var copied: Bool

    func body(content: Content) -> some View {
        content.task(id: copied) {
            guard copied else { return }
            try? await Task.sleep(for: .seconds(1.5))
            copied = false
        }
    }
}

struct TableBlock: View {
    @Environment(\.reading) private var given
    let head: [String]
    let align: [MarkdownBlock.Align]
    let rows: [[String]]

    var body: some View {
        Sideways {
            Grid(alignment: .topLeading, horizontalSpacing: 18, verticalSpacing: 0) {
                GridRow {
                    ForEach(Array(head.enumerated()), id: \.offset) { n, words in cell(words, n, .semibold) }
                }
                ForEach(Array(rows.enumerated()), id: \.offset) { _, row in
                    Hairline().gridCellUnsizedAxes(.horizontal)
                    GridRow {
                        ForEach(Array(row.enumerated()), id: \.offset) { n, words in cell(words, n, nil) }
                    }
                }
            }
        }
        .padding(.vertical, 3)
        .modifier(BlockGround())
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("markdown-table")
    }

    private func cell(_ words: String, _ n: Int, _ weight: Font.Weight?) -> some View {
        let side = n < align.count ? align[n] : .leading
        return AtMost(280) {
            InlineText(text: words, scale: 0.88)
                .monospacedDigit()
                .multilineTextAlignment(side == .center ? .center : side == .trailing ? .trailing : .leading)
                .reads(weight, scale: 0.88, line: 1.4)
        }
        .padding(.vertical, 7)
        .gridColumnAlignment(side == .center ? .center : side == .trailing ? .trailing : .leading)
    }
}
