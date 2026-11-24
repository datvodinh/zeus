import ClientKit
import SwiftUI
import Tokens

/// Colors from design/tokens.json plus the fills the boards use between them. Content is flat gray; glass is for
/// chrome only, which the system draws.
enum Theme {
    static let bg = Tokens.colorBg
    static let surface = Tokens.colorSurface
    static let surface2 = Tokens.colorSurface2
    static let surface3 = Tokens.colorSurface3
    static let text = Tokens.colorText
    static let text2 = Tokens.colorText2
    static let text3 = Tokens.colorText3
    static let danger = Tokens.colorDanger
    static let fill = Tokens.colorSurface2
    static let radius = Tokens.radiusCard
    static let radiusControl = Tokens.radiusControl
}

struct ToastView: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let t = model.toast {
            HStack(spacing: 14) {
                Text(t.text)
                if let a = t.action {
                    Button(a) {
                        t.onAction?()
                        model.toast = nil
                    }
                    .fontWeight(.semibold)
                    .accessibilityIdentifier("toast-action")
                }
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 12)
            .glassEffect(.regular, in: .capsule)
            .padding(.bottom, 90)
            .region("toast")
            .transition(.move(edge: .bottom).combined(with: .opacity))
            .id(t.id)
        }
    }
}

struct EmptyState: View {
    let title: String

    var body: some View {
        Text(title)
            .foregroundStyle(Theme.text3)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .padding(40)
            .accessibilityIdentifier("empty")
    }
}

/// A grouped list section like the boards' cells (flat gray, separators, no borders).
struct Group2<Content: View>: View {
    var head: String?
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            if let head {
                Text(head)
                    .font(.footnote)
                    .foregroundStyle(Theme.text2)
                    .padding(.horizontal, 12)
            }
            VStack(spacing: 0) {
                content
            }
            .background(RoundedRectangle(cornerRadius: Theme.radius).fill(Theme.surface))
            .clipShape(RoundedRectangle(cornerRadius: Theme.radius))
        }
    }
}

/// One row of a group: a label and a value or control on the right.
struct Cell<Right: View>: View {
    var label: String
    var mono = false
    var action: (() -> Void)?
    @ViewBuilder var right: Right

    var body: some View {
        let row = HStack(spacing: 10) {
            Text(label)
                .font(mono ? .system(.body, design: .monospaced) : .body)
                .lineLimit(1)
                .truncationMode(.tail)
            Spacer(minLength: 8)
            right
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
        }
        .padding(.horizontal, 14)
        .frame(minHeight: 44)
        .contentShape(Rectangle())
        if let action {
            Button(action: action) { row }.buttonStyle(.plain)
        } else {
            row
        }
    }
}

extension Cell {
    init(_ label: String, mono: Bool = false, @ViewBuilder right: () -> Right) {
        self.label = label
        self.mono = mono
        self.right = right()
    }
}

extension Cell where Right == Text {
    init(_ label: String, value: String, mono: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.mono = mono
        self.action = action
        right = Text(value)
    }
}

extension Cell where Right == EmptyView {
    init(_ label: String, action: (() -> Void)? = nil) {
        self.label = label
        self.action = action
        right = EmptyView()
    }
}

struct Sep: View {
    var body: some View {
        Rectangle().fill(Theme.surface3.opacity(0.6)).frame(height: 0.5).padding(.leading, 14)
    }
}

/// A primary (white) or plain (gray) rounded button, as on the boards.
struct PillButtonStyle: ButtonStyle {
    var primary = false
    var destructive = false
    var large = false

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(large ? .headline : .callout.weight(.medium))
            .padding(.horizontal, large ? 22 : 14)
            .frame(minHeight: large ? 50 : 34)
            .foregroundStyle(primary ? Color.black : destructive ? Theme.danger : Theme.text)
            .background(Capsule().fill(primary ? Color.white : Theme.surface2))
            .opacity(configuration.isPressed ? 0.7 : 1)
    }
}

extension ButtonStyle where Self == PillButtonStyle {
    static var pill: PillButtonStyle { PillButtonStyle() }
    static var pillPrimary: PillButtonStyle { PillButtonStyle(primary: true) }
    static var pillLarge: PillButtonStyle { PillButtonStyle(large: true) }
    static var pillPrimaryLarge: PillButtonStyle { PillButtonStyle(primary: true, large: true) }
    static var pillDestructiveLarge: PillButtonStyle { PillButtonStyle(destructive: true, large: true) }
}

/// A chip under a message (outputs, answers, decision options).
struct Chip: View {
    var title: String
    var primary = false
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            Text(title)
                .font(.callout)
                .padding(.horizontal, 12)
                .frame(minHeight: 30)
                .foregroundStyle(primary ? Color.black : Theme.text)
                .background(Capsule().fill(primary ? Color.white : Theme.surface2))
        }
        .buttonStyle(.plain)
    }
}

struct FlowChips<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) { content }
        }
    }
}

extension View {
    /// The board's segmented filters (All / Working / Done) as a native segmented picker.
    func filterBar<T: Hashable & CustomStringConvertible>(_ options: [T], _ value: Binding<T>) -> some View {
        toolbar {
            ToolbarItem(placement: .principal) {
                Picker("Filter", selection: value) {
                    ForEach(options, id: \.self) { o in
                        Text(o.description).tag(o).accessibilityIdentifier("filter-\(o.description.lowercased())")
                    }
                }
                .pickerStyle(.segmented)
                .fixedSize()
            }
        }
    }
}

extension View {
    /// Names a screen or region for the UI tests. An identifier on a container would rename every control inside it,
    /// so debug builds carry the name on a one-point marker in the corner instead; release builds carry nothing.
    @ViewBuilder
    func region(_ id: String) -> some View {
        #if DEBUG
        overlay(alignment: .topLeading) {
            Color.clear
                .frame(width: 1, height: 1)
                .accessibilityElement()
                .accessibilityLabel(id)
                .accessibilityIdentifier(id)
        }
        #else
        self
        #endif
    }
}
