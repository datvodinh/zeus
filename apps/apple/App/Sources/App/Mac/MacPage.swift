#if os(macOS)
    import DesignSystem
    import SwiftUI

    struct MacPage: View {
        @Binding var page: FullPage

        var body: some View {
            let size = ideal
            NavigationStack { FullBody(page: $page).steady() }
                .frame(minWidth: 480, idealWidth: size.width, maxWidth: .infinity, minHeight: 360, idealHeight: size.height, maxHeight: .infinity)
                .toolbar(removing: .title)
                .toolbarBackgroundVisibility(.hidden, for: .windowToolbar)
                .containerBackground(Theme.bg, for: .window)
                .modifier(SaysHere(id: "\(page)"))
                .region("page-window")
        }

        private var ideal: CGSize {
            switch page {
            case .screen: CGSize(width: 960, height: 652)
            case .file: CGSize(width: 860, height: 760)
            case .artifact: CGSize(width: 1040, height: 760)
            case .change: CGSize(width: 1200, height: 780)
            }
        }
    }

    struct SaysHere: ViewModifier {
        @Environment(Nav.self) private var nav
        @Environment(\.appearsActive) private var active
        let id: String

        func body(content: Content) -> some View {
            content
                .overlay(alignment: .bottom) { if nav.saysIn == id { UndoCapsule() } }
                .onChange(of: active, initial: true) { _, on in tell(on) }
                .onDisappear { tell(false) }
        }

        private func tell(_ on: Bool) {
            if on { nav.saysIn = id } else if nav.saysIn == id { nav.saysIn = nil }
        }
    }
#endif
