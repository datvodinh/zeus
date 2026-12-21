import SwiftUI

/// The coordinator talking to you (design system 73): no bubble, its words on the page in its own voice, SF Pro
/// Rounded in medium at the one chat size, under the project's Mochi and "Coordinator" where a run of its messages
/// starts. Everything around it stays SF, so its answers read apart from what it sends threads.
struct CoordinatorVoice<Content: View>: View {
    let project: String
    var head = true
    @ViewBuilder let content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            if head { CoordinatorLabel(project: project) }
            content.environment(\.voice, true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        // With no bubble, a hold between the name and the words still lands on the message.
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
