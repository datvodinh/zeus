import Foundation

/// One block of a message's Markdown (design system 58). Inline marks (bold, italic, code, links) stay in the text
/// and are drawn by `InlineMarkdown`.
enum MarkdownBlock: Equatable {
    struct Item: Equatable {
        /// 0 for the list itself, 1 and up for a list inside an item.
        let level: Int
        /// "•" or the number with its dot.
        let marker: String
        let text: String
        /// A task: done or not. Nil for an ordinary item.
        let check: Bool?
    }

    enum Align: Equatable {
        case leading, center, trailing
    }

    case heading(level: Int, text: String)
    case para(String)
    case list([Item])
    case code(lang: String, text: String)
    case quote([Self])
    case table(head: [String], align: [Align], rows: [[String]])
    case rule
    /// A line that is only a picture, in a doc whose own files it may name.
    case image(alt: String, src: String)

    var isHeading: Bool {
        if case .heading = self { return true }
        return false
    }

    var isPara: Bool {
        if case .para = self { return true }
        return false
    }
}

/// Parsed once per text: a row parses its text every time it is drawn or scrolls back on screen.
@MainActor
enum MarkdownBlocks {
    private static var parsed: [String: [MarkdownBlock]] = [:]

    /// With `images`, a line that is only a picture is a block of its own; without, it stays words, as in a message.
    static func parse(_ text: String, images: Bool = false) -> [MarkdownBlock] {
        let key = images ? "\u{1}\(text)" : text
        if let b = parsed[key] { return b }
        let b = MarkdownParse.blocks(text, images: images)
        if parsed.count >= 256 { parsed.removeAll(keepingCapacity: true) }
        parsed[key] = b
        return b
    }

    /// Whether a text has anything but paragraphs: a heading, a list, code, a quote, a table or a rule. Plain prose
    /// keeps its one `Text`, which is cheaper and is cut at six lines by line count.
    static func has(_ text: String) -> Bool {
        guard text.contains("\n") || MarkdownParse.startsBlock(text) else { return false }
        return parse(text).contains { !$0.isPara }
    }
}

/// The line-by-line parser: the Markdown agents write in chat, not all of CommonMark.
enum MarkdownParse {
    static func startsBlock(_ line: String) -> Bool {
        guard let c = line.first(where: { $0 != " " }) else { return false }
        return "#>-*+|`~".contains(c) || c.isNumber
    }

