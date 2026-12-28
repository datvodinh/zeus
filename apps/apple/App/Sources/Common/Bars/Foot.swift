import DesignSystem
import SwiftUI

struct FootButtons<Buttons: View>: View {
    @Environment(\.barPlace) private var place
    @Environment(\.paneEdge) private var edge
    /// How wide their page is at most, with its sides.
    var widest: CGFloat = 776
    @ViewBuilder let buttons: Buttons

    var body: some View {
        if Kit.wide {
            let home = HomeBar.high > 0
            HStack(spacing: 8) {
                Spacer(minLength: 0)
                buttons
            }
            .environment(\.asksInRow, true)
            .padding(.horizontal, place == .page ? 28 : Kit.paneSide)
            .frame(maxWidth: place == .page ? widest : .infinity)
            .frame(maxWidth: .infinity)
            .padding(.top, 10)
            .padding(.bottom, place == .page ? home ? 14 : 24 : home ? edge - 4 : 16)
        } else {
            VStack(spacing: 10) { buttons }.padding(.horizontal, 16).padding(.top, 10).modifier(AboveHome())
        }
    }
}

struct AboveHome: ViewModifier {
    @State private var up = Keyboard.up

    func body(content: Content) -> some View {
        content.padding(.bottom, up ? 10 : HomeBar.high > 0 ? 0 : 14).animation(.keyboard, value: up).hearsKeyboard($up)
    }
}

extension View {
    func foot(_ shown: Bool = true, @ViewBuilder _ buttons: () -> some View) -> some View {
        let buttons = buttons()
        return lower { if shown { FootButtons { buttons } } }
    }
}
