import AppRules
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

    /// A thread's name as one word that never breaks: cut to the letters that fit a line of this column, with the
    /// spaces and hyphens that would let a line end inside it swapped for their no-break twins.
    static func unbroken(_ title: String, letters: Int) -> String {
        ThreadLook.cut(title, letters: letters)
            .replacingOccurrences(of: " ", with: "\u{00A0}")
            .replacingOccurrences(of: "-", with: "\u{2011}")
    }
}

extension EnvironmentValues {
    /// How wide the feed's column is, so a thread's pill in a sentence knows how long a name fits on one line.
    @Entry var feedWidth = CGFloat.zero
    /// The color of a message's plain words: the text color, or the second tone for a message that is quoted.
    @Entry var proseInk = Theme.text
    /// The coordinator is talking to you: its words are in its own voice (`Font.prose`).
    @Entry var voice = false
}

extension Font {
    /// The words of a message at `size`, on the iPhone and iPad a step heavier than regular: medium in SF, and in the
    /// coordinator's voice (design system 73) semibold in SF Pro Rounded. A heading is bold. The Mac keeps regular.
    static func prose(_ size: CGFloat, weight: Font.Weight = .regular, voice: Bool) -> Font {
        guard Voices.on else { return .scaled(size: size, weight: weight) }
        let heavier: Font.Weight = weight == .semibold ? .bold : weight == .regular ? (voice ? .semibold : .medium) : weight
        return .scaled(size: size, weight: heavier, design: voice ? .rounded : .default)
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

/// Coordinator prose (21/27: lines sit close, like a message, not like a page) with the names in it drawn as chips,
/// in the coordinator's voice where it talks to you. A post is always whole: nothing folds it.
struct ProseText: View {
    let text: String
    let project: String
    var size: CGFloat = Theme.chatSize
    /// Inside a bubble: plain words take their own width, so a short message makes a short bubble.
    var hug = false
    @Environment(\.proseInk) private var ink
    @Environment(\.voice) private var voice

    var body: some View {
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
            .font(.prose(size, voice: voice))
            .lineSpacing(Theme.mac ? 4 : Theme.chatLeading)
            .foregroundStyle(ink)
            .tint(ink)
            #if os(macOS)
                .textSelection(.enabled)
            #endif
            .frame(maxWidth: hug ? nil : .infinity, alignment: .leading)
    }
}

/// A message's words: each thread (`[title](thread:<id>)`, design system 68), pull request and commit (55) it names
/// is a white pill on the line, a thread's with its icon in the color of what it is now. The sentence wraps around
/// one, never inside it.
struct NamedText: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.gitPlace) private var place
    @Environment(\.feedWidth) private var width
    @Environment(\.voice) private var voice
    let text: String
    let project: String
    var size: CGFloat = Theme.chatSize

