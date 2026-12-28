import SwiftUI

public enum Role: Sendable {
    case title, name, strong, body, sub, small, label, chat, code, ask

    var letters: Kit.Letters {
        let kit = Kit.now
        return switch self {
        case .title: kit.title
        case .name: kit.name
        case .strong, .body: kit.body
        case .sub: kit.sub
        case .small: kit.small
        case .label: kit.label
        case .chat: kit.chat
        case .code: kit.code
        case .ask: kit.ask
        }
    }

    var weight: Font.Weight {
        switch self {
        case .title, .ask: .bold
        case .name, .strong, .label: .semibold
        case .sub, .small, .code: .medium
        case .body, .chat: Kit.reading
        }
    }

    public var size: CGFloat { TextScale.shared.font(letters.size) }
    public var line: CGFloat { (letters.line * TextScale.shared.factor).rounded() }

    public var leading: CGFloat {
        let natural = size * (self == .code ? 1.32 : 1.1934)
        // A Mac makes every line as high as the next whole point.
        return max(0, line - (Kit.pointer ? natural.rounded(.up) : natural))
    }

    /// How far below the top of its first line the letters begin.
    public var above: CGFloat { (leading / 2 + size * 0.25).rounded() }
}

extension Font {
    public static func role(_ role: Role, _ weight: Font.Weight? = nil) -> Font {
        switch role {
        case .code: Theme.code(role.size, bold: weight == .bold || weight == .semibold)
        case .ask: .system(size: role.size, weight: weight ?? role.weight, design: .rounded)
        default: .system(size: role.size, weight: weight ?? role.weight)
        }
    }

    public static func drawn(_ size: CGFloat, _ weight: Font.Weight = .medium) -> Font {
        .system(size: TextScale.shared.font(size), weight: weight)
    }
}

extension Theme {
    public static func code(_ size: CGFloat, bold: Bool = false) -> Font {
        .custom(bold ? "JetBrainsMonoNL-Bold" : "JetBrainsMonoNL-Medium", fixedSize: size)
    }
}

private struct Words: ViewModifier {
    let role: Role
    let weight: Font.Weight?

    func body(content: Content) -> some View {
        let leading = role.leading
        content
            .font(.role(role, weight))
            .tracking(role == .code ? role.size * -0.02 : 0)
            .lineSpacing(leading)
            .padding(.vertical, leading / 2)
    }
}

extension View {
    public func words(_ role: Role, _ weight: Font.Weight? = nil) -> some View { modifier(Words(role: role, weight: weight)) }
}
