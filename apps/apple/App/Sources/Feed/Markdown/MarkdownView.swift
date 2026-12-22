import DesignSystem
import SwiftUI

/// A message's Markdown in blocks (design system 58 and 66): headings, lists, tasks, code, quotes, tables and rules,
/// 14 between blocks, 8 between list items and 22 above a heading. A block of code names its language and has Copy.
/// With a project, the threads, pull requests and commits a line names are drawn as tags, as in plain prose.
struct MarkdownView: View {
    let text: String
    var project: String?
    /// The body size: the one size of chat text.
    var size: CGFloat = Theme.chatSize

    var body: some View {
        MarkdownStack(blocks: MarkdownBlocks.parse(text), project: project, size: size)
    }
}

struct MarkdownStack: View {
    let blocks: [MarkdownBlock]
    let project: String?
    let size: CGFloat
    /// Where a doc's pictures are: its own files, nil for an address it may not show.
    var pictures: ((String) -> URL?)?
    @Environment(\.proseInk) private var ink
    @Environment(\.voice) private var voice

    private var gap: CGFloat { Theme.mac ? 4 : Theme.chatLeading }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { n, b in
                block(b).padding(.top, n > 0 && b.isHeading ? 8 : 0)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder
    private func block(_ b: MarkdownBlock) -> some View {
        switch b {
        case .heading(let level, let t):
            words(t)
                .font(.prose(headSize(level), weight: .semibold, voice: voice))
                .foregroundStyle(Theme.text)
                .accessibilityAddTraits(.isHeader)
        case .para(let t):
            words(t).font(.prose(size, voice: voice)).lineSpacing(gap).foregroundStyle(ink)
        case .list(let items):
            list(items)
        case .code(let lang, let t):
            code(lang, t)
        case .quote(let inner):
            AnyView(Self(blocks: inner, project: project, size: size, pictures: pictures))
                .opacity(0.72)
                .padding(.leading, 15)
                .overlay(alignment: .leading) {
                    RoundedRectangle(cornerRadius: 1.5, style: .continuous).fill(Theme.text4).frame(width: 3)
                }
                .accessibilityIdentifier("markdown-quote")
        case .table(let head, let align, let rows):
            MarkdownTable(head: head, align: align, rows: rows, size: size)
        case .rule:
            Rectangle().fill(Theme.sep).frame(height: 1).padding(.vertical, 4)
        case .image(let alt, let src):
            if let url = pictures?(src) {
                MarkdownPicture(url: url, alt: alt)
            } else {
                words(alt.isEmpty ? src : alt).font(.scaled(size: size)).foregroundStyle(Theme.text2)
            }
        }
    }

    /// Headings step down from a little over the body size; from the third level they are the body size in semibold.
    private func headSize(_ level: Int) -> CGFloat {
        switch level {
        case 1: size + (Theme.mac ? 4 : 5)
        case 2: size + 2
        default: size
        }
    }

    @ViewBuilder
    private func words(_ t: String) -> some View {
        Group {
            if let project {
                NamedText(text: t, project: project, size: size)
            } else {
                InlineMarkdown.text(t, size: size).textRenderer(TagRenderer())
            }
        }
        .tint(Theme.text)
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private func list(_ items: [MarkdownBlock.Item]) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            ForEach(Array(items.enumerated()), id: \.offset) { _, item in
                HStack(alignment: .firstTextBaseline, spacing: Theme.mac ? 6 : 8) {
                    marker(item)
                    words(item.text)
                        .font(.prose(size, voice: voice))
                        .lineSpacing(gap)
                        .foregroundStyle(item.check == true ? Theme.text2 : ink)
                }
                .padding(.leading, CGFloat(item.level) * (Theme.mac ? 16 : 22))
            }
        }
        .accessibilityIdentifier("markdown-list")
    }

