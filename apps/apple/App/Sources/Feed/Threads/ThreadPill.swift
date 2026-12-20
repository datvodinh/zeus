import AppRules
import CoreFFI
import DesignSystem
import SwiftUI

/// A thread the coordinator started or moved, as a row in the chat (design system 68): a white pill 44 tall with a
/// hairline, the thread's icon in its state's color, its name in full ink, the state in words and a chevron. A tap
/// opens the thread; a hold peeks at it. The Mac's is 32 tall and takes the pointer's fill in place of the chevron.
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
            .buttonStyle(.plain)
            .threadLinkMenu(thread.id)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("thread-chip")
            .accessibilityLabel("\(thread.title), \(words)")
            // A thread that waits for a computer's sign-in offers it under its pill, as the web's chat does.
            OpenSignIn(thread: thread).padding(.leading, 12)
        }
    }
}
