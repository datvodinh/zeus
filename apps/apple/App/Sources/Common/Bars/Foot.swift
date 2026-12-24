import DesignSystem
import SwiftUI

struct FootButtons<Buttons: View>: View {
    @Environment(\.barPlace) private var place
    @ViewBuilder let buttons: Buttons

    var body: some View {
        if Kit.wide {
            HStack(spacing: 8) {
                Spacer(minLength: 0)
                buttons
            }
            .environment(\.asksInRow, true)
            .padding(.horizontal, place == .page ? 24 : 10)
            .padding(.top, 10)
            .padding(.bottom, place == .page ? 24 : 10)
        } else {
            VStack(spacing: 10) { buttons }.padding(.horizontal, 16).padding(.top, 10).modifier(AboveHome())
        }
    }
}

struct AboveHome: ViewModifier {
    var low: CGFloat = 0

    func body(content: Content) -> some View {
        #if os(iOS)
            let up = KeyboardWatch.shared.up
            content.padding(.bottom, up ? 10 : HomeBar.high > 0 ? -low : 14 - low / 2).animation(.keyboard, value: up)
        #else
            content.padding(.bottom, 14 - low / 2)
        #endif
    }
}

extension View {
    func foot(_ shown: Bool = true, @ViewBuilder _ buttons: () -> some View) -> some View {
        let buttons = buttons()
        return safeAreaBar(edge: .bottom, spacing: 0) {
            if shown { FootButtons { buttons } }
        }
    }

    func lowBar(@ViewBuilder _ bar: () -> some View) -> some View {
        let bar = bar()
        return safeAreaBar(edge: .bottom, spacing: 0) { bar.padding(.horizontal, 16).padding(.top, 8).modifier(AboveHome(low: 10)) }
    }
}
