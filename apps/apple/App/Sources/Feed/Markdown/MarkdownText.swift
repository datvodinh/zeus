import DesignSystem
import SwiftUI

struct MarkdownText: View {
    typealias Pictures = (String) -> URL?

    @Environment(\.hugs) private var hugs
    private let text: String
    private let pictures: Pictures?

    init(_ text: String, pictures: Pictures? = nil) {
        self.text = text
        self.pictures = pictures
    }

    var body: some View {
        let blocks = MarkdownBlocks.parse(text, images: pictures != nil)
        Group {
            if blocks.count == 1, case .para(let words) = blocks[0] {
                InlineText(text: words)
                    .selectable()
                    .fixedSize(horizontal: false, vertical: true)
                    .reads()
                    .frame(maxWidth: hugs ? nil : .infinity, alignment: .leading)
            } else {
                BlockStack(blocks: blocks, pictures: pictures)
            }
        }
        .modifier(PointedWords())
    }
}

extension View {
    /// The words of a message. On an iPhone and an iPad you copy them from its menu.
    @ViewBuilder func selectable() -> some View {
        #if os(macOS)
            modifier(Selects())
        #else
            self
        #endif
    }
}

struct BlockStack: View {
    @Environment(\.reading) private var given
    @Environment(\.hugs) private var hugs
    let blocks: [MarkdownBlock]
    var pictures: MarkdownText.Pictures?

    var body: some View {
        let points = (given ?? .chat).points
        Stacked(spacing: (points * 0.62).rounded(), hugs: hugs) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { n, block in
                BlockView(block: block, pictures: pictures)
                    .padding(.top, n > 0 && block.isHeading ? (points * 0.42).rounded() : 0)
            }
        }
    }
}

struct BlockView: View {
    @Environment(\.reading) private var given
    @Environment(\.ink) private var ink
    let block: MarkdownBlock
    var pictures: MarkdownText.Pictures?

    var body: some View {
        switch block {
        case .heading(let level, let text): heading(level, text)
        case .para(let text): words(text).reads()
        case .list(let items): list(items)
        case .code(let lang, let text): CodeBlock(lang: lang, text: text)
        case .quote(let inner): quote(inner)
        case .table(let head, let align, let rows): TableBlock(head: head, align: align, rows: rows)
        case .rule: Theme.sep.frame(height: 1).padding(.vertical, 4)
        case .image(let alt, let src):
            if let url = pictures?(src) { BlockPicture(url: url, alt: alt) } else { words(alt.isEmpty ? src : alt).reads() }
        }
    }

    private func heading(_ level: Int, _ text: String) -> some View {
        let reading = given ?? .chat
        let head = reading.heads.indices.contains(level - 1) ? reading.heads[level - 1] : nil
        let scale = head?.scale ?? 1
        return words(text, scale: scale)
            .reads(head?.weight ?? .semibold, scale: scale, line: head?.line)
            .environment(\.ink, reading.quiet ? Theme.text : ink)
            .accessibilityAddTraits(.isHeader)
    }

    private func words(_ text: String, scale: CGFloat = 1) -> some View {
        InlineText(text: text, scale: scale)
            .selectable()
            .fixedSize(horizontal: false, vertical: true)
            .frame(alignment: .leading)
    }

    private func list(_ items: [MarkdownBlock.Item]) -> some View {
        VStack(alignment: .leading, spacing: ((given ?? .chat).points * 0.36).rounded()) {
            ForEach(Array(items.enumerated()), id: \.offset) { _, item in
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    if let done = item.check {
                        TaskBox(done: done)
                    } else {
                        Text(item.marker)
                            .monospacedDigit()
                            .frame(minWidth: 14, alignment: .trailing)
                            .reads()
                            .environment(\.ink, Theme.text2)
                    }
                    words(item.text).reads().environment(\.ink, item.check == true ? Theme.text2 : ink)
                }
                .padding(.leading, CGFloat(item.level) * 18)
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("markdown-list")
    }

    private func quote(_ inner: [MarkdownBlock]) -> some View {
        AnyView(BlockStack(blocks: inner, pictures: pictures))
            .environment(\.ink, ink == Theme.onAccent ? ink.opacity(0.75) : Theme.text2)
            .padding(.leading, 13)
            .overlay(alignment: .leading) { Theme.off.frame(width: 3) }
            .accessibilityElement(children: .contain)
            .accessibilityIdentifier("markdown-quote")
    }
}

private struct TaskBox: View {
    @Environment(\.reading) private var given
    @Environment(\.ground) private var ground
    let done: Bool

    var body: some View {
        let points = (given ?? .chat).points
        let side = points * 0.86
        let shape = Theme.rounded(points * 0.28)
        ZStack {
            if done {
                shape.fill(Theme.text)
                Image(systemName: "checkmark").font(.system(size: side * 0.56, weight: .bold)).foregroundStyle(ground.back).accessibilityHidden(true)
            } else {
                shape.strokeBorder(Theme.text3, lineWidth: 1.5)
            }
        }
        .frame(width: side, height: side)
        .alignmentGuide(.firstTextBaseline) { $0[.bottom] - points * 0.1 }
        .accessibilityElement()
        .accessibilityLabel(done ? "Done" : "Not done")
    }
}

private struct BlockPicture: View {
    let url: URL
    let alt: String

    var body: some View {
        AsyncImage(url: url) { phase in
            if let image = phase.image {
                image.resizable().scaledToFit().pictured()
            } else {
                Theme.rounded(Kit.now.radius.inner).fill(Theme.well).frame(height: 160)
            }
        }
        .accessibilityElement()
        .accessibilityLabel(alt.isEmpty ? "Picture" : alt)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("markdown-image")
    }
}
