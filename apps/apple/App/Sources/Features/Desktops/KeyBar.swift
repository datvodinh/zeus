import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The keys an iPhone keyboard lacks: esc, tab, modifiers (tap holds one for the next key, double tap locks it), arrows
/// and Paste pinned on the right. The row scrolls sideways from the page's 16 inset, starting at esc, and like the
/// control bar keeps its size at every Text size. Typing goes to the desktop through a hidden field.
struct KeyBar: View {
    static let order = ["ctrl", "option", "cmd", "shift"]
    static func glyph(_ m: String) -> String { ["ctrl": "\u{2303}", "option": "\u{2325}", "cmd": "\u{2318}", "shift": "\u{21E7}"][m] ?? m }

    @Binding var held: Set<String>
    @Binding var locked: Set<String>
    let send: (ScreenInputEvent) -> Void
    @FocusState private var typing: Bool
    @State private var typed = ""

    var body: some View {
        HStack(spacing: 6) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 6) {
                    key("esc") { send(ScreenInputEvent(action: "key", text: "esc")) }
                    key("tab") { send(ScreenInputEvent(action: "key", text: "tab")) }
                    mod("ctrl", "ctrl")
                    mod("option", "\u{2325}")
                    mod("cmd", "\u{2318}")
                    key("\u{2190}") { send(ScreenInputEvent(action: "key", text: "left")) }
                    key("\u{2191}") { send(ScreenInputEvent(action: "key", text: "up")) }
                    key("\u{2193}") { send(ScreenInputEvent(action: "key", text: "down")) }
                    key("\u{2192}") { send(ScreenInputEvent(action: "key", text: "right")) }
                }
                .padding(.leading, 16)
            }
            key("Paste") {
                #if os(iOS)
                    if let s = UIPasteboard.general.string, !s.isEmpty { send(ScreenInputEvent(action: "paste", text: s)) }
                #endif
            }
            .accessibilityIdentifier("key-paste")
            .padding(.trailing, 16)
        }
        .background {
            TypingField(text: $typed, focused: $typing, send: send)
                .frame(width: 1, height: 1)
                .opacity(0.01)
        }
        .onAppear { typing = true }
        .region("key-bar")
    }

    private func key(_ label: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(label)
                .font(.system(size: 16, weight: .medium))
                .frame(minWidth: 40, minHeight: 40)
                .padding(.horizontal, 6)
                .background(RoundedRectangle(cornerRadius: 9, style: .continuous).fill(Theme.bg3))
        }
        .buttonStyle(.plain)
        .foregroundStyle(Theme.text)
        .accessibilityIdentifier("key-\(label)")
    }

    private func mod(_ name: String, _ label: String) -> some View {
        let on = held.contains(name) || locked.contains(name)
        return Text(label)
            .font(.system(size: 16, weight: .medium))
            .frame(minWidth: 40, minHeight: 40)
            .padding(.horizontal, 6)
            .foregroundStyle(on ? Theme.ink : Theme.text)
            .background(RoundedRectangle(cornerRadius: 9, style: .continuous).fill(on ? Theme.text : Theme.bg3))
            .overlay(alignment: .bottom) {
                if locked.contains(name) { Circle().fill(Theme.ink).frame(width: 4, height: 4).padding(.bottom, 4) }
            }
            .contentShape(Rectangle())
            .onTapGesture(count: 2) {
                held.remove(name)
                locked.insert(name)
            }
            .onTapGesture {
                if locked.contains(name) {
                    locked.remove(name)
                } else if held.contains(name) {
                    held.remove(name)
                } else {
                    held.insert(name)
                }
            }
            .accessibilityAddTraits(.isButton)
            .accessibilityLabel(name)
            .accessibilityIdentifier("key-\(name)")
    }
}

/// The hidden field that carries the iPhone keyboard's typing to the desktop: characters, Return and Delete.
private struct TypingField: View {
    @Binding var text: String
    var focused: FocusState<Bool>.Binding
    let send: (ScreenInputEvent) -> Void

    var body: some View {
        TextField("", text: $text)
            .focused(focused)
            #if os(iOS)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
            #endif
            .onChange(of: text) { was, now in
                if now.count > was.count, now.hasPrefix(was) {
                    send(ScreenInputEvent(action: "type", text: String(now.dropFirst(was.count))))
                } else if now.count < was.count {
                    for _ in 0..<(was.count - now.count) { send(ScreenInputEvent(action: "key", text: "backspace")) }
                }
                if now.count > 64 { text = "" }
            }
            .onSubmit {
                send(ScreenInputEvent(action: "key", text: "enter"))
                text = ""
                focused.wrappedValue = true
            }
            .accessibilityIdentifier("screen-keys")
    }
}
