import AppRules
import SwiftUI

/// The desk's Escape (`EscapeStep`): what a press would close next, and closing it. `DeskRoot` hands it down for a view
/// that takes the keys before the window's own key command can, as a page's web view does on the iPad.
struct DeskEscape {
    let next: @MainActor @Sendable () -> EscapeStep
    let run: @MainActor @Sendable () -> Void
}

extension EnvironmentValues {
    /// Nil off the desk.
    @Entry var deskEscape: DeskEscape?
}
