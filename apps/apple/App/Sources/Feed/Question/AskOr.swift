import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct Tucked {
    let line: String
    let open: () -> Void
}

extension [Item] {
    @MainActor var openQuestions: [QuestionVm] {
        compactMap { item in
            if case .question(_, _, let q) = item, q.state == "open", !Answers.shared.isHeld(q.id) { q } else { nil }
        }
        .sorted { $0.createdMs < $1.createdMs }
    }

    @MainActor var asking: Set<String> { Set(openQuestions.map(\.thread)) }
}

struct AskOr<Asking: View, Box: View>: View {
    let question: String?
    let line: String
    let stream: String
    @ViewBuilder let ask: (@escaping () -> Void) -> Asking
    @ViewBuilder let box: (Tucked?) -> Box
    @State private var away: Bool

    init(
        question: String?, line: String, stream: String, @ViewBuilder ask: @escaping (@escaping () -> Void) -> Asking,
        @ViewBuilder box: @escaping (Tucked?) -> Box
    ) {
        self.question = question
        self.line = line
        self.stream = stream
        self.ask = ask
        self.box = box
        _away = State(initialValue: !Drafts.shared[stream].isEmpty)
    }

    var body: some View {
        let actions = MessageActions.shared
        let busy = actions.replying?.stream == stream || actions.editing?.stream == stream
        let asks = question != nil && !away && !busy
        Dock(asks: asks) {
            if asks {
                ask { withAnimation(.settle) { away = true } }.id(question).transition(.dock)
            } else {
                box(question == nil ? nil : Tucked(line: line) { open(busy) }).transition(.dock)
            }
        }
        .animation(.settle, value: asks)
        .animation(.settle, value: question)
        .onChange(of: question) { away = !Drafts.shared[stream].isEmpty }
    }

    private func open(_ busy: Bool) {
        if busy { MessageActions.shared.cancel() }
        Keyboard.hide()
        withAnimation(.settle) { away = false }
    }
}

extension AnyTransition {
    @MainActor fileprivate static var dock: AnyTransition {
        .asymmetric(insertion: .opacity.animation(.settle.delay(0.07)), removal: .opacity.animation(.easeOut(duration: 0.06)))
    }
}

struct TuckedLine: View {
    let tucked: Tucked

    var body: some View {
        Button(action: tucked.open) {
            HStack(spacing: 8) {
                Text(tucked.line).words(.sub, .semibold).foregroundStyle(Theme.text).lineLimit(1)
                    .frame(maxWidth: .infinity, alignment: .leading)
                Image(systemName: "chevron.up")
                    .font(.drawn(Kit.pick(13, pad: 12, mac: 11), .bold))
                    .foregroundStyle(Theme.text2)
                    .accessibilityHidden(true)
            }
            .padding(.horizontal, Kit.pick(20, pad: 18, mac: 18))
            .padding(.top, Kit.pick(7, pad: 6, mac: 6))
            .frame(height: CGFloat(Kit.pick(42, pad: 40, mac: 34)).grown)
            .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .accessibilityIdentifier("question-fold")
    }
}
