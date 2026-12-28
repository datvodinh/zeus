import DesignSystem
import SwiftUI

/// From words to the name of the thread they belong to, or from words down to what they started.
struct Curve: Shape {
    enum Side { case above, below }

    static let size: CGFloat = 15
    static let line: CGFloat = 1.35
    /// From the middle of its line of words up to where it starts, below other words.
    static let starts: CGFloat = 13.3

    let side: Side
    /// The line goes on to the next one. It is one stroke with this curve, as each of them lets the ground through.
    var goesOn = false

    func path(in rect: CGRect) -> Path {
        var path = Path()
        switch side {
        case .above:
            path.move(to: CGPoint(x: 1, y: 14.3))
            path.addCurve(to: CGPoint(x: 14.3, y: 1), control1: CGPoint(x: 1, y: 6.5), control2: CGPoint(x: 6, y: 1))
        case .below:
            path.move(to: CGPoint(x: 1, y: 0.7))
            path.addCurve(to: CGPoint(x: 14.3, y: 14), control1: CGPoint(x: 1, y: 8.5), control2: CGPoint(x: 6, y: 14))
            if goesOn {
                path.move(to: CGPoint(x: 1, y: 0.7))
                path.addLine(to: CGPoint(x: 1, y: 0.7 + Self.starts - Self.line / 2))
            }
        }
        return path.offsetBy(dx: rect.minX, dy: rect.minY + (side == .above ? 6.5 : -6.5))
    }
}

/// A line of words on a curve.
struct Curved: View {
    let words: String
    let side: Curve.Side
    /// The page of what it names is open beside it.
    var on = false
    /// Whether what it holds shows, for one that opens in place.
    var open: Bool?
    var goesOn = false

    static var high: CGFloat { CGFloat(18).grown }
    static let left: CGFloat = 7
    /// From the edge of its row to its words.
    static let inset: CGFloat = left + Curve.size + 8
    static var font: CGFloat { Kit.pick(14.5, pad: 14, mac: 12.5) }

    var body: some View {
        HStack(spacing: 8) {
            Curve(side: side, goesOn: goesOn)
                .stroke(Theme.text3, style: StrokeStyle(lineWidth: Curve.line, lineCap: .round))
                .frame(width: Curve.size, height: Curve.size)
            HStack(spacing: 5) {
                Text(verbatim: words).font(.drawn(Self.font)).foregroundStyle(on ? Theme.text : Theme.text2).lineLimit(1)
                if let open { FoldMark(open: open).foregroundStyle(Theme.text3) }
            }
        }
        .padding(.leading, Self.left)
        .frame(height: Self.high)
        .contentShape(Rectangle().inset(by: side == .above ? -8 : -3.5))
    }
}
