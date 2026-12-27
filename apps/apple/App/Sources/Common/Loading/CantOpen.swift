import DesignSystem
import Mochi
import SwiftUI

struct CantOpen: View {
    private let words: String
    private let why: String
    private let place: NothingPlace
    private let again: (() -> Void)?

    init(name: String, why: String, again: (() -> Void)? = nil) { self.init("Couldn\u{2019}t open \(name)", why: why, again: again) }

    init(_ words: String, why: String, place: NothingPlace = .high, again: (() -> Void)? = nil) {
        (self.words, self.why, self.place, self.again) = (words, why, place, again)
    }

    var body: some View {
        Nothing(words, mood: .error, size: 128, place: place) {
            VStack(spacing: 16) {
                Text(why).words(.sub).foregroundStyle(Theme.text2).multilineTextAlignment(.center)
                if let again { Button("Try Again", action: again).buttonStyle(.quiet).accessibilityIdentifier("try-again") }
            }
        }
    }
}
