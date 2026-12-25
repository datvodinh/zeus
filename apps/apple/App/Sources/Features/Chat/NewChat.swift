import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct NewChat: View {
    static let starts = ["Look around the code", "Run the tests", "What changed this week?"]

    let project: Project
    let facts: ChatFacts
    let send: (String, String) -> Void

    private var away: Bool { facts.away && !facts.machine.isEmpty }

    var body: some View {
        Lifted(low: Kit.pick(234, pad: 116, mac: 116)) {
            ViewThatFits(in: .vertical) {
                hello(face: true)
                hello(face: false)
                Color.clear
            }
            ZStack(alignment: .bottom) { below.transition(.opacity) }.frame(maxWidth: .infinity).animation(.fade, value: project.needsRepository)
        }
        .padding(.horizontal, Kit.pick(16, pad: 28, mac: 28))
        .padding(.bottom, Kit.pick(5, pad: 10, mac: 10))
        .contentShape(Rectangle())
        .modifier(TouchClosesKeyboard(alone: false))
        .region("new-chat")
    }

    private func hello(face: Bool) -> some View {
        VStack(spacing: 0) {
            if face {
                let size: CGFloat = Kit.pick(140, pad: 136, mac: 128)
                Yields(size: size, least: 56) { Face(project.look, mood: away ? .sleep : .hello, size: size, seat: .whole) }
                    .padding(.bottom, Kit.pick(16, pad: 14, mac: 12))
            }
            Text(project.name)
                .words(.title)
                .foregroundStyle(Theme.text)
                .lineLimit(2)
                .balanced()
                .accessibilityIdentifier("new-chat-name")
            if away {
                Text("Its messages are on \(facts.machine), which is offline.")
                    .words(.body)
                    .foregroundStyle(Theme.text2)
                    .balanced()
                    .padding(.top, 6)
                    .accessibilityIdentifier("new-chat-line")
            }
        }
        .multilineTextAlignment(.center)
        .padding(.vertical, 14)
    }

    @ViewBuilder private var below: some View {
        if !project.lostWith.isEmpty {
            EmptyView()
        } else if project.repository.isEmpty {
            ChooseRepository(project: project, alone: true)
        } else if !facts.away {
            starts.region("first-messages")
        }
    }

    @ViewBuilder private var starts: some View {
        if Kit.wide {
            HStack(spacing: 8) { ForEach(Self.starts, id: \.self, content: start) }
        } else {
            VStack(alignment: .trailing, spacing: 8) { ForEach(Self.starts, id: \.self, content: start) }.frame(maxWidth: .infinity, alignment: .trailing)
        }
    }

    private func start(_ words: String) -> some View {
        let high: CGFloat = Kit.pick(44, pad: 44, mac: 32)
        return Button {
            send(words, "")
        } label: {
            Text(words)
                .font(.role(.body, Kit.reading))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .padding(.horizontal, Kit.pick(18, pad: 18, mac: 15))
                .frame(height: high.grown)
                .card(high.grown / 2)
                .contentShape(Capsule())
        }
        .buttonStyle(.press)
        .accessibilityIdentifier("first-message")
    }
}
