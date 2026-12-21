import DesignSystem
import SwiftUI

/// The line on top of a thread's bubble, and over its question (design system 68): the thread's icon, its name, the
/// time and a chevron at the far end. "<name> asks", in the text's color, while it asks. A tap opens the thread; a
/// hold peeks at it.
struct ThreadLabel: View {
    @Environment(Nav.self) private var nav
    let thread: String
    let title: String
    let meta: String
    var live = false
    var asking = false
    var id = "connector"

    private var size: CGFloat { Theme.mac ? 12 : 13 }

    var body: some View {
        Button {
            if !thread.isEmpty { nav.open(.thread(thread)) }
        } label: {
            HStack(spacing: 6) {
                ThreadIcon(live: live && !asking, size: ThreadIcon.label, ink: asking ? Theme.text : nil)
                Text(asking ? "\(title) asks" : title)
                    .font(.scaled(size: size, weight: .semibold))
                    .foregroundStyle(asking ? Theme.text : Theme.text2)
                    .lineLimit(1)
                Theme.timed(meta, size - 1)
                    .font(.scaled(size: size - 1))
                    .foregroundStyle(Theme.text3)
                    .lineLimit(1)
                    .layoutPriority(1)
                Spacer(minLength: 10)
                if !DeskLook.pointer {
                    Image(systemName: "chevron.right")
                        .font(.scaled(size: 11, weight: .semibold))
                        .foregroundStyle(Theme.text3)
                        .accessibilityHidden(true)
                }
            }
            .frame(minHeight: 18)
            // The line is short for a finger: its touch reaches 6 past it, and takes no more room for that.
            .padding(.vertical, 6)
            .contentShape(Rectangle())
            .padding(.vertical, -6)
        }
        .buttonStyle(.plain)
        .threadLinkMenu(thread)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(id)
    }
}
