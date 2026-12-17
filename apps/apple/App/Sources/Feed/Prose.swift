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

    /// A title over 80 characters, cut at its end. Anything shorter is whole: a tag wraps like the words around it.
    static func short(_ title: String) -> String {
        guard title.count > 80 else { return title }
        return "\(title.prefix(79))\u{2026}"
    }
}

/// Inline markdown, parsed once per text. A row parses its text every time it is drawn or scrolls back on screen,
/// and the parse is the slow part of that.
@MainActor
enum InlineMarkdown {
    private static var parsed: [String: AttributedString] = [:]

    /// `size` is the size of the words around: code in a line is Geist Mono three points under it (two on the Mac),
    /// so a wide mono letter stands as tall as the words beside it and no taller. Draw the result through
    /// `InlineMarkdown.text`, which puts the chip behind each stretch of code.
    static func parse(_ s: String, size: CGFloat = Theme.chatSize) -> AttributedString {
        let code = size - (Theme.mac ? 2 : 3)
        let key = "\(Int(TextScale.shared.font(code)))\u{1F}\(s)"
        if let a = parsed[key] { return a }
        let a = styled(s, code: code)
        if parsed.count >= 512 { parsed.removeAll(keepingCapacity: true) }
        parsed[key] = a
        return a
    }

    /// The parse itself, kept by nobody: a text still streaming changes with every word.
    static func styled(_ s: String, code: CGFloat) -> AttributedString {
        let source = linked(s)
        var a =
            (try? AttributedString(markdown: source, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(s)
        // A link is the text's own color, so the line under it is what says it can be tapped. Code needs no line:
        // its chip already sets it apart (design system 61).
        for range in a.runs.filter({ $0.link != nil }).map(\.range) { a[range].swiftUI.underlineStyle = Text.LineStyle.single }
        for range in a.runs.filter({ $0.inlinePresentationIntent?.contains(.code) == true }).map(\.range) {
            a[range].swiftUI.font = Theme.mono(code)
            a[range].swiftUI.foregroundColor = Theme.text2
            a[range].swiftUI.underlineStyle = nil
        }
        return a
    }
}

/// Coordinator prose (21/27: lines sit close, like a message, not like a page) with the names in it drawn as chips.
/// A post is always whole: nothing folds it.
struct ProseText: View {
    let text: String
    let project: String
    var size: CGFloat = Theme.chatSize
    /// Inside a bubble: plain words take their own width, so a short message makes a short bubble.
    var hug = false

    var body: some View {
        let _ = Perf.hit("Prose")
        if MarkdownBlocks.has(text) {
            MarkdownView(text: text, project: project, size: size)
                .fixedSize(horizontal: false, vertical: true)
                #if os(macOS)
                    .textSelection(.enabled)
                #endif
        } else {
            plain
        }
    }

    private var plain: some View {
        NamedText(text: text, project: project, size: size)
            .font(.scaled(size: size))
            .lineSpacing(Theme.mac ? 4 : 2)
            .foregroundStyle(Theme.text)
            .tint(Theme.text)
            #if os(macOS)
                .textSelection(.enabled)
            #endif
            .frame(maxWidth: hug ? nil : .infinity, alignment: .leading)
    }
}

/// A message's words: each thread (`[title](thread:<id>)`, design system 10), pull request and commit (55) it names is
/// a capsule on the line, its glyph from what it is now. The sentence wraps around one, never inside it.
struct NamedText: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.gitPlace) private var place
    let text: String
    let project: String
    var size: CGFloat = Theme.chatSize

    var body: some View {
        if Names.may(text) {
            // Only prose with a thread tag follows the threads: the rest is not drawn again when one changes state.
            let states =
                text.contains("](thread:")
                ? Dictionary(client.threads(project).map { ($0.id, $0.state) }, uniquingKeysWith: { a, _ in a }) : [:]
            Self.build(text, states: states, pulls: place.pulls, size: size)
                .textRenderer(TagRenderer())
                .environment(\.openURL, OpenURLAction { open($0) })
        } else {
            InlineMarkdown.text(text, size: size).textRenderer(TagRenderer())
        }
    }

    private func open(_ url: URL) -> OpenURLAction.Result {
        if url.scheme == "thread" {
            nav.open(.thread(String(url.absoluteString.dropFirst("thread:".count))))
            return .handled
        }
        if case .pull(let repo, let number) = Names.target(url.absoluteString, label: "", pulls: place.pulls) {
            nav.open(.change(.pull(project: project, repo: repo, number: number, stream: place.stream)))
            return .handled
        }
        return .systemAction
    }

