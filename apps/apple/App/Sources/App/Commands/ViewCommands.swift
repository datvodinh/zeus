import AppRules
import ClientKit
import DesignSystem
import SwiftUI
import Tokens

struct ViewCommands: View {
    let nav: Nav
    let model: AppModel
    let open: String?

    var body: some View {
        if nav.desk {
            Button(nav.sideShown ? "Hide Sidebar" : "Show Sidebar") { nav.showSide(!nav.sideShown) }
                .keyboardShortcut("s", modifiers: [.command, .control])
                .disabled(!nav.sideFolds)
            Button("\(nav.paneShown ? "Hide" : "Show") \(nav.tab == .projects ? "Threads" : "Details")") { nav.togglePane() }
                .keyboardShortcut("i", modifiers: [.command, .option])
                .disabled(!nav.hasPane)
            Divider()
        }
        part("Threads", .threads, "1")
        part("Files", .files, "2")
        part("Schedules", .schedules, "3")
        Divider()
        look("Light", .light)
        look("Dark", .dark)
        Divider()
        Button("Bigger") { grow(1) }.keyboardShortcut("+")
        Button("Smaller") { grow(-1) }.keyboardShortcut("-")
        Button("Actual Size") { TextScale.shared.step = TextScale.defaultStep }.keyboardShortcut("0")
        Divider()
        Button("Reload") { Task { await model.refresh() } }.keyboardShortcut("r")
    }

    private func part(_ name: String, _ tab: OverviewTab, _ key: KeyEquivalent) -> some View {
        Button(name) { if let open { nav.openOverview(open, tab) } }.keyboardShortcut(key).disabled(open == nil)
    }

    private func look(_ name: String, _ mode: AppearanceMode) -> some View {
        Toggle(name, isOn: Binding(get: { AppLook.isShown(mode) }, set: { _ in AppLook.choose(mode, from: nil) }))
    }

    private func grow(_ by: Int) { TextScale.shared.step = Sizes.clamp(TextScale.shared.step + by) }
}
