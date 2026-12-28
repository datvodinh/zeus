import AppRules
import DesignSystem
import SwiftUI

/// What is attached to a message, in a box as wide as its words.
struct FileBox: View {
    let icon: KindIcon
    let name: String
    var line = ""
    /// A file's name is cut in its middle, so its ending stays.
    var file = false

    var body: some View {
        let high = CGFloat(Kit.pick(50, pad: 48, mac: 40)).grown
        let shape = Theme.rounded(high * 0.32)
        AtMost(CGFloat(280).grown) {
            HStack(spacing: Kit.pick(11, pad: 11, mac: 9)) {
                KindMark(icon, size: CGFloat(Kit.pick(24, pad: 23, mac: 19)).grown)
                VStack(alignment: .leading, spacing: 0) {
                    Text(verbatim: name)
                        .font(.drawn(Kit.pick(15, pad: 15, mac: 13), .semibold))
                        .foregroundStyle(Theme.text)
                        .truncationMode(file ? .middle : .tail)
                        .frame(height: CGFloat(Kit.pick(20, pad: 19, mac: 17)).grown)
                    if !line.isEmpty {
                        Text(verbatim: line)
                            .font(.drawn(Kit.pick(13, pad: 13, mac: 11)))
                            .monospacedDigit()
                            .foregroundStyle(Theme.text2)
                            .frame(height: CGFloat(Kit.pick(17, pad: 16, mac: 14)).grown)
                    }
                }
                .lineLimit(1)
            }
            .padding(.leading, high * 0.27)
            .padding(.trailing, high * 0.34)
            .frame(height: high)
        }
        .background(Theme.bg3, in: shape)
        .overlay { shape.strokeBorder(Theme.sep) }
        .contentShape(shape)
        .accessibilityElement(children: .combine)
    }
}

/// What stands under a message. On an iPhone what goes `along` is one row that scrolls to the edges of the screen, and
/// anything else goes on in the next line.
struct FileBoxes<Content: View>: View {
    var along = false
    @ViewBuilder let content: Content

    var body: some View {
        if along, !Kit.wide {
            let side = FeedStand.side(slim: false)
            ScrollView(.horizontal) {
                HStack(spacing: 8) { content }.padding(.horizontal, side)
            }
            .scrollIndicators(.never)
            .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
            .padding(.horizontal, -side)
        } else {
            Wrap(spacing: 8) { content }.modifier(KeepsLines())
        }
    }
}
