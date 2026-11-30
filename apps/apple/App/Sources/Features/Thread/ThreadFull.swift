import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Mac and iPad: Details as the inspector column. iPhone shows them as a sheet over the thread page.
struct WideInspector<Inspector: View>: ViewModifier {
    let on: Bool
    let shown: Binding<Bool>
    @ViewBuilder let inspector: () -> Inspector

    func body(content: Content) -> some View {
        if on { content.inspector(isPresented: shown, content: inspector) } else { content }
    }
}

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

/// A thread's screen filling the display, to watch it; Take Over stays in the thread's menu.
struct FullScreen: View {
    @Environment(\.dismiss) private var dismiss
    let run: String
    let live: Bool
    let caption: String

    var body: some View {
        ZStack(alignment: .topTrailing) {
            Theme.bg.ignoresSafeArea()
            ScreenView(run: run, on: live, caption: caption, radius: 0)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityIdentifier("full-screen-close")
                .padding(16)
        }
        .region("full-screen")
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
                .accessibilityIdentifier("full-screen-close")
                .padding(16)
        }
        .region("full-screen")
    }
}

/// You drive a thread's screen: the Control view on its agent's desktop; the agent waits until you hand it back.
struct TakeoverScreen: View {
    @Environment(Client.self) private var client
    let id: String

    var body: some View {
        let run = client.thread(id).screen?.run ?? ""
        ControlScreen(desktop: Client.runKey(run))
            .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
    }
}
