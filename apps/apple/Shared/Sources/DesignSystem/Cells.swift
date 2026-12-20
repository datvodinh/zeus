import SwiftUI
import Tokens

/// A section label: 13 pt semibold secondary, sentence case, 8 pt above its group; an optional action on the right.
public struct Header: View {
    public let text: String
    public var action: String?
    public var perform: (() -> Void)?

    public init(text: String, action: String? = nil, perform: (() -> Void)? = nil) {
        self.text = text
        self.action = action
        self.perform = perform
    }

    public var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(text)
                .font(Theme.F.header)
                .foregroundStyle(Theme.text2)
            Spacer(minLength: 8)
            if let action, let perform {
                Button(action, action: perform)
                    .font(.scaled(size: 13, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("header-\(action.lowercased().replacingOccurrences(of: " ", with: "-"))")
            }
        }
        .padding(.horizontal, 4)
        .padding(.bottom, 8)
    }
}

/// A grouped section like the boards': a flat gray rounded block, rows split by hairlines, no borders.
public struct Group2<Content: View>: View {
    public var head: String?
    public var action: String?
    public var perform: (() -> Void)?
    @Environment(\.groupFill) private var fill
    @ViewBuilder public var content: Content

    public init(
        head: String? = nil,
        action: String? = nil,
        perform: (() -> Void)? = nil,
        @ViewBuilder content: () -> Content
    ) {
        self.head = head
        self.action = action
        self.perform = perform
        self.content = content()
    }

    public var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let head { Header(text: head, action: action, perform: perform) }
            VStack(spacing: 0) {
                content
            }
            .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(fill ?? Theme.group))
            .clipShape(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// One row of a group: a title (and a line under it), then a value or control, and a chevron when it opens something.
public struct Cell<Right: View>: View {
    public var label: String
    public var sub = ""
    public var mono = false
    public var bold = false
    public var chevron = false
    public var action: (() -> Void)?
    @ViewBuilder public var right: Right
    @Environment(\.deskForm) private var form

    public init(
        label: String,
        sub: String = "",
        mono: Bool = false,
        bold: Bool = false,
        chevron: Bool = false,
        action: (() -> Void)? = nil,
        @ViewBuilder right: () -> Right
    ) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.bold = bold
        self.chevron = chevron
        self.action = action
        self.right = right()
    }

    public var body: some View {
        let row = HStack(spacing: Theme.mac ? 10 : 14) {
            VStack(alignment: .leading, spacing: 1) {
                Text(label)
                    .font(mono ? Theme.F.monoBody : bold ? Theme.F.headline : Theme.F.body)
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .truncationMode(.tail)
                if !sub.isEmpty {
                    Text(sub)
                        .font(Theme.F.sub)
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                }
            }
            .padding(.vertical, Theme.mac ? 6 : 10)
            Spacer(minLength: 8)
            right
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
            if chevron || action != nil {
                Image(systemName: "chevron.right")
                    .font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            }
        }
        .padding(.horizontal, form ? 0 : Theme.S.cell)
        .frame(minHeight: form ? DeskLook.control : Theme.S.cellHeight)
        .contentShape(Rectangle())
        if let action {
            Button(action: action) { row }.buttonStyle(.plain)
        } else {
            row
        }
    }
}

extension Cell {
    public init(
        _ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, chevron: Bool = false,
        action: (() -> Void)? = nil, @ViewBuilder right: () -> Right
    ) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.bold = bold
        self.chevron = chevron
        self.action = action
        self.right = right()
    }
}

extension Cell where Right == Text {
    public init(_ label: String, sub: String = "", value: String, mono: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.action = action
        right = Text(value)
    }
}

extension Cell where Right == EmptyView {
    public init(_ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.bold = bold
        self.action = action
        right = EmptyView()
    }
}

/// A row that picks one value from a menu, the value on the right.
public struct PickCell<V: Hashable>: View {
    public let label: String
    public let selection: Binding<V>
    public let options: [(V, String)]
    public var id = ""

    public init(label: String, selection: Binding<V>, options: [(V, String)], id: String = "") {
        self.label = label
        self.selection = selection
        self.options = options
        self.id = id
    }

    public var body: some View {
        Cell(label) {
            Picker(label, selection: selection) {
                ForEach(Array(options.enumerated()), id: \.offset) { _, o in Text(o.1).tag(o.0) }
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .tint(Theme.text2)
            .fixedSize()
            .accessibilityIdentifier(id)
        }
    }
}

/// A row with a switch.
public struct ToggleCell: View {
    public let label: String
    public var sub = ""
    public let isOn: Binding<Bool>
    public var id = ""

    public init(label: String, sub: String = "", isOn: Binding<Bool>, id: String = "") {
        self.label = label
        self.sub = sub
        self.isOn = isOn
        self.id = id
    }

    public var body: some View {
        Cell(label, sub: sub) {
            BoardSwitch(isOn: isOn)
                .accessibilityRepresentation { Toggle(label, isOn: isOn) }
                .accessibilityIdentifier(id)
        }
    }
}

public struct Sep: View {

    public init() {}
    public var body: some View {
        Rectangle()
            .fill(Theme.mac ? Theme.macLine : Theme.sep)
            .frame(height: 0.5)
            .padding(.leading, Theme.S.cell)
            .padding(.trailing, Theme.mac ? Theme.S.cell : 0)
    }
}

/// A Form or List section drawn like the boards' groups: flat gray rows, hairlines, a sentence-case header.
public struct Sec<Content: View>: View {
    public var head: String?
    @Environment(\.groupFill) private var fill
    @ViewBuilder public var content: Content

    public init(_ head: String? = nil, @ViewBuilder content: () -> Content) {
        self.head = head
        self.content = content()
    }

    public var body: some View {
        Section {
            content
        } header: {
            if let head {
                Text(head)
                    .font(Theme.F.header)
                    .foregroundStyle(Theme.text2)
                    .textCase(nil)
            }
        }
        .listRowBackground(fill ?? Theme.group)
        .listRowSeparatorTint(Theme.mac ? Theme.macLine : Theme.sep)
    }
}
