import DesignSystem
import Mochi
import SwiftUI

extension EnvironmentValues {
    @Entry var youSpace: Namespace.ID?
}

private struct TabPage: ViewModifier {
    @Environment(Nav.self) private var nav
    @Environment(\.phoneTab) private var tab
    @Environment(\.youSpace) private var space

    func body(content: Content) -> some View {
        #if os(iOS)
            if let space, let tab, !nav.desk {
                content.toolbar {
                    ToolbarItem(placement: .topBarLeading) {
                        Button {
                            nav.settingsPath = []
                            nav.account = true
                        } label: {
                            Face(size: 34).modifier(GateSeat(gate: nav.gate)).padding(.horizontal, -4.5)
                        }
                        .accessibilityLabel("Settings")
                        .accessibilityIdentifier("open-settings")
                    }
                    .matchedTransitionSource(id: "you-\(tab)", in: space)
                }
            } else {
                content
            }
        #else
            content
        #endif
    }
}

struct AccountCover: ViewModifier {
    @Environment(Nav.self) private var nav
    let space: Namespace.ID

    func body(content: Content) -> some View {
        #if os(iOS)
            @Bindable var nav = nav
            content.fullScreenCover(isPresented: $nav.account) {
                AccountScreen().navigationTransition(.zoom(sourceID: "you-\(nav.tab)", in: space))
            }
        #else
            content
        #endif
    }
}

extension View {
    func tabPage(_ title: String) -> some View { titled(title).modifier(TabPage()) }

    func tabPage() -> some View { inlineTitle().modifier(TabPage()) }
}
