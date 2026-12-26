import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

struct InlineText: View {
    @Environment(\.feedPlace) private var place
    @Environment(\.reading) private var given
    @Environment(\.ink) private var ink
    @Environment(\.openURL) private var openURL
    @Environment(Nav.self) private var nav: Nav?
    let text: String
    var scale: CGFloat = 1
    var typed = false

    var body: some View {
        let points = (given ?? .chat).points * scale
        let words = InlineWords.text(text, typed: typed, place: place, points: points)
        Group {
            if words.boxed {
                words.text
                    .textRenderer(Boxes(fill: ink == Theme.onAccent ? ink.opacity(0.14) : Theme.sep, corner: points * 0.3))
                    .transition(.identity)
            } else {
                words.text.transition(.identity)
            }
        }
        .tint(ink)
        .environment(\.openURL, OpenURLAction { open($0) })
    }

    private func open(_ url: URL) -> OpenURLAction.Result {
        let href = url.absoluteString
        switch Names.target(href, label: "", pulls: place.pulls) {
        case .thread(let id, _): nav?.open(.thread(id))
        case .pull(let repo, let number):
            nav?.open(.change(.pull(project: place.project, repo: repo, number: number, stream: place.stream)))
        case .commit(_, let address): if let to = URL(string: address) { openURL(to) }
        case .words, nil: openURL(url)
        }
        return .handled
    }
}

@MainActor
enum InlineWords {
    private struct Key: Hashable {
        let text: String
        let points: CGFloat
        let typed: Bool
    }

    private struct Kept {
        let text: Text
        let boxed: Bool
        let place: FeedPlace?
    }

    private static var kept = Recent<Key, Kept>(2_048)

    static func text(_ s: String, typed: Bool, place: FeedPlace, points: CGFloat) -> (text: Text, boxed: Bool) {
        let key = Key(text: s, points: points, typed: typed)
        if let known = kept[key], known.place == nil || known.place == place { return (known.text, known.boxed) }
        var n = 0
        let names = Names.may(s)
        let text = names ? named(s, typed, place, points, &n) : typed ? Text(verbatim: s) : join(pieces(s, points: points, n: &n))
        kept[key] = Kept(text: text, boxed: n > 0, place: names ? place : nil)
        return (text, n > 0)
    }

    private static func named(_ s: String, _ typed: Bool, _ place: FeedPlace, _ points: CGFloat, _ n: inout Int) -> Text {
        var out: [Text] = []
        for piece in Names.pieces(s, pulls: place.pulls) {
            switch piece {
            case .words(let words): out += typed ? [Text(verbatim: words)] : pieces(words, points: points, n: &n)
            case .thread(let id, let title):
                let now = place.titles[id] ?? ""
                out.append(tag(now.isEmpty ? title : now, "thread:\(id)", points: points, n: &n))
            case .pull(let repo, let number): out.append(tag("#\(number)", "pr:\(repo)#\(number)", points: points, n: &n))
            case .commit(let sha, let url): out.append(tag(String(sha.prefix(7)), url, points: points, n: &n))
            }
        }
        return join(out)
    }

    private static func pieces(_ s: String, points: CGFloat, n: inout Int) -> [Text] {
        let words = styled(s, points: points)
        guard words.runs.contains(where: \.isCode) else { return [Text(words)] }
        var out: [Text] = []
        var start = words.startIndex
        var code = false
        func flush(_ end: AttributedString.Index) {
            guard start < end else { return }
            let piece = Text(AttributedString(words[start..<end]))
            guard code else {
                out.append(piece)
                return
            }
            n += 1
            let mark = Boxed(n: n, code: true)
            let side = Text(verbatim: "\u{2007}").font(.system(size: points * 0.41)).customAttribute(mark)
            out += [side, piece.customAttribute(mark), side]
        }
        for run in words.runs where run.isCode != code {
            flush(run.range.lowerBound)
            start = run.range.lowerBound
            code = run.isCode
        }
        flush(words.endIndex)
        return out
    }

    private static func tag(_ words: String, _ url: String, points: CGFloat, n: inout Int) -> Text {
        n += 1
        let mark = Boxed(n: n, code: false)
        var link = AttributedString(words)
        link.link = URL(string: url)
        let side = Text(verbatim: "\u{2007}").font(.system(size: 10)).customAttribute(mark)
        return Text("\(side)\(Text(link).font(.system(size: points, weight: .semibold)).customAttribute(mark))\(side)")
    }

    private static func join(_ texts: [Text]) -> Text {
        guard let first = texts.first else { return Text(verbatim: "") }
        guard texts.count > 1 else { return first }
        let half = texts.count / 2
        return Text("\(join(Array(texts[..<half])))\(join(Array(texts[half...])))")
    }

    private static func styled(_ s: String, points: CGFloat) -> AttributedString {
        let options = AttributedString.MarkdownParsingOptions(interpretedSyntax: .inlineOnlyPreservingWhitespace)
        var words = (try? AttributedString(markdown: linked(s), options: options)) ?? AttributedString(s)
        for range in words.runs.filter({ $0.link != nil }).map(\.range) {
            words[range].swiftUI.underlineStyle = Text.LineStyle(pattern: .solid, color: Theme.text3)
        }
        for range in words.runs.filter(\.isCode).map(\.range) {
            words[range].swiftUI.font = Theme.code(points * 0.9)
            words[range].swiftUI.underlineStyle = nil
        }
        return words
    }

    private static let addressLike = /\[[^\]\n]*\]\([^)\s]*\)|`[^`\n]+`|<https?:[^>\s]+>|https?:\/\/[^\s<>()`\[\]]+/

    private static func linked(_ s: String) -> String {
        guard s.contains("://") else { return s }
        return s.replacing(addressLike) { m -> String in
            let found = m.output
            guard found.hasPrefix("http") else { return String(found) }
            var url = found
            while let last = url.last, ".,;:!?'\"*_".contains(last) { url = url.dropLast() }
            return "[`\(url)`](\(url))\(found[url.endIndex...])"
        }
    }
}

extension AttributedString.Runs.Run {
    fileprivate var isCode: Bool { self.inlinePresentationIntent?.contains(.code) == true }
}

@MainActor
enum Plain {
    private static let link = /\[([^\]\n]*)\]\([^)\s]*\)/

    static func words(_ text: String) -> String {
        text.replacing(link) { String($0.output.1) }
    }

    static func firstLine(_ text: String) -> String {
        let line = words(text).split(separator: "\n").first { !$0.allSatisfy(\.isWhitespace) } ?? ""
        return line.filter { !"*_`#>".contains($0) }.trimmingCharacters(in: .whitespaces)
    }
}
