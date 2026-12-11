import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

extension View {
    /// A full-screen cover on iPhone; on the Mac the thread's screen opens in its own window.
    @ViewBuilder
    func coverScreen(isPresented: Binding<Bool>, thread: String = "", @ViewBuilder content: @escaping () -> some View) -> some View {
        #if os(iOS)
            fullScreenCover(isPresented: isPresented, content: content)
        #else
            modifier(MacScreenOpener(isPresented: isPresented, thread: thread))
        #endif
    }
}

/// A thread's screen filling the display, to watch it: on its side on iPhone, with zoom and pan. An agent's screen is
/// only watched.
struct FullScreen: View {
    let run: String
    let live: Bool
    let caption: String

    var body: some View {
        FullPicture(caption: caption) { ScreenView(run: run, on: live, radius: 0) }
    }
}

/// A terminal frame at full screen: its lines over the page, closed with the xmark.
struct FullTerminal: View {
    @Environment(\.dismiss) private var dismiss
    let lines: [String]

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Theme.bg.ignoresSafeArea()
            TerminalFace(caption: "", lines: lines, radius: 0)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityLabel("Close")
                .accessibilityIdentifier("full-screen-close")
                .padding(16)
        }
        .region("full-screen")
    }
}
