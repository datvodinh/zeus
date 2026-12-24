import AppRules
import Components
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct Pin: View {
    let pin: CommentPinVm
    let look: Look?
    let open: () -> Void

    var body: some View {
        Dot(open: open) {
            if let look {
                Face(look, mood: .work, size: 22)
            } else if pin.done {
                Image(systemName: "checkmark").font(.system(size: 12, weight: .bold))
            } else {
                Text("\(pin.count)").font(.system(size: 12, weight: .bold)).monospacedDigit()
            }
        }
        .accessibilityLabel(ArtifactWords.pinLabel(count: Int(pin.count), done: pin.done && look == nil) + (look == nil ? "" : ", at work"))
        .accessibilityIdentifier("comment-pin")
    }
}

struct AddPin: View {
    let label: String
    let open: () -> Void

    var body: some View {
        Dot(open: open) { Image(systemName: "text.bubble").font(.system(size: 12, weight: .semibold)) }
            .help("Comment")
            .accessibilityLabel("Comment on \(label)")
            .accessibilityIdentifier("comment-add")
    }
}

private struct Dot<Inside: View>: View {
    let open: () -> Void
    @ViewBuilder let inside: Inside

    var body: some View {
        Button(action: open) {
            ZStack { inside }.foregroundStyle(Theme.text).frame(width: 28, height: 28).background(Theme.bg3, in: .circle).contentShape(Circle())
        }
        .buttonStyle(.press)
    }
}

struct Tally: View {
    let count: Int

    var body: some View {
        let high: CGFloat = Kit.pick(17, pad: 17, mac: 14)
        Text("\(count)")
            .font(.system(size: Kit.pick(11, pad: 11, mac: 10), weight: .semibold))
            .monospacedDigit()
            .foregroundStyle(Theme.text)
            .padding(.horizontal, Kit.pick(4, pad: 4, mac: 3))
            .frame(minWidth: high, minHeight: high, maxHeight: high)
            .background(Theme.bg3, in: .capsule)
            .fixedSize()
            .alignmentGuide(.trailing) { $0.width * 0.45 }
            .alignmentGuide(.top) { $0.height * 0.55 }
            .accessibilityHidden(true)
    }
}
