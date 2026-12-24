import SwiftUI

extension EnvironmentValues {
    @Entry var underSearch = false
}

struct Dims: ViewModifier {
    @Environment(\.colorScheme) private var scheme
    @Environment(\.underSearch) private var under

    func body(content: Content) -> some View {
        content.opacity(under ? scheme == .dark ? 0.5 : 0.86 : 1).animation(.fade, value: under)
    }
}