    var body: some View {
        if Names.may(text) {
            // Only prose with a thread tag follows the threads: the rest is not drawn again when one changes state.
            let looks =
                text.contains("](thread:")
                ? Dictionary(client.threads(project).map { ($0.id, $0.look) }, uniquingKeysWith: { a, _ in a }) : [:]
            let letters = ThreadLook.letters(width: width, size: TextScale.shared.font(Theme.pillSize))
            Self.build(text, looks: looks, pulls: place.pulls, size: size, letters: letters, soft: voice && Voices.on)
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

    static func build(
        _ text: String, looks: [String: ThreadLook], pulls: [PullVm], size: CGFloat = Theme.chatSize, letters: Int = 28,
        soft: Bool = false
    ) -> Text {
        var out = Text(verbatim: "")
        for (n, piece) in Names.pieces(text, pulls: pulls).enumerated() {
            switch piece {
            case .words(let s): out = Text("\(out)\(InlineMarkdown.text(s, size: size))")
            case .thread(let id, let title) where soft:
                out = Text("\(out)\(softChip(title, id: id, n: n))")
            case .thread(let id, let title):
                out = Text("\(out)\(chip(Prose.unbroken(title, letters: letters), id: id, look: looks[id] ?? .idle, n: n))")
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

    /// One thread's pill: the message icon in the text's color, the name, and room at its end. Every piece carries the
    /// same `TagStyle`, so the renderer draws one shape behind them, and the spaces between them are figure spaces,
    /// which never end a line: the pill stays whole.
    private static func chip(_ title: String, id: String, look: ThreadLook, n: Int) -> Text {
        let style = TagStyle(n: n, look: look)
        var link = AttributedString(title)
        link.link = URL(string: "thread:\(id)")
        // The whole pill sits 2 up; the icon 1 more, so its middle is the name's.
        let glyph = Text(Image(systemName: ThreadIcon.glyph))
            .font(.scaled(size: Theme.pillSize - 3, weight: .semibold))
            .foregroundStyle(Theme.text)
            .accessibilityLabel(look.word)
            .baselineOffset(3)
            .customAttribute(style)
        let lead = Text(verbatim: "\u{2007}").font(.scaled(size: 11)).customAttribute(style)
        let gap = Text(verbatim: "\u{2007}").font(.scaled(size: 9)).customAttribute(style)
        let body = Text(link).font(.scaled(size: Theme.pillSize, weight: .semibold)).foregroundStyle(Theme.text).customAttribute(style)
        let tail = Text(verbatim: "\u{2007}").font(.scaled(size: 15)).customAttribute(style)
        return Text("\(lead)\(glyph)\(gap)\(body)\(tail)").baselineOffset(2)
    }

    /// A thread's name in the coordinator's words (design system 73): the whole name on a soft fill, semibold, wrapping
    /// like the words around it and never cut. Each line of it carries its own fill, with 6 of room at the ends.
    private static func softChip(_ title: String, id: String, n: Int) -> Text {
        let style = TagStyle(n: n, look: nil, soft: true)
        var link = AttributedString(title)
        link.link = URL(string: "thread:\(id)")
        let pad = Text(verbatim: "\u{2007}").font(.scaled(size: 11)).customAttribute(style)
        let body = Text(link).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text).customAttribute(style)
        return Text("\(pad)\(body)\(pad)")
    }

    /// A pull request or a commit: the 16 pt mark in its color, then the number or short id in mono (design system 55).
    private static func git(_ mark: Text, _ words: String, _ url: String, n: Int) -> Text {
        let style = TagStyle(n: n, look: nil)
        var link = AttributedString(words)
        link.link = URL(string: url)
        let lead = Text(verbatim: "\u{2007}").font(.scaled(size: 11)).customAttribute(style)
        // The whole chip sits 2 up; the mark 1 more, so its middle is the number's.
        let glyph = mark.font(.scaled(size: Theme.pillSize - 3, weight: .semibold)).baselineOffset(3).customAttribute(style)
        let gap = Text(verbatim: "\u{2007}").font(.scaled(size: 9)).customAttribute(style)
        let body = Text(link).font(Theme.mono(Theme.pillSize, .medium)).customAttribute(style)
        let tail = Text(verbatim: "\u{2007}").font(.scaled(size: 14)).customAttribute(style)
        return Text("\(lead)\(glyph)\(gap)\(body)\(tail)").baselineOffset(2)
    }
}

/// Marks the pieces of one tag for `TagRenderer`. A thread's tag carries what its icon says; a pull request's or
/// a commit's none.
struct TagStyle: TextAttribute {
    let n: Int
    let look: ThreadLook?
    /// A thread's name in the coordinator's words: a soft fill instead of the pill.
    var soft = false
}

/// Draws each tag as a pill on the line it is on (design system 68): the page's own color with a hairline, 26 tall,
/// so it stands out on the page and inside a gray bubble alike, then
/// the text. Code in a line gets its chip the same way (`codeChips`, design system 61).
struct TagRenderer: TextRenderer {
    private var pill: CGFloat { TextScale.shared.scale == .phone ? 22 : 26 }

    func draw(layout: Text.Layout, in ctx: inout GraphicsContext) {
        for line in layout {
            Self.codeChips(line, in: &ctx)
            var boxes: [Int: CGRect] = [:]
            var softs: Set<Int> = []
            for run in line {
                guard let t = run[TagStyle.self] else { continue }
                let b = run.typographicBounds.rect
                boxes[t.n] = boxes[t.n].map { $0.union(b) } ?? b
                if t.soft { softs.insert(t.n) }
            }
            for (n, b) in boxes {
                if softs.contains(n) {
                    ctx.fill(RoundedRectangle(cornerRadius: 7, style: .continuous).path(in: b), with: .color(Theme.bg3))
                    continue
                }
                let r = CGRect(x: b.minX, y: b.midY - pill / 2, width: b.width, height: pill)
                let pill = Capsule().path(in: r.insetBy(dx: 0.5, dy: 0.5))
                ctx.fill(pill, with: .color(Theme.bg))
                ctx.stroke(pill, with: .color(Theme.sep), lineWidth: 1)
            }
            for run in line { ctx.draw(run) }
        }
    }
}
