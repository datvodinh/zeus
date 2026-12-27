import DesignSystem
import SwiftUI

struct Ends: View {
    let dictation: Dictation
    let full: Bool
    let busy: Bool
    var off = false
    var small = false
    var saves = false
    var steady = false
    var waits = false
    var stop: (() -> Void)?
    let hear: () -> Void
    let send: () -> Void

    var body: some View {
        let sends = full || busy
        HStack(spacing: dictation.on ? 8 : Kit.pick(0, pad: 4, mac: 2)) {
            if steady || dictation.on || ((stop == nil || full) && (Kit.wide || !sends)) { mic }
            if !sends, let stop {
                round("stop.fill", "Stop", ink: Theme.text, ground: Theme.fill, action: stop)
                    .keyboardShortcut(".", modifiers: .command)
                    .accessibilityIdentifier("stop")
                    .transition(.scale(scale: 0.6).combined(with: .opacity))
            } else if sends || waits {
                round(
                    saves ? "checkmark" : "arrow.up", saves ? "Save" : "Send", ink: sends ? Theme.onAccent : Theme.text3,
                    ground: sends ? Theme.accent : Theme.fill, action: send
                )
                .disabled(off || busy || !full)
                .keyboardShortcut(.return, modifiers: .command)
                .accessibilityIdentifier("send")
                .transition(.scale(scale: 0.6).combined(with: .opacity))
            }
        }
        .animation(.snap, value: sends)
        .animation(.snap, value: dictation.on)
        #if os(iOS)
            .sensoryFeedback(.impact(weight: .light), trigger: dictation.on)
        #endif
    }

    private var side: CGFloat { small ? Kit.pick(44, pad: 40, mac: 24) : Kit.pick(44, pad: 44, mac: 28) }

    private var mic: some View {
        Button(action: hear) {
            if dictation.on {
                Waves(levels: dictation.levels.suffix(5))
                    .frame(width: side, height: side)
                    .background(Theme.accent, in: .circle)
            } else {
                Image(systemName: "mic")
                    .font(.system(size: glyph, weight: .medium))
                    .foregroundStyle(Kit.wide ? Theme.text2 : Theme.text)
                    .frame(width: side, height: side)
                    .contentShape(Circle())
            }
        }
        .buttonStyle(.press)
        .help(dictation.on ? "Stop Dictation" : "Dictate")
        .accessibilityLabel(dictation.on ? "Stop Dictation" : "Dictate")
        .accessibilityIdentifier(dictation.on ? "dictation-stop" : "dictate")
    }

    private var glyph: CGFloat { small ? Kit.pick(18, pad: 12, mac: 12) : Kit.pick(18, pad: 14, mac: 14) }

    private func round(_ icon: String, _ label: String, ink: Color, ground: Color, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Image(systemName: icon)
                .font(.system(size: icon == "stop.fill" ? glyph - 3 : glyph - 1, weight: .bold))
                .foregroundStyle(ink)
                .contentTransition(.symbolEffect(.replace))
                .frame(width: side, height: side)
                .background(ground, in: .circle)
        }
        .buttonStyle(.press)
        .help(label)
        .accessibilityLabel(label)
    }
}

private struct Waves: View {
    let levels: ArraySlice<CGFloat>

    var body: some View {
        HStack(spacing: Kit.pick(3, pad: 3, mac: 1.5)) {
            ForEach(Array(levels.enumerated()), id: \.offset) { _, level in
                Capsule().frame(width: Kit.pick(3, pad: 3, mac: 2), height: Kit.pick(5, pad: 5, mac: 4) + Kit.pick(15, pad: 13, mac: 9) * level)
            }
        }
        .foregroundStyle(Theme.onAccent)
        .animation(.linear(duration: 0.08), value: Array(levels))
        .accessibilityHidden(true)
    }
}

extension Dictation {
    func joined(_ typed: String) -> String {
        [typed, text].filter { !$0.isEmpty }.joined(separator: typed.isEmpty || typed.hasSuffix(" ") || typed.hasSuffix("\n") ? "" : " ")
    }

    func ends(_ typed: String) -> String {
        stop()
        return joined(typed)
    }
}
