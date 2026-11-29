import ClientKit
import SwiftUI
import Tokens

/// A section label: 13 pt semibold secondary, sentence case, 8 pt above its group; an optional action on the right.
struct Header: View {
    let text: String
    var action: String?
    var perform: (() -> Void)?

    var body: some View {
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
struct Group2<Content: View>: View {
    var head: String?
    var action: String?
    var perform: (() -> Void)?
    @Environment(\.groupFill) private var fill
    @ViewBuilder var content: Content

    var body: some View {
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
struct Cell<Right: View>: View {
    var label: String
    var sub = ""
    var mono = false
    var bold = false
    var chevron = false
    var action: (() -> Void)?
    @ViewBuilder var right: Right

    var body: some View {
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
            }
        }
        .padding(.horizontal, Theme.S.cell)
        .frame(minHeight: Theme.S.cellHeight)
        .contentShape(Rectangle())
        if let action {
            Button(action: action) { row }.buttonStyle(.plain)
        } else {
            row
        }
    }
}

extension Cell {
    init(_ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, chevron: Bool = false,
         action: (() -> Void)? = nil, @ViewBuilder right: () -> Right) {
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
    init(_ label: String, sub: String = "", value: String, mono: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.action = action
        right = Text(value)
    }
}

extension Cell where Right == EmptyView {
    init(_ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.bold = bold
        self.action = action
        right = EmptyView()
    }
}

/// A row that picks one value from a menu, the value on the right.
struct PickCell<V: Hashable>: View {
    let label: String
    let selection: Binding<V>
    let options: [(V, String)]
    var id = ""

    var body: some View {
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
struct ToggleCell: View {
    let label: String
    var sub = ""
    let isOn: Binding<Bool>
    var id = ""

    var body: some View {
        Cell(label, sub: sub) {
            BoardSwitch(isOn: isOn)
                .accessibilityRepresentation { Toggle(label, isOn: isOn) }
                .accessibilityIdentifier(id)
        }
    }
}

struct Sep: View {
    var body: some View {
        Rectangle()
            .fill(Theme.mac ? Theme.macLine : Theme.sep)
            .frame(height: 0.5)
            .padding(.leading, Theme.S.cell)
            .padding(.trailing, Theme.mac ? Theme.S.cell : 0)
    }
}

/// A Form or List section drawn like the boards' groups: flat gray rows, hairlines, a sentence-case header.
struct Sec<Content: View>: View {
    var head: String?
    @Environment(\.groupFill) private var fill
    @ViewBuilder var content: Content

    init(_ head: String? = nil, @ViewBuilder content: () -> Content) {
        self.head = head
        self.content = content()
    }

    var body: some View {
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