    static func build(_ text: String, states: [String: String], pulls: [PullVm], size: CGFloat = Theme.chatSize) -> Text {
        var out = Text(verbatim: "")
        for (n, piece) in Names.pieces(text, pulls: pulls).enumerated() {
            switch piece {
            case .words(let s): out = Text("\(out)\(InlineMarkdown.text(s, size: size))")
            case .thread(let id, let title): out = Text("\(out)\(chip(title, id: id, state: states[id] ?? "", n: n))")
            case .pull(let repo, let number):
                let state = pulls.first { $0.repo == repo && $0.number == number }?.state ?? ""
                let mark = Text(GitMark.glyph(state)).foregroundStyle(GitMark.color(state)).accessibilityLabel(GitMark.word(state))
                out = Text("\(out)\(git(mark, "#\(number)", "pr:\(repo)#\(number)", n: n))")
            case .commit(let sha, let url):
                let mark = Text(Image("git.commit")).foregroundStyle(Theme.text2).accessibilityLabel("Commit")
                out = Text("\(out)\(git(mark, String(sha.prefix(7)), url, n: n))")
            }
        }
        return out
    }

    /// One tag: a figure space, the 12 pt glyph, the whole title, a figure space. Every piece carries the same
    /// `TagStyle`, so the renderer draws one shape behind them on each line: a long title wraps like the words
    /// around it and is never cut. The glyph stays with the title's first word.
    private static func chip(_ title: String, id: String, state: String, n: Int) -> Text {
        let kind = TagStyle.Kind(state)
        let style = TagStyle(n: n, kind: kind)
        var link = AttributedString("\u{202F}\(Prose.short(title))\u{2007}")
        link.link = URL(string: "thread:\(id)")
        let word = Spoken.threadChip(state)
        let glyph: Text =
            switch kind {
            case .working, .git: Text(Image(systemName: "circle.fill")).font(.system(size: 8)).foregroundStyle(Theme.text).accessibilityLabel(word)
            case .needs: Text(Image(systemName: "square.fill")).font(.system(size: 9)).foregroundStyle(Theme.onAccent).accessibilityLabel(word)
            case .done: Text(Image(systemName: "checkmark")).font(.system(size: 12, weight: .heavy)).foregroundStyle(Theme.text).accessibilityLabel(word)
            case .failed: Text(Image(systemName: "xmark.circle.fill")).font(.system(size: 12)).foregroundStyle(Theme.danger).accessibilityLabel(word)
            case .starting: Text(Image(systemName: "circle")).font(.system(size: 9, weight: .semibold)).foregroundStyle(Theme.text).accessibilityLabel(word)
            }
        let lead = Text(verbatim: "\u{2007}").font(.scaled(size: 12)).customAttribute(style)
        let body = Text(link).font(.scaled(size: Theme.mac ? 15 : 17, weight: .semibold)).customAttribute(style)
        return Text("\(lead)\(glyph.baselineOffset(3).customAttribute(style))\(body)").baselineOffset(2)
    }

    /// A pull request or a commit: the 16 pt mark in its color, then the number or short id in mono (design system 55).
    private static func git(_ mark: Text, _ words: String, _ url: String, n: Int) -> Text {
        let style = TagStyle(n: n, kind: .git)
        var link = AttributedString(words)
        link.link = URL(string: url)
        let lead = Text(verbatim: "\u{2007}").font(.scaled(size: 11)).customAttribute(style)
        // The whole chip sits 2 up; the mark 1 more, so its middle is the number's.
        let glyph = mark.font(.scaled(size: 14, weight: .semibold)).baselineOffset(3).customAttribute(style)
        let gap = Text(verbatim: "\u{2007}").font(.scaled(size: 9)).customAttribute(style)
        let body = Text(link).font(Theme.mono(17, .medium)).customAttribute(style)
        let tail = Text(verbatim: "\u{2007}").font(.scaled(size: 14)).customAttribute(style)
        return Text("\(lead)\(glyph)\(gap)\(body)\(tail)").baselineOffset(2)
    }
}

/// Marks the pieces of one tag for `TagRenderer`.
struct TagStyle: TextAttribute {
    enum Kind: Hashable {
        case working, needs, done, failed, starting, git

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

/// Draws a 26 pt rounded shape behind each tag's pieces on every line the tag is on, then the text; a needs-you tag
/// is the accent with its ink words. A tag on one line reads as a capsule, one on several as one block.
/// Code in a line gets its chip the same way (`codeChips`, design system 61).
struct TagRenderer: TextRenderer {
    func draw(layout: Text.Layout, in ctx: inout GraphicsContext) {
        for line in layout {
            Self.codeChips(line, in: &ctx)
            var boxes: [Int: (CGRect, TagStyle)] = [:]
            for run in line {
                guard let t = run[TagStyle.self] else { continue }
                let b = run.typographicBounds.rect
                boxes[t.n] = (boxes[t.n].map { $0.0.union(b) } ?? b, t)
            }
            for (_, box) in boxes {
                let (b, t) = box
                let r = CGRect(x: b.minX, y: b.midY - 13, width: b.width, height: 26)
                ctx.fill(RoundedRectangle(cornerRadius: 10, style: .continuous).path(in: r), with: .color(t.kind == .needs ? Theme.accent : Theme.bg3))
            }
            for run in line {
                guard let t = run[TagStyle.self] else {
                    ctx.draw(run)
                    continue
                }
                var c = ctx
                switch t.kind {
                case .needs: c.addFilter(.colorMultiply(Theme.onAccent))
                case .done, .starting: c.opacity = 0.62
                default: break
                }
                c.draw(run)
            }
        }
    }
}
