import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

enum Prose {
    static var anyLink: Regex<(Substring, Substring)> { /\[([^\]\n]*)\]\([^)\s]*\)/ }

    /// Links become their titles, for previews.
    static func plain(_ text: String) -> String {
        text.replacing(anyLink) { String($0.output.1) }
    }

    /// Whether a post could run past six lines on the narrowest phone at the largest text size (about twenty
    /// characters a line there): anything shorter never needs "More".
    static func mayPassSixLines(_ text: String) -> Bool {
        text.utf8.count > 80 || text.utf8.lazy.filter { $0 == 10 }.count >= 5
    }

    /// A title over 22 characters, cut in the middle.
    static func short(_ title: String) -> String {
        guard title.count > 22 else { return title }
        return "\(title.prefix(10))\u{2026}\(title.suffix(11))"
    }
}

/// Inline markdown, parsed once per text. A row parses its text every time it is drawn or scrolls back on screen,
/// and the parse is the slow part of that.
@MainActor
enum InlineMarkdown {
    private static var parsed: [String: AttributedString] = [:]

    static func parse(_ s: String) -> AttributedString {
        if let a = parsed[s] { return a }
        let a = (try? AttributedString(markdown: s, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(s)
        if parsed.count >= 512 { parsed.removeAll(keepingCapacity: true) }
        parsed[s] = a
        return a
    }
}

/// Coordinator prose (21/29) with each `[title](thread:<id>)` drawn as a thread tag (design system 10): a capsule on
/// the line, its glyph and fill from the thread's state now. The sentence wraps around a tag, never inside it.
struct ProseText: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let text: String
    let project: String
    var lineLimit: Int?

    private static var tag: Regex<(Substring, Substring, Substring)> { /\[([^\]\n]*)\]\(thread:([^)\s]+)\)/ }

    var body: some View {
        // Only prose with a thread tag follows the threads: the rest is not drawn again when one changes state.
        let states =
            text.contains("](thread:")
            ? Dictionary(client.threads(project).map { ($0.id, $0.state) }, uniquingKeysWith: { a, _ in a }) : [:]
        Self.build(text, states: states)
            .font(.scaled(size: Theme.mac ? 14 : 21))
            .lineSpacing(Theme.mac ? 4 : 6)
            .foregroundStyle(Theme.text)
            .tint(Theme.text)
            .lineLimit(lineLimit)
            .textRenderer(TagRenderer())
            #if os(macOS)
                .textSelection(.enabled)
            #endif
            .frame(maxWidth: .infinity, alignment: .leading)
            .environment(
                \.openURL,
                OpenURLAction { url in
                    guard url.scheme == "thread" else { return .systemAction }
                    nav.open(.thread(String(url.absoluteString.dropFirst("thread:".count))))
                    return .handled
                })
    }

    static func build(_ text: String, states: [String: String]) -> Text {
        var out = Text(verbatim: "")
        var rest = Substring(text)
        var n = 0
        while let m = rest.firstMatch(of: tag) {
            out = Text("\(out)\(markdown(String(rest[..<m.range.lowerBound])))")
            n += 1
            out = Text("\(out)\(chip(String(m.output.1), id: String(m.output.2), state: states[String(m.output.2)] ?? "", n: n))")
            rest = rest[m.range.upperBound...]
        }
        return Text("\(out)\(markdown(String(rest)))")
    }

    private static func markdown(_ s: String) -> Text {
        guard !s.isEmpty else { return Text(verbatim: "") }
        return Text(InlineMarkdown.parse(s))
    }

    /// One tag: a figure space, the 12 pt glyph, the title with no-break spaces, a figure space. Every piece carries
    /// the same `TagStyle`, so the renderer draws one capsule behind them.
    private static func chip(_ title: String, id: String, state: String, n: Int) -> Text {
        let kind = TagStyle.Kind(state)
        let style = TagStyle(n: n, kind: kind)
        let words = Prose.short(title).replacingOccurrences(of: " ", with: "\u{00A0}")
        var link = AttributedString("\u{202F}\(words)\u{2007}")
        link.link = URL(string: "thread:\(id)")
        let glyph: Text =
            switch kind {
            case .working: Text(Image(systemName: "circle.fill")).font(.system(size: 8)).foregroundStyle(Theme.text)
            case .needs: Text(Image(systemName: "square.fill")).font(.system(size: 9)).foregroundStyle(Theme.ink)
            case .done: Text(Image(systemName: "checkmark")).font(.system(size: 12, weight: .heavy)).foregroundStyle(Theme.text)
            case .failed: Text(Image(systemName: "xmark.circle.fill")).font(.system(size: 12)).foregroundStyle(Theme.danger)
            case .starting: Text(Image(systemName: "circle")).font(.system(size: 9, weight: .semibold)).foregroundStyle(Theme.text)
            }
        let lead = Text(verbatim: "\u{2007}").font(.scaled(size: 12)).customAttribute(style)
        let body = Text(link).font(.scaled(size: Theme.mac ? 12 : 17, weight: .semibold)).customAttribute(style)
        return Text("\(lead)\(glyph.baselineOffset(3).customAttribute(style))\(body)").baselineOffset(2)
    }
}

/// Marks the pieces of one thread tag for `TagRenderer`.
struct TagStyle: TextAttribute {
    enum Kind: Hashable {
        case working, needs, done, failed, starting

        init(_ state: String) {
            switch state {
            case "needs_you": self = .needs
            case "done", "review_ready": self = .done
            case "failed": self = .failed
            case "working": self = .working
            default: self = .starting
            }
        }
    }

    let n: Int
    let kind: Kind
}

/// Draws a 26 pt capsule behind each tag's pieces, then the text; a needs-you tag is white with ink words.
struct TagRenderer: TextRenderer {
    func draw(layout: Text.Layout, in ctx: inout GraphicsContext) {
        for line in layout {
            var boxes: [Int: (CGRect, TagStyle)] = [:]
            for run in line {
                guard let t = run[TagStyle.self] else { continue }
                let b = run.typographicBounds.rect
                boxes[t.n] = (boxes[t.n].map { $0.0.union(b) } ?? b, t)
            }
            for (_, box) in boxes {
                let (b, t) = box
                let r = CGRect(x: b.minX, y: b.midY - 13, width: b.width, height: 26)
                ctx.fill(Capsule().path(in: r), with: .color(t.kind == .needs ? Theme.needsYou : Theme.bg3))
            }
            for run in line {
                guard let t = run[TagStyle.self] else {
                    ctx.draw(run)
                    continue
                }
                var c = ctx
                switch t.kind {
                case .needs: c.addFilter(.colorMultiply(Theme.ink))
                case .done, .starting: c.opacity = 0.62
                default: break
                }
                c.draw(run)
            }
        }
    }
}