    @ViewBuilder
    private func marker(_ item: MarkdownBlock.Item) -> some View {
        if let done = item.check {
            Image(systemName: done ? "checkmark.square.fill" : "square")
                .font(.scaled(size: size - 3, weight: .medium))
                .foregroundStyle(done ? Theme.text : Theme.text3)
                .accessibilityLabel(done ? "Done" : "Not done")
        } else {
            Text(item.marker)
                .font(.prose(size, voice: voice))
                .monospacedDigit()
                .foregroundStyle(Theme.text2)
                .frame(minWidth: Theme.mac ? 12 : 16, alignment: .trailing)
        }
    }

    /// Code keeps its own lines: a long one scrolls sideways inside the block instead of wrapping.
    private func code(_ lang: String, _ t: String) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                Text(lang).font(.small(13, weight: .medium)).foregroundStyle(Theme.text3).lineLimit(1)
                Spacer(minLength: 8)
                CopyButton(text: t)
            }
            ScrollView(.horizontal, showsIndicators: false) {
                Text(t.isEmpty ? " " : t)
                    .font(Theme.F.code)
                    .lineSpacing(2)
                    .foregroundStyle(Theme.text)
                    .textSelection(.enabled)
                    .fixedSize(horizontal: true, vertical: true)
            }
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.code))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("markdown-code")
    }
}

/// A doc's picture at its own width up to the column's, rounded like a code block; its words until it loads, or if
/// it cannot.
struct MarkdownPicture: View {
    let url: URL
    let alt: String

    var body: some View {
        AsyncImage(url: url) { phase in
            if let image = phase.image {
                image.resizable().scaledToFit()
                    .clipShape(RoundedRectangle(cornerRadius: 12, style: .continuous))
            } else {
                Text(alt.isEmpty ? " " : alt)
                    .font(.scaled(size: 15))
                    .foregroundStyle(Theme.text3)
                    .frame(maxWidth: .infinity, minHeight: 120)
                    .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.code))
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement()
        .accessibilityLabel(alt.isEmpty ? "Picture" : alt)
        .accessibilityAddTraits(.isImage)
        .accessibilityIdentifier("markdown-image")
    }
}

/// A table: a semibold header row, a hairline between rows, columns as wide as their words up to a cap. A table
/// wider than the message scrolls sideways inside its block.
struct MarkdownTable: View {
    let head: [String]
    let align: [MarkdownBlock.Align]
    let rows: [[String]]
    let size: CGFloat

    private var cap: CGFloat { Theme.mac ? 280 : 240 }

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            Grid(alignment: .topLeading, horizontalSpacing: Theme.mac ? 16 : 20, verticalSpacing: 0) {
                GridRow {
                    ForEach(Array(head.enumerated()), id: \.offset) { n, c in cell(c, n, head: true) }
                }
                ForEach(Array(rows.enumerated()), id: \.offset) { _, row in
                    Rectangle().fill(Theme.sep).frame(height: 1).gridCellUnsizedAxes(.horizontal)
                    GridRow {
                        ForEach(Array(row.enumerated()), id: \.offset) { n, c in cell(c, n, head: false) }
                    }
                }
            }
            .padding(.horizontal, Theme.mac ? 10 : 14)
            .padding(.vertical, 2)
        }
        .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.code))
        .accessibilityIdentifier("markdown-table")
    }

    @ViewBuilder
    private func cell(_ s: String, _ n: Int, head: Bool) -> some View {
        let side = n < align.count ? align[n] : .leading
        let text = InlineMarkdown.text(s, size: size - 3)
            .monospacedDigit()
            .font(.scaled(size: size - 3, weight: head ? .semibold : .regular))
            .foregroundStyle(Theme.text)
            .tint(Theme.text)
            .textRenderer(TagRenderer())
            .multilineTextAlignment(side == .center ? .center : side == .trailing ? .trailing : .leading)
        Group {
            // About half the type size a letter: a cell that would pass the cap wraps at it, a short one keeps its line.
            if CGFloat(s.count) * (size - 3) * 0.5 > cap {
                text.frame(width: cap, alignment: side == .trailing ? .trailing : .leading).fixedSize(horizontal: false, vertical: true)
            } else {
                text.fixedSize()
            }
        }
        .padding(.vertical, Theme.mac ? 7 : 10)
        .gridColumnAlignment(side == .center ? .center : side == .trailing ? .trailing : .leading)
    }
}
