import AppRules
import DesignSystem
import SwiftUI

struct DeskWindow: ViewModifier {
    @Environment(Nav.self) private var nav
    #if os(macOS)
        @Environment(\.openSettings) private var openSettings
        @Environment(\.openWindow) private var openWindow
    #endif

    func body(content: Content) -> some View {
        #if os(macOS)
            content
                .onChange(of: nav.account) { _, on in
                    guard on else { return }
                    nav.account = false
                    openSettings()
                }
                .onChange(of: nav.pip) { _, id in
                    guard let id else { return }
                    nav.pip = nil
                    openWindow(id: MacScenes.pip, value: id)
                }
                .onChange(of: nav.full) { _, page in
                    guard let page else { return }
                    nav.full = nil
                    openWindow(id: MacScenes.page, value: page)
                }
                .onExitCommand { nav.escape() }
                .onAppear { if !staysBehind { nav.fronts = { [openWindow] in MacScenes.front(openWindow) } } }
                .task { openAsked() }
        #else
            @Bindable var nav = nav
            content
                .background {
                    Button("Close") { nav.escape() }
                        .keyboardShortcut(.escape, modifiers: [])
                        .disabled(!nav.escapes)
                        .frame(width: 0, height: 0)
                        .opacity(0)
                        .accessibilityHidden(true)
                }
                .sheet(isPresented: $nav.account) { SettingsSheet() }
                .fullScreenCover(item: $nav.full) { FullCover(page: $0) }
        #endif
    }

    #if os(macOS)
        private var staysBehind: Bool {
            #if DEBUG
                TestLaunch.staysBehind(ProcessInfo.processInfo.environment)
            #else
                false
            #endif
        }

        private func openAsked() {
            #if DEBUG
                for window in TestLaunch.windows(ProcessInfo.processInfo.environment) {
                    switch window {
                    case .settings: openSettings()
                    case .menuBar: openWindow(id: MacScenes.menuBarWindow)
                    }
                }
            #endif
        }
    #endif
}