    static func blocks(_ text: String, images: Bool = false) -> [MarkdownBlock] {
        let lines = text.components(separatedBy: "\n")
        var out: [MarkdownBlock] = []
        var para: [String] = []
        var i = 0
        func flush() {
            if !para.isEmpty { out.append(.para(para.joined(separator: "\n"))) }
            para = []
        }
        while i < lines.count {
            let raw = lines[i]
            let l = raw.trimmingCharacters(in: .whitespaces)
            if l.isEmpty {
                flush()
                i += 1
            } else if l.hasPrefix("```") || l.hasPrefix("~~~") {
                flush()
                out.append(fence(lines, &i))
            } else if let h = heading(l) {
                flush()
                out.append(h)
                i += 1
            } else if isRule(l) {
                flush()
                out.append(.rule)
                i += 1
            } else if l.hasPrefix(">") {
                flush()
                out.append(quote(lines, &i, images: images))
            } else if let t = table(lines, &i) {
                flush()
                out.append(t)
            } else if item(raw) != nil {
                flush()
                out.append(list(lines, &i))
            } else if images, let m = l.wholeMatch(of: /!\[([^\]\n]*)\]\(([^)\s]+)(?:\s+"[^"\n]*")?\)/) {
                flush()
                out.append(.image(alt: String(m.1), src: String(m.2)))
                i += 1
            } else {
                para.append(l)
                i += 1
            }
        }
        flush()
        return out
    }

    private static func heading(_ l: String) -> MarkdownBlock? {
        guard let m = l.wholeMatch(of: /(#{1,6})\s+(.*?)(?:\s+#+)?/) else { return nil }
        return .heading(level: m.1.count, text: String(m.2))
    }

    private static func isRule(_ l: String) -> Bool {
        let marks = l.filter { $0 != " " }
        guard marks.count >= 3, let first = marks.first, "-*_".contains(first) else { return false }
        return marks.allSatisfy { $0 == first }
    }

    /// A fenced block: everything up to the closing fence, or to the end while the text is still arriving.
    private static func fence(_ lines: [String], _ i: inout Int) -> MarkdownBlock {
        let open = lines[i].trimmingCharacters(in: .whitespaces)
        let mark = String(open.prefix(3))
        let lang = String(open.dropFirst(3)).trimmingCharacters(in: .whitespaces)
        var body: [String] = []
        i += 1
        while i < lines.count, !lines[i].trimmingCharacters(in: .whitespaces).hasPrefix(mark) {
            body.append(lines[i])
            i += 1
        }
        i += 1
        return .code(lang: lang, text: body.joined(separator: "\n"))
    }

    private static func quote(_ lines: [String], _ i: inout Int, images: Bool) -> MarkdownBlock {
        var body: [String] = []
        while i < lines.count {
            let q = lines[i].trimmingCharacters(in: .whitespaces)
            guard q.hasPrefix(">") else { break }
            let rest = q.dropFirst()
            body.append(String(rest.hasPrefix(" ") ? rest.dropFirst() : rest))
            i += 1
        }
        return .quote(blocks(body.joined(separator: "\n"), images: images))
    }

    /// A header row, the row of dashes under it, then the rows. Moves `i` only when it is a table.
    private static func table(_ lines: [String], _ i: inout Int) -> MarkdownBlock? {
        let l = lines[i]
        guard l.contains("|"), i + 1 < lines.count, let align = aligns(lines[i + 1]) else { return nil }
        let head = cells(l)
        guard head.count == align.count else { return nil }
        i += 2
        var rows: [[String]] = []
        while i < lines.count {
            let r = lines[i].trimmingCharacters(in: .whitespaces)
            guard !r.isEmpty, r.contains("|") else { break }
            var c = cells(r)
            if c.count < head.count { c += Array(repeating: "", count: head.count - c.count) }
            rows.append(Array(c.prefix(head.count)))
            i += 1
        }
        return .table(head: head, align: align, rows: rows)
    }

    private static func cells(_ line: String) -> [String] {
        var l = line.trimmingCharacters(in: .whitespaces)
        if l.hasPrefix("|") { l.removeFirst() }
        if l.hasSuffix("|"), !l.hasSuffix("\\|") { l.removeLast() }
        let pipe = "\u{1}"
        return l.replacingOccurrences(of: "\\|", with: pipe).components(separatedBy: "|").map {
            $0.replacingOccurrences(of: pipe, with: "|").trimmingCharacters(in: .whitespaces)
        }
    }

    private static func aligns(_ line: String) -> [MarkdownBlock.Align]? {
        guard line.contains("-") else { return nil }
        var out: [MarkdownBlock.Align] = []
        for c in cells(line) {
            guard c.wholeMatch(of: /:?-+:?/) != nil else { return nil }
            out.append(c.hasPrefix(":") && c.hasSuffix(":") ? .center : c.hasSuffix(":") ? .trailing : .leading)
        }
        return out.isEmpty ? nil : out
    }

    private static func item(_ raw: String) -> MarkdownBlock.Item? {
        guard let m = raw.wholeMatch(of: /(\s*)([-*+]|\d{1,3}[.)])\s+(.*)/) else { return nil }
        let indent = m.1.reduce(0) { $0 + ($1 == "\t" ? 4 : 1) }
        let ordered = m.2.first?.isNumber == true
        var text = String(m.3)
        var check: Bool?
        if let t = text.wholeMatch(of: /\[([ xX])\]\s+(.*)/) {
            check = t.1 != " "
            text = String(t.2)
        }
        return MarkdownBlock.Item(level: min(indent / 2, 3), marker: ordered ? "\(m.2.dropLast())." : "\u{2022}", text: text, check: check)
    }

    private static func list(_ lines: [String], _ i: inout Int) -> MarkdownBlock {
        var items: [MarkdownBlock.Item] = []
        while i < lines.count {
            let raw = lines[i]
            let t = raw.trimmingCharacters(in: .whitespaces)
            if let it = item(raw), !isRule(t) {
                items.append(it)
            } else if !t.isEmpty, raw.hasPrefix("  ") || raw.hasPrefix("\t"), let last = items.popLast() {
                // A line indented under an item goes on with it.
                items.append(MarkdownBlock.Item(level: last.level, marker: last.marker, text: "\(last.text) \(t)", check: last.check))
            } else if t.isEmpty, i + 1 < lines.count, item(lines[i + 1]) != nil {
                // One empty line between items does not end the list.
            } else {
                break
            }
            i += 1
        }
        // Levels count from the shallowest item, so a list that starts indented still starts at the edge.
        let base = items.map(\.level).min() ?? 0
        return .list(items.map { MarkdownBlock.Item(level: $0.level - base, marker: $0.marker, text: $0.text, check: $0.check) })
    }
}
