import SwiftUI

extension ContainerValues {
    @Entry public var lineInset: CGFloat?
}

public struct Hairline: View {
    @Environment(\.pixelLength) private var pixel

    public init() {}

    public var body: some View {
        Theme.sep.frame(height: max(0.5, pixel)).accessibilityHidden(true)
    }
}

private struct LinedRows: View {
    let rows: SubviewsCollection

    var body: some View {
        VStack(spacing: 0) {
            ForEach(rows) { row in
                row.overlay(alignment: .top) {
                    if row.id != rows.first?.id {
                        Hairline().padding(.leading, row.containerValues.lineInset ?? Kit.now.rowSide)
                    }
                }
            }
        }
    }
}

public struct Lined<Content: View>: View {
    private let content: Content

    public init(@ViewBuilder content: () -> Content) {
        self.content = content()
    }

    public var body: some View {
        Group(subviews: content) { LinedRows(rows: $0) }
    }
}

public struct Rows<Content: View>: View {
    @Environment(\.asForm) private var asForm
    @Environment(\.ground) private var ground
    private let head: String
    private let note: String
    private let leads: Bool
    private let content: Content

    public init(_ head: String = "", note: String = "", leads: Bool = false, @ViewBuilder content: () -> Content) {
        self.head = head
        self.note = note
        self.leads = leads
        self.content = content()
    }

    public var body: some View {
        Group(subviews: content.environment(\.ground, ground.within).environment(\.underHead, !head.isEmpty)) { rows in
            if !rows.isEmpty {
                VStack(alignment: .leading, spacing: asForm ? 6 : Kit.pick(10, pad: 8, mac: 7)) {
                    if asForm {
                        VStack(spacing: 0) { ForEach(rows) { $0 } }.overlay(alignment: .topLeading) { side }
                    } else {
                        if !head.isEmpty { Head(head, leads: leads) }
                        LinedRows(rows: rows).card()
                    }
                    if !note.isEmpty { Note(note) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
    }

    private var side: some View {
        Text(head)
            .words(.body)
            .foregroundStyle(Theme.text2)
            .frame(width: FormSlots.label, alignment: .trailing)
            .frame(minHeight: FormSlots.line.grown)
            .accessibilityAddTraits(.isHeader)
    }
}

public struct Head: View {
    private let words: String
    private let bare: Bool
    private let leads: Bool

    /// `leads` is for the first of a page, whose bar keeps the room above it.
    public init(_ words: String, bare: Bool = false, leads: Bool = false) {
        self.words = words
        self.bare = bare
        self.leads = leads && Kit.wide
    }

    public var body: some View {
        Text(words)
            .words(.label)
            .foregroundStyle(Theme.text3)
            .padding(.leading, bare ? 0 : Kit.now.rowSide)
            .padding(.top, bare ? 0 : leads ? -Role.label.above : Kit.pick(14, pad: 12, mac: 10))
            .accessibilityAddTraits(.isHeader)
    }
}

public struct Note: View {
    @Environment(\.asForm) private var asForm
    private let words: String
    private let danger: Bool

    public init(_ words: String, danger: Bool = false) {
        self.words = words
        self.danger = danger
    }

    public var body: some View {
        Text(words)
            .words(.sub)
            .foregroundStyle(danger ? Theme.danger : Theme.text3)
            .fixedSize(horizontal: false, vertical: true)
            .padding(.leading, asForm ? FormSlots.start : Kit.now.rowSide)
            .padding(.trailing, asForm ? FormSlots.end : Kit.now.rowSide)
            .frame(maxWidth: .infinity, alignment: .leading)
    }
}

private struct RowBox: ViewModifier {
    @Environment(\.asForm) private var asForm
    let height: CGFloat?

    func body(content: Content) -> some View {
        if asForm {
            content.modifier(FormLine())
        } else {
            content
                .padding(.horizontal, Kit.now.rowSide)
                .padding(.vertical, Kit.now.rowTop)
                .frame(maxWidth: .infinity, minHeight: (height ?? Kit.now.row).grown, alignment: .leading)
                .contentShape(Rectangle())
        }
    }
}

extension View {
    public func lineInset(_ inset: CGFloat) -> some View { containerValue(\.lineInset, inset) }

    public func row(min height: CGFloat? = nil) -> some View { modifier(RowBox(height: height)) }
}
