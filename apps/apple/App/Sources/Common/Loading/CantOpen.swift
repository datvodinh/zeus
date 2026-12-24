import DesignSystem
import Mochi
import SwiftUI

struct CantOpen: View {
    let name: String
    let why: String
    var again: (() -> Void)?

    var body: some View {
        Nothing("Couldn\u{2019}t open \(name)", mood: .error, size: 128) {
            VStack(spacing: 16) {
                Text(why).words(.sub).foregroundStyle(Theme.text2).multilineTextAlignment(.center)
                if let again { Button("Try Again", action: again).buttonStyle(.quiet).accessibilityIdentifier("try-again") }
            }
        }
    }
}
