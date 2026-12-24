#if os(iOS)
    import AppRules
    import DesignSystem
    import SwiftUI

    struct KeyBar: View {
        private static let arrows = [("\u{2190}", "left"), ("\u{2191}", "up"), ("\u{2193}", "down"), ("\u{2192}", "right")]

        @Binding var keys: HeldKeys
        let send: (ScreenInputEvent) -> Void
        @State private var typed = TypedKeys()
        @State private var last: (name: String, at: Date)?
        @FocusState private var typing: Bool

        var body: some View {
            ScrollView(.horizontal) {
                HStack(spacing: 4) {
                    key("esc", "esc")
                    key("tab", "tab")
                    hold("ctrl", "ctrl")
                    hold("option", "\u{2325}")
                    hold("cmd", "\u{2318}")
                    ForEach(Self.arrows, id: \.1) { key($0.0, $0.1) }
                    cap("Paste", id: "key-paste") { if let paste = ScreenInputEvent.paste { send(paste) } }
                }
                .padding(.horizontal, 5)
            }
            .scrollIndicators(.hidden)
            .scrollBounceBehavior(.basedOnSize, axes: .horizontal)
            .frame(height: 48)
            .clipShape(.capsule)
            .glassEffect(.regular, in: .capsule)
            .frame(maxWidth: 480)
            .background { field }
            .onAppear { typing = true }
            .region("key-bar")
        }

        private var field: some View {
            TextField("Keys", text: Binding(get: { typed.text }, set: { typed.change(to: $0).forEach(send) }))
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .focused($typing)
                .onSubmit {
                    send(typed.enter())
                    typing = true
                }
                .frame(width: 1, height: 1)
                .opacity(0.01)
                .accessibilityIdentifier("screen-keys")
        }

        private func key(_ label: String, _ name: String) -> some View {
            cap(label, id: "key-\(name)") { send(ScreenInputEvent(action: "key", text: name)) }
        }

        private func hold(_ name: String, _ label: String) -> some View {
            let stays = keys.locked.contains(name)
            return cap(label, id: "key-\(name)", on: keys.held.contains(name), stays: stays) { press(name) }
                .accessibilityLabel(name)
                .accessibilityAddTraits(keys.on.contains(name) ? .isSelected : [])
        }

        private func cap(_ label: String, id: String, on: Bool = false, stays: Bool = false, _ action: @escaping () -> Void) -> some View {
            Button(action: action) {
                Text(label)
                    .font(.drawn(15, .semibold))
                    .foregroundStyle(stays ? Theme.onAccent : Theme.text)
                    .padding(.horizontal, 10)
                    .frame(minWidth: 38, minHeight: 38)
                    .background(stays ? Theme.accent : on ? Theme.lens : .clear, in: .capsule)
                    .contentShape(Capsule())
            }
            .buttonStyle(.press)
            .accessibilityIdentifier(id)
        }

        private func press(_ name: String) {
            let now = Date()
            if let last, last.name == name, now.timeIntervalSince(last.at) < 0.35 {
                keys.lock(name)
                self.last = nil
            } else {
                keys.tap(name)
                last = (name, now)
            }
        }
    }
#endif
