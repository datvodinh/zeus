import DesignSystem
import SwiftUI

/// A file or folder in the Mac's pane (design system 03, The pane): one 28 row, a glyph, the name, then its line and a
/// folder's count at the trailing end. It fills under the pointer and has no chevron.
struct FileDenseRow: View {
    let name: String
    let symbol: String
    var sub: Text?
    var lock = false
    var copy = false
    var count: Int?
    var dim = false
    var highlight = false

    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: dim ? "icloud" : symbol)
                .font(.mac(size: 13, weight: .regular))
                .foregroundStyle(Theme.text2)
                .frame(width: 18)
                .accessibilityLabel(dim ? "Not downloaded" : "")
                .accessibilityHidden(!dim)
            Text(name).font(.mac(size: DeskLook.text)).foregroundStyle(Theme.text).lineLimit(1).truncationMode(.middle)
            Spacer(minLength: 8)
            HStack(spacing: 4) {
                if lock { Image(systemName: "lock").accessibilityLabel("Read only") }
                if copy { Image(systemName: "square.on.square").accessibilityLabel("Conflict copy") }
                if let sub { sub.lineLimit(1) }
                if let count { Text("\(count)").monospacedDigit() }
            }
            .font(.mac(size: DeskLook.small))
            .foregroundStyle(Theme.text3)
            .layoutPriority(-1)
        }
        .padding(.horizontal, 8)
        .frame(height: DeskLook.listRow)
        .background(RoundedRectangle(cornerRadius: DeskLook.rowRadius, style: .continuous).fill(highlight ? Theme.fill3 : Color.clear))
        .deskRowFill()
        .opacity(dim ? 0.45 : 1)
    }
}

/// A group of file rows: the iPhone's card, or on the Mac a small label over plain rows with no lines between them.
struct FileGroup<Content: View>: View {
    var head: String?
    @ViewBuilder var content: Content

    var body: some View {
        if DeskLook.pointer {
            VStack(alignment: .leading, spacing: 0) {
                if let head {
                    Text(head)
                        .font(.mac(size: DeskLook.small, weight: .semibold))
                        .foregroundStyle(Theme.text3)
                        .padding(.horizontal, 8)
                        .padding(.bottom, 4)
                        .accessibilityAddTraits(.isHeader)
                }
                content
            }
        } else {
            Group2(head: head) { content }
        }
    }
}

/// The line between two file rows, which the Mac's dense rows do without.
struct FileSep: View {
    var body: some View {
        if !DeskLook.pointer { Sep() }
    }
}
