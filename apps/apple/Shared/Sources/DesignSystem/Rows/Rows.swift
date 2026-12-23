import SwiftUI

extension ContainerValues {
    @Entry public var lineInset: CGFloat?
}

public struct Hairline: View {
    public init() {}

    public var body: some View {
        Theme.sep.frame(height: 0.5).accessibilityHidden(true)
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
    private let head: String?
    private let note: String?
    private let content: Content

    public init(_ head: String? = nil, note: String? = nil, @ViewBuilder content: () -> Content) {
        self.head = head
        self.note = note
        self.content = content()
    }

    public var body: some View {
        Group(subviews: content) { rows in
            if !rows.isEmpty {
                VStack(alignment: .leading, spacing: Kit.pick(10, pad: 8, mac: 7)) {
                    if let head { Head(head) }
                    LinedRows(rows: rows).card()
                    if let note { Note(note) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
    }
}

public struct Head: View {
    private let words: String
    private let bare: Bool

    public init(_ words: String, bare: Bool = false) {
        self.words = words
        self.bare = bare
    }

    public var body: some View {
        Text(words)
            .words(.label)
            .foregroundStyle(Theme.text3)
            .padding(.leading, bare ? 0 : Kit.pick(18, pad: 14, mac: 12))
            .padding(.top, bare ? 0 : Kit.pick(14, pad: 12, mac: 10))
            .accessibilityAddTraits(.isHeader)
    }
}

public struct Note: View {
    private let words: String

    public init(_ words: String) {
        self.words = words
    }

    public var body: some View {
        Text(words)
            .words(.sub)
            .foregroundStyle(Theme.text3)
            .fixedSize(horizontal: false, vertical: true)
            .padding(.horizontal, Kit.now.rowSide)
    }
}

extension View {
    public func lineInset(_ inset: CGFloat) -> some View { containerValue(\.lineInset, inset) }

    public func row(min height: CGFloat? = nil) -> some View {
        padding(.horizontal, Kit.now.rowSide)
            .padding(.vertical, Kit.now.rowTop)
            .frame(maxWidth: .infinity, minHeight: (height ?? Kit.now.row).grown, alignment: .leading)
            .contentShape(Rectangle())
    }
}
