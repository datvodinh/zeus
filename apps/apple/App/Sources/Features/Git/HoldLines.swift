import AppRules
import ClientKit
import DesignSystem
import SwiftUI
#if os(iOS)
    import UIKit
#endif

struct HoldLines: ViewModifier {
    let gutter: CGFloat
    let began: (CGFloat) -> Void
    let moved: (CGFloat) -> Void
    let ended: () -> Void
    #if os(macOS)
        @State private var on = false
    #endif

    func body(content: Content) -> some View {
        #if os(iOS)
            content.gesture(LinePress(began: began, moved: moved, ended: ended))
        #else
            content.simultaneousGesture(
                DragGesture(minimumDistance: 0)
                    .onChanged { drag in
                        if !on {
                            guard drag.startLocation.x < gutter else { return }
                            on = true
                            began(drag.startLocation.y)
                        }
                        moved(drag.location.y)
                    }
                    .onEnded { _ in
                        if on { ended() }
                        on = false
                    })
        #endif
    }
}

#if os(iOS)
    private struct LinePress: UIGestureRecognizerRepresentable {
        let began: (CGFloat) -> Void
        let moved: (CGFloat) -> Void
        let ended: () -> Void

        func makeUIGestureRecognizer(context: Context) -> UILongPressGestureRecognizer {
            let press = UILongPressGestureRecognizer()
            press.minimumPressDuration = 0.35
            return press
        }

        func handleUIGestureRecognizerAction(_ press: UILongPressGestureRecognizer, context: Context) {
            let y = context.converter.localLocation.y
            switch press.state {
            case .began: began(y)
            case .changed: moved(y)
            case .ended, .cancelled, .failed: ended()
            default: break
            }
        }
    }
#endif

struct HeldLines {
    struct Key: PreferenceKey {
        static var defaultValue: HeldLines? { nil }

        static func reduce(value: inout HeldLines?, nextValue: () -> HeldLines?) { value = value ?? nextValue() }
    }

    let box: Anchor<CGRect>
    let path: String
    let lines: [PatchLine]
    let close: @MainActor () -> Void
}

struct LinesMenu: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let held: HeldLines
    let thread: String
    @State private var above: Bool?

    private var high: CGFloat {
        CGFloat(thread.isEmpty ? 1 : 2) * MenuWord.high.grown + 2 * MenuWord.edge
    }

    var body: some View {
        GeometryReader { space in
            let box = space[held.box]
            let seen = space.bounds(of: .scrollView(axis: .vertical)) ?? CGRect(origin: .zero, size: space.size)
            let flips = above ?? (box.maxY + 8 + high > seen.maxY - 60)
            ZStack(alignment: .topLeading) {
                Color.clear
                    .contentShape(Rectangle().inset(by: -3000))
                    .onTapGesture { held.close() }
                    .accessibilityAddTraits(.isButton)
                    .accessibilityLabel("Close")
                    .accessibilityIdentifier("lines-close")
                menu.offset(x: 16, y: flips ? box.minY - 8 - high : box.maxY + 8)
            }
            .onAppear { above = flips }
        }
    }

    private var menu: some View {
        let lines = held.lines.filter { $0.kind != .hunk }
        return VStack(spacing: 0) {
            if !thread.isEmpty {
                MenuWord(words: "Ask the Thread") {
                    held.close()
                    Quotes.shared.ask(thread, held.path, lines)
                    nav.returnTo(.thread(thread))
                }
                .accessibilityIdentifier("ask-thread")
            }
            MenuWord(words: "Copy") {
                held.close()
                Clipboard.copy(lines.map(\.text).joined(separator: "\n"))
                model.show("Copied")
            }
            .accessibilityIdentifier("copy-lines")
        }
        .padding(MenuWord.edge)
        .frame(width: Kit.pick(232, pad: 232, mac: 180))
        .glassEffect(.regular, in: .rect(cornerRadius: Kit.pick(26, pad: 26, mac: 16)))
        .transition(.scale(scale: 0.9, anchor: .topLeading).combined(with: .opacity))
    }
}

private struct MenuWord: View {
    let words: String
    let action: () -> Void
    @State private var over = false

    static var high: CGFloat { Kit.pick(46, pad: 44, mac: 26) }
    static var edge: CGFloat { Kit.pick(8, pad: 8, mac: 6) }

    var body: some View {
        Button(action: action) {
            Text(words)
                .font(.role(.body))
                .foregroundStyle(over ? Theme.onAccent : Theme.text)
                .padding(.horizontal, Kit.pick(14, pad: 14, mac: 10))
                .frame(maxWidth: .infinity, alignment: .leading)
                .frame(height: Self.high.grown)
                .background(over ? Theme.accent : .clear, in: .rect(cornerRadius: Kit.pick(18, pad: 18, mac: 10)))
                .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .onHover { over = $0 && Kit.pointer }
    }
}
