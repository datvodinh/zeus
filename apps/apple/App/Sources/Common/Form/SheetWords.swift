import AppRules
import DesignSystem
import SwiftUI

struct SheetQuestion: View {
    @Environment(\.ground) private var ground
    private let words: String

    init(_ words: String) {
        self.words = words
    }

    var body: some View {
        let quiet = Kit.wide && ground == .sheet
        Text(words)
            .words(quiet ? .body : .ask)
            .foregroundStyle(quiet ? Theme.text2 : Theme.text)
            .multilineTextAlignment(Kit.wide ? .leading : .center)
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: Kit.wide ? .leading : .center)
            .padding(.horizontal, quiet ? 4 : Kit.pick(20, pad: 14, mac: 14))
            .padding(.top, quiet ? 0 : 4)
            .padding(.bottom, quiet ? 2 : 6)
    }
}

struct Lead: View {
    private let words: String
    private let leading: Bool

    init(_ words: String, leading: Bool = Kit.wide) {
        self.words = words
        self.leading = leading
    }

    var body: some View {
        Text(words)
            .words(.sub)
            .foregroundStyle(Theme.text2)
            .multilineTextAlignment(leading ? .leading : .center)
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: leading ? .leading : .center)
            .padding(.horizontal, Kit.pick(6, pad: 4, mac: 4))
            .padding(.bottom, Kit.pick(4, pad: 2, mac: 2))
    }
}

struct Refused: View {
    private let words: String

    init(_ words: String) {
        self.words = words
    }

    var body: some View {
        if !words.isEmpty {
            Text(Fmt.nice(words))
                .words(.sub)
                .foregroundStyle(Theme.danger)
                .multilineTextAlignment(Kit.wide ? .leading : .center)
                .fixedSize(horizontal: false, vertical: true)
                .frame(maxWidth: .infinity, alignment: Kit.wide ? .leading : .center)
                .padding(.horizontal, Kit.pick(18, pad: 4, mac: 4))
        }
    }
}
