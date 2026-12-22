import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread the coordinator started or moved, as a row in the chat (design system 68): on the iPhone and iPad a small
/// line like "Sent to", on the Mac a white pill 32 tall that takes the pointer's fill in place of the chevron. A tap
/// opens the thread; a hold peeks at it.
struct ThreadPill: View {
    @Environment(Nav.self) private var nav
    let thread: ThreadVm

    private var words: String {
        ThreadLook.pill(
            state: thread.state, rested: thread.rested, planNow: Int(thread.planNow), planTotal: Int(thread.planTotal),
            done: ThreadWords.done(thread))
    }

    var body: some View {
        let needs = thread.state == "needs_you"
        VStack(alignment: .leading, spacing: 8) {
            Button {
                nav.open(.thread(thread.id))
            } label: {
                if Voices.on { line(strong: needs || thread.state == "failed") } else { pill(needs: needs) }
            }
            .buttonStyle(.plain)
            .threadLinkMenu(thread.id)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("thread-chip")
            .accessibilityLabel("\(thread.title), \(words)")
            // A thread that waits for a computer's sign-in offers it under its pill, as the web's chat does.
            OpenSignIn(thread: thread).padding(.leading, 12)
        }
    }

    private func line(strong: Bool) -> some View {
        let state = Theme.timed(words, 14).foregroundStyle(strong ? Theme.text : Theme.text2)
        return HStack(alignment: .firstTextBaseline, spacing: 4) {
            Text("\(Text(thread.title).foregroundStyle(Theme.text)) \u{00B7} \(state)")
                .multilineTextAlignment(.leading)
            Image(systemName: "chevron.right")
                .font(.small(12, weight: .semibold))
                .accessibilityHidden(true)
        }
        .font(.small(14, weight: strong ? .semibold : .medium))
        .foregroundStyle(Theme.text2)
        .fixedSize(horizontal: false, vertical: true)
        .padding(.horizontal, 16)
        .frame(maxWidth: .infinity, minHeight: 36, alignment: .leading)
        .contentShape(.rect)
    }

    private func pill(needs: Bool) -> some View {
        HStack(spacing: 9) {
            ThreadIcon(live: thread.inTurn)
            Text(thread.title)
                .font(.scaled(size: Theme.mac ? 14 : 16, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
            Spacer(minLength: 4)
            Theme.timed(words, Theme.mac ? 13 : 15)
                .font(.scaled(size: Theme.mac ? 13 : 15, weight: needs ? .semibold : .regular))
                .foregroundStyle(needs ? Theme.text : Theme.text2)
                .lineLimit(1)
                .layoutPriority(1)
            if !DeskLook.pointer {
                Image(systemName: "chevron.right")
                    .font(.scaled(size: 13, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            }
        }
        .padding(.horizontal, 12)
        .frame(height: DeskLook.pointer ? DeskLook.row : CGFloat(44).grown)
        .background(Capsule().fill(Theme.bg))
        .deskHover(Capsule())
        .overlay(Capsule().strokeBorder(Theme.sep, lineWidth: 1))
        .contentShape(Capsule())
    }
}
