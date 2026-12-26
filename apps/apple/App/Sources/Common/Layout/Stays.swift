import AppRules
import DesignSystem
import SwiftUI

/// The pages you were in last stay as they were, out of sight, so going back to one builds nothing.
struct Stays<Key: Hashable, Page: View>: View {
    let key: Key
    @ViewBuilder let page: (Key) -> Page
    @State private var last = LastPages<Key>()

    var body: some View {
        ZStack {
            ForEach(last.going(to: key).keys, id: \.self) { one in
                let away = one != key
                page(one)
                    .opacity(away ? 0 : 1)
                    .allowsHitTesting(!away)
                    .accessibilityHidden(true, isEnabled: away)
                    .transformEnvironment(\.covered) { if away { $0 = true } }
            }
        }
        .onChange(of: key, initial: true) { _, now in last.goes(to: now) }
    }
}
