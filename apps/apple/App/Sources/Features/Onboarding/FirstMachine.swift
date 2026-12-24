import DesignSystem
import SwiftUI

struct FirstMachine: View {
    let joined: Bool
    let add: () -> Void
    let next: () -> Void
    let skip: () -> Void

    var body: some View {
        Intro(id: "pair", item: "laptop", title: "Add your first machine", words: "Any Mac, Linux box or Windows PC.") {
            Button("Add a Machine", action: add).buttonStyle(Capsules.main.first).accessibilityIdentifier("add-first-machine")
            Button(joined ? "Continue" : "Not Now", action: joined ? next : skip)
                .buttonStyle(Capsules.bare.first)
                .accessibilityIdentifier(joined ? "continue" : "skip")
        }
    }
}
