import AppRules
import ClientKit
import DesignSystem
import SwiftUI

struct Pill: View {
    let words: String
    @State private var over = false

    var body: some View {
        HStack(spacing: Kit.pick(6, pad: 6, mac: 5)) {
            Text(words).lineLimit(1)
            Image(systemName: "chevron.down")
                .font(.system(size: Kit.pick(10, pad: 10, mac: 8), weight: .bold))
                .accessibilityHidden(true)
        }
        .font(.drawn(Kit.pick(15, pad: 15, mac: 12), Kit.wide ? .medium : .semibold))
        .foregroundStyle(Kit.wide && !over ? Theme.text2 : Theme.text)
        .padding(.horizontal, Kit.pick(14, pad: 12, mac: 10))
        .frame(height: Kit.pick(36, pad: 40, mac: 28))
        .background(Kit.wide ? over ? Theme.hover : .clear : Theme.fill, in: .capsule)
        .contentShape(Capsule())
        .onHover { over = $0 && Kit.pointer }
        .animation(.easeOut(duration: 0.12), value: over)
    }
}

struct ModelPill: View {
    let pick: ModelPick
    var press: (() -> Void)?
    @State private var open = false

    var body: some View {
        let name = ModelLists.shared.name(pick.harness, pick.model)
        let answered = ModelLists.shared.answered(pick.harness)
        Button {
            if let press { press() } else { open = true }
        } label: {
            Pill(words: name)
        }
        .buttonStyle(.press)
        .modifier(OpensModels(pick: pick, open: $open))
        .frame(maxWidth: Kit.pick(180, pad: 260, mac: 220), alignment: .leading)
        .fixedSize(horizontal: false, vertical: true)
        .loadsModels(pick.harness)
        .opacity(answered ? 1 : 0)
        .animation(.fade, value: answered)
        .accessibilityLabel("Model")
        .accessibilityValue(name)
        .accessibilityIdentifier("model-capsule")
    }
}

struct OpensModels: ViewModifier {
    let pick: ModelPick
    @Binding var open: Bool

    func body(content: Content) -> some View {
        if Kit.wide {
            content.popover(isPresented: $open, arrowEdge: .bottom) {
                ScrollView {
                    ModelChoice(pick: pick).padding(12)
                }
                .scrollIndicators(.never)
                .frame(maxHeight: 420)
                .fixedSize(horizontal: false, vertical: true)
                .frame(width: 300)
                .environment(\.ground, .sheet)
                .presentationBackground(Theme.sheet)
                .region("model-popover")
            }
        } else {
            content.sheetOverKeyboard(isPresented: $open) { ModelSheet(pick: pick) }
        }
    }
}

struct ModelSheet: View {
    let pick: ModelPick

    var body: some View {
        SheetPage("Model") { ModelChoice(pick: pick) }.region("model-popover")
    }
}
