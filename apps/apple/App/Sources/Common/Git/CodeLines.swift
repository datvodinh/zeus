import AppRules
import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var lineRoom: CGFloat = 0
}

struct LineScroll<Content: View>: View {
    @ViewBuilder let content: Content
    @State private var width: CGFloat = 0

    var body: some View {
        ScrollView(.horizontal) {
            VStack(alignment: .leading, spacing: 0) { content }
                .fixedSize(horizontal: true, vertical: false)
                .frame(minWidth: width, alignment: .leading)
                .environment(\.lineRoom, width)
        }
        .scrollIndicators(.hidden)
        .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            width = $0
        }
    }
}

struct CodeLines: View {
    let lines: [PatchLine]
    var plain = false

    var body: some View {
        let gutter = CodeLine.gutter(plain ? [] : lines)
        LineScroll {
            ForEach(Array(lines.enumerated()), id: \.offset) { n, line in
                if line.kind == .hunk {
                    HunkLine(words: line.text, inset: plain ? 14 : gutter, first: n == 0)
                } else {
                    CodeLine(line: line, plain: plain, gutter: gutter)
                }
            }
        }
    }
}

struct CodeLine: View {
    @Environment(\.lineRoom) private var room
    let line: PatchLine
    var plain = false
    let gutter: CGFloat
    var old = false
    var held = false

    static var high: CGFloat { CGFloat(Kit.pick(22, pad: 20, mac: 18)).grown }

    private static var size: CGFloat { TextScale.shared.font(Kit.pick(13, pad: 13, mac: 12)) }

    static func gutter(_ lines: [PatchLine]) -> CGFloat {
        let most = lines.reduce(Int32(0)) { max($0, $1.old, $1.new) }
        return max(CGFloat(Kit.pick(38, pad: 36, mac: 34)).grown, 18 + size * 0.6 * CGFloat(String(most).count))
    }

    var body: some View {
        let size = Self.size
        let number = line.number(old: old)
        HStack(spacing: 0) {
            if plain {
                Color.clear.frame(width: 14, height: 1)
            } else {
                Text(verbatim: number > 0 ? "\(number)" : "")
                    .foregroundStyle(held ? Theme.text : Theme.text3)
                    .padding(.trailing, 10)
                    .frame(width: gutter, alignment: .trailing)
                    .accessibilityHidden(true)
            }
            Text(verbatim: line.text.isEmpty ? " " : line.text)
                .strikethrough(line.kind == .del, color: Theme.text3)
                .foregroundStyle(line.kind == .del ? Theme.text3 : Theme.text)
                .padding(.trailing, 18)
        }
        .font(Theme.code(size))
        .tracking(size * -0.02)
        .lineLimit(1)
        .frame(maxWidth: .infinity, minHeight: Self.high, maxHeight: Self.high, alignment: .leading)
        .background(alignment: .leading) { (held ? Theme.lens : line.kind == .add ? Theme.fill : .clear).frame(minWidth: room) }
        .overlay(alignment: .leading) { if held { Theme.text.frame(width: 3) } }
    }
}

struct HunkLine: View {
    let words: String
    let inset: CGFloat
    let first: Bool

    static func high(_ words: String, first: Bool) -> CGFloat {
        words.isEmpty ? first ? 0 : 10 : 10 + Role.small.line
    }

    var body: some View {
        Text(verbatim: words)
            .font(.role(.small))
            .foregroundStyle(Theme.text3)
            .lineLimit(1)
            .padding(EdgeInsets(top: 7, leading: inset, bottom: 3, trailing: 14))
            .frame(height: Self.high(words, first: first), alignment: .leading)
            .clipped()
    }
}
