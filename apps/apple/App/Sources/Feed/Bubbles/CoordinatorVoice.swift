import DesignSystem
import SwiftUI

/// The coordinator talking to you (design system 73), on the iPhone and iPad: one message is one bubble in the card
/// color, as wide as the column, its words in SF Pro Rounded semibold. No name and no face: the bubble is the
/// coordinator's, and a thread's report is a "From" line under it.
struct CoordinatorVoice<Content: View>: View {
    /// The gap above it is the 20 between speakers, less when it follows another of its own bubbles.
    var follows = false
    @ViewBuilder let content: Content

    var body: some View {
        content
            .environment(\.voice, true)
            .padding(.top, 12)
            .padding(.bottom, 13)
            .padding(.horizontal, 16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 21, style: .continuous).fill(Theme.bg2))
            .padding(.top, follows ? 0 : 8)
            .contentShape(.rect)
    }
}

/// The new chat voices (design system 62 and 73) are on the iPhone and iPad first; the Mac keeps its gray bubbles
/// until Dat has tried them on his phone.
enum Voices {
    #if os(iOS)
        static let on = true
    #else
        static let on = false
    #endif
}
