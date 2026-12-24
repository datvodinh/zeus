import SwiftUI

public struct Header: View {
    let text: String
    let action: String?
    let perform: (() -> Void)?

    public init(text: String, action: String? = nil, perform: (() -> Void)? = nil) {
        self.text = text
        self.action = action
        self.perform = perform
    }

    public var body: some View {
        HStack {
            Head(text, bare: true)
            Spacer(minLength: 8)
            if let action, let perform { Button(action, action: perform).buttonStyle(.plain) }
        }
    }
}

public struct Group2<Content: View>: View {
    let head: String?
    let content: Content

    public init(head: String? = nil, action: String? = nil, perform: (() -> Void)? = nil, @ViewBuilder content: () -> Content) {
        self.head = head
        self.content = content()
    }

    public var body: some View { Rows(head ?? "") { content } }
}

public struct Sep: View {
    public init() {}
    public var body: some View { EmptyView() }
}

public struct Sec<Content: View>: View {
    let head: String?
    let content: Content

    public init(_ head: String? = nil, @ViewBuilder content: () -> Content) {
        self.head = head
        self.content = content()
    }

    public var body: some View {
        Section {
            content
        } header: {
            if let head { Text(head).textCase(nil) }
        }
    }
}

extension Cell {
    public init(
        label: String, sub: String = "", mono: Bool = false, bold: Bool = false, chevron: Bool = false, action: (() -> Void)? = nil,
        @ViewBuilder right: () -> Right
    ) {
        self.init(label, sub: sub, mono: mono, bold: bold, chevron: chevron, action: action, right: right)
    }
}

extension PickCell {
    public init(label: String, selection: Binding<V>, options: [(V, String)], id: String = "") {
        self.init(label, selection: selection, options: options, id: id)
    }
}

extension ToggleCell {
    public init(label: String, sub: String = "", isOn: Binding<Bool>, id: String = "") {
        self.init(label, sub: sub, isOn: isOn, id: id)
    }
}

public typealias BoardSwitch = Switch

extension ToggleStyle where Self == AppToggleStyle {
    public static var board: AppToggleStyle { AppToggleStyle() }
}

extension ButtonStyle where Self == Capsules {
    public static var pill: Capsules { .quiet }
    public static var pillPrimary: Capsules { .main }
    public static var pillDestructive: Capsules { .danger }
    public static var pillLarge: Capsules { .quiet.wide }
    public static var pillPrimaryLarge: Capsules { .main.wide }
    public static var pillDestructiveLarge: Capsules { .danger.wide }
    public static var approve: Capsules { .main }
    public static var approveLarge: Capsules { .main.wide }
    public static var approveInk: Capsules { .main }
    public static var onWhite: Capsules { .quiet }
}

public struct RoundGlass<Label: View>: View {
    let action: () -> Void
    let label: Label

    public init(dot: Bool = false, action: @escaping () -> Void, @ViewBuilder label: () -> Label) {
        self.action = action
        self.label = label()
    }

    public var body: some View {
        Button(action: action) { label.frame(width: 44, height: 44).contentShape(Circle()) }
            .buttonStyle(.plain)
            .glassEffect(.regular.interactive(), in: .circle)
    }
}

public struct BottomBar<Content: View>: View {
    let content: Content

    public init(@ViewBuilder content: () -> Content) {
        self.content = content()
    }

    public var body: some View { VStack(spacing: 10) { content }.padding(.horizontal, 16).padding(.vertical, 8) }
}

public struct FilterMenu<T: Hashable & CaseIterable & RawRepresentable>: View where T.RawValue == String, T.AllCases: RandomAccessCollection {
    @Binding var value: T
    let all: T

    public init(value: Binding<T>, all: T) {
        _value = value
        self.all = all
    }

    public var body: some View {
        Menu {
            Picker("Show", selection: $value) { ForEach(T.allCases, id: \.self) { Text($0.rawValue).tag($0) } }
        } label: {
            Image(systemName: "line.3.horizontal.decrease.circle")
        }
        .accessibilityLabel("Filter")
        .accessibilityIdentifier("filter-menu")
    }
}

public struct Chip: View {
    let title: String
    let action: () -> Void
    let primary: Bool

    public init(title: String, icon: String = "", primary: Bool = false, opens: Bool = false, action: @escaping () -> Void) {
        self.title = title
        self.primary = primary
        self.action = action
    }

    public var body: some View { Button(title, action: action).buttonStyle(primary ? .main.small : .quiet.small) }
}

public typealias WrapChips = Wrap

public struct FlowChips<Content: View>: View {
    let content: Content

    public init(@ViewBuilder content: () -> Content) {
        self.content = content()
    }

    public var body: some View { ScrollView(.horizontal) { HStack(spacing: 8) { content } }.scrollIndicators(.hidden) }
}

extension Badge {
    public init(count: Int, small: Bool = false) { self.init(count) }
}

public struct ScreenTag: View {
    let text: String

    public init(text: String, dot: Bool = false) {
        self.text = text
    }

    public var body: some View {
        Text(text).font(.role(.small)).foregroundStyle(Theme.onPicture).padding(.horizontal, 10).frame(height: 26)
            .background(Theme.pictureScrim, in: .capsule)
    }
}

public enum DotMotion: Sendable { case wave, flow, breathe, hollow, still }

public struct Dots: View {
    let size: CGFloat
    let ink: Color?

    public init(_ motion: DotMotion = .wave, size: CGFloat = 7, ink: Color? = nil) {
        self.size = size
        self.ink = ink
    }

    public var body: some View {
        HStack(spacing: size * 0.7) { ForEach(0..<3, id: \.self) { _ in Circle().fill(ink ?? Theme.text2).frame(width: size, height: size) } }
    }
}

public enum PresenceMode: Sendable { case think, tool, send, wait, ask, offline }

public struct PresenceBubble: View {
    let label: String

    public init(_ mode: PresenceMode, label: String = "") {
        self.label = label
    }

    public var body: some View { Text(label).words(.sub) }
}

public struct PageSegments: View {
    let id: String
    let options: [(value: String, label: String)]
    @Binding var selection: String

    public init(id: String, options: [(value: String, label: String)], selection: Binding<String>) {
        self.id = id
        self.options = options
        _selection = selection
    }

    public var body: some View { Segments(id, options: options, selection: $selection) }
}

public struct FormSegments: View {
    let id: String
    let options: [(value: String, label: String)]
    @Binding var selection: String

    public init(id: String, options: [(value: String, label: String)], selection: Binding<String>) {
        self.id = id
        self.options = options
        _selection = selection
    }

    public var body: some View { Segments(id, place: .sheet, options: options, selection: $selection) }
}

public struct EmptyState: View {
    let title: String

    public init(title: String) {
        self.title = title
    }

    public var body: some View { Nothing(title) }
}
