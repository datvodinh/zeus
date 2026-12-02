import DesignSystem
import SwiftUI

/// Marks the pieces of one stretch of code in a line for `TagRenderer` (design system 61): the chip behind them is
/// `height` tall on every line the code is on.
struct CodeStyle: TextAttribute {
    let n: Int
    let height: CGFloat
}

extension InlineMarkdown {
    private static var addressLike: Regex<Substring> {
        /\[[^\]\n]*\]\([^)\s]*\)|`[^`\n]+`|<https?:[^>\s]+>|https?:\/\/[^\s<>()`\[\]]+/
    }

    /// An address typed bare becomes code that opens it, so it is drawn as a chip like any code in a line. One
    /// already inside code, a link or angle brackets is left as written, and the mark that ends a sentence stays
    /// outside the chip.
    static func linked(_ s: String) -> String {
        guard s.contains("://") else { return s }
        return s.replacing(addressLike) { m -> String in
            let found = m.output
            guard found.hasPrefix("http") else { return String(found) }
            var url = found
            while let last = url.last, ".,;:!?'\"*_".contains(last) { url = url.dropLast() }
            return "[`\(url)`](\(url))\(found[url.endIndex...])"
        }
    }

    /// The words of a line with each stretch of code as a chip. Draw it with `TagRenderer`, which fills the chips.
    static func text(_ s: String, size: CGFloat = Theme.chatSize) -> Text {
        chips(parse(s, size: size), size: size)
    }

    /// Cuts parsed words where code starts and ends: the code pieces carry a `CodeStyle`, with a thin space inside
    /// each end so the chip has air around its letters. Words without code are one text, as before.
    static func chips(_ a: AttributedString, size: CGFloat = Theme.chatSize) -> Text {
        guard a.runs.contains(where: { $0.inlinePresentationIntent?.contains(.code) == true }) else { return Text(a) }
        let mono = size - (Theme.mac ? 2 : 3)
        let height = (TextScale.shared.font(mono) * 1.36).rounded()
        var out = Text(verbatim: "")
        var n = 0
        var start = a.startIndex
        var code = false
        func flush(_ end: AttributedString.Index) {
            guard start < end else { return }
            let piece = Text(AttributedString(a[start..<end]))
            if code {
                n += 1
                let style = CodeStyle(n: n, height: height)
                let air = Text(verbatim: "\u{2009}").font(Theme.mono(mono)).customAttribute(style)
                out = Text("\(out)\(air)\(piece.customAttribute(style))\(air)")
            } else {
                out = Text("\(out)\(piece)")
            }
        }
        for run in a.runs {
            let isCode = run.inlinePresentationIntent?.contains(.code) == true
            if isCode != code {
                flush(run.range.lowerBound)
                start = run.range.lowerBound
                code = isCode
            }
        }
        flush(a.endIndex)
        return out
    }
}

extension TagRenderer {
    /// The chip behind each stretch of code on one line: 7 at the corners, one faint step over whatever it sits on.
    /// Code that wraps gets a chip of its own on every line, each with round ends.
    static func codeChips(_ line: Text.Layout.Line, in ctx: inout GraphicsContext) {
        var boxes: [Int: (CGRect, CGFloat)] = [:]
        for run in line {
            guard let c = run[CodeStyle.self] else { continue }
            let b = run.typographicBounds.rect
            boxes[c.n] = (boxes[c.n].map { $0.0.union(b) } ?? b, c.height)
        }
        for (_, box) in boxes {
            let (b, h) = box
            let r = CGRect(x: b.minX, y: b.midY - h / 2, width: b.width, height: h)
            ctx.fill(RoundedRectangle(cornerRadius: 7, style: .continuous).path(in: r), with: .color(Theme.overlay(0.11)))
        }
    }
}
