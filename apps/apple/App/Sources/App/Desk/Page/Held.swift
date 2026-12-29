import AppRules
import SwiftUI

extension EnvironmentValues {
    /// The place of the desk that a page belongs to.
    @Entry var deskTab: PhoneTab?
}

/// What something on the desk had last. While it leaves for another place, what the window says now is not meant for it.
@MainActor
final class Held<Value> {
    private var last: Value?

    func callAsFunction(_ now: Value, while on: Bool) -> Value {
        let value = on ? now : last ?? now
        last = value
        return value
    }
}
