import DesignSystem
import SwiftUI

struct Boxed: TextAttribute {
    let n: Int
    let code: Bool
}

struct Boxes: TextRenderer {
    let fill: Color
    let corner: CGFloat

    var displayPadding: EdgeInsets { EdgeInsets(top: 4, leading: 4, bottom: 4, trailing: 4) }

    func draw(layout: Text.Layout, in context: inout GraphicsContext) {
        for line in layout {
            var boxes: [Int: (rect: CGRect, code: Bool)] = [:]
            for run in line {
                guard let mark = run[Boxed.self] else { continue }
                let rect = run.typographicBounds.rect
                boxes[mark.n] = (boxes[mark.n]?.rect.union(rect) ?? rect, mark.code)
            }
            for (rect, code) in boxes.values {
                let box = code ? rect : CGRect(x: rect.minX, y: rect.minY - 1, width: rect.width, height: rect.height + 3)
                context.fill(Theme.rounded(code ? corner : 7).path(in: box), with: .color(fill))
            }
            for run in line { context.draw(run) }
        }
    }
}
