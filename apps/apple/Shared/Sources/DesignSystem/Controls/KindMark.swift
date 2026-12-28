import AppRules
import SwiftUI

/// What something is, drawn in two grays: a light part and the main one over it.
public struct KindMark: View {
    private struct Part {
        let path: Path
        let isLine: Bool

        init(_ part: KindPart) {
            var path = Path()
            for step in part.steps {
                switch step {
                case .move(let to): path.move(to: Self.point(to))
                case .line(let to): path.addLine(to: Self.point(to))
                case .curve(let to, let one, let two): path.addCurve(to: Self.point(to), control1: Self.point(one), control2: Self.point(two))
                case .close: path.closeSubpath()
                }
            }
            isLine = part.isLine
            self.path = isLine ? path.strokedPath(StrokeStyle(lineWidth: KindIcon.line, lineCap: .round, lineJoin: .round)) : path
        }

        private static func point(_ p: KindPart.Point) -> CGPoint { CGPoint(x: p.x, y: p.y) }
    }

    private struct Scaled: Shape {
        let path: Path

        func path(in rect: CGRect) -> Path {
            path.applying(CGAffineTransform(scaleX: rect.width / KindIcon.size, y: rect.height / KindIcon.size))
        }
    }

    private static let drawn = Dictionary(uniqueKeysWithValues: KindIcon.allCases.map { ($0, (rest: $0.rest.map(Part.init), main: Part($0.main))) })

    private let icon: KindIcon
    private let size: CGFloat

    public init(_ icon: KindIcon, size: CGFloat) {
        self.icon = icon
        self.size = size
    }

    public var body: some View {
        ZStack {
            if let parts = Self.drawn[icon] {
                if let rest = parts.rest { fill(rest, Theme.chart[3]) }
                fill(parts.main, Theme.chart[1])
            }
        }
        .frame(width: size, height: size)
        .accessibilityHidden(true)
    }

    private func fill(_ part: Part, _ color: Color) -> some View { Scaled(path: part.path).fill(color, style: FillStyle(eoFill: !part.isLine)) }
}
