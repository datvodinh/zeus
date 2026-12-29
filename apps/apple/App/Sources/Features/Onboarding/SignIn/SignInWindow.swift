import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct SignInWay: Identifiable {
    let id: String
    let title: String
    var mark: String?
    let go: @MainActor () -> Void
}

/// The mascot, its words and the ways in: on a pane of glass on the desk, on the page itself on a phone.
struct SignInWindow: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let ways: [SignInWay]
    let busy: Bool
    let cancel: () -> Void

    static var face: CGFloat { Kit.pick(270, pad: 210, mac: 210) }

    private var gate: Gate { nav.gate }

    var body: some View {
        Group {
            if Kit.wide {
                VStack(spacing: 0) {
                    greeting
                    foot.frame(width: 320).padding(.top, 26)
                }
                .padding(.vertical, 36)
                .frame(width: 424)
                .frame(maxHeight: CGFloat(550).grown)
                .background { Pane(gate: gate) }
                .padding(.vertical, 20)
            } else {
                Lifted(low: 218) {
                    greeting
                    foot.frame(maxWidth: 420).padding(.horizontal, 16).modifier(AboveHome())
                }
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .ignoresSafeArea(.container, edges: Kit.pointer ? .top : [])
        .contentShape(Rectangle())
        .watchesPointer()
        .modifier(IntroBack(back: gate.asks && !busy ? { model.forgetBroker() } : nil))
    }

    private var greeting: some View {
        ViewThatFits(in: .vertical) {
            VStack(spacing: Kit.pick(30, pad: 10, mac: 10)) {
                SignInFace(gate: gate, size: Self.face).zIndex(1)
                words
            }
            ScrollView { words }
        }
    }

    private var words: some View {
        ZStack(alignment: .top) {
            Speech(title: "Hi, I\u{2019}m Mochi", words: "I run your agents on your own machines.", on: gate.moment != .fails)
            Speech(title: "Not signed in", words: Fmt.nice(gate.error), on: gate.moment == .fails, id: "error")
        }
        .modifier(Arrives(here: gate.isHere, after: gate.returns ? 0.06 : 0.24))
    }

    private var foot: some View {
        let gap: CGFloat = Kit.pick(10, pad: 0, mac: 0)
        let offered = ![.waits, .checks, .enters].contains(gate.moment)
        return VStack(spacing: Kit.pick(10, pad: 8, mac: 8)) {
            if let first = ways.first { MainWay(way: first, moment: gate.moment) }
            ZStack(alignment: .top) {
                VStack(spacing: gap) {
                    ForEach(ways.dropFirst()) { way in
                        Button(way.title, action: way.go).buttonStyle(Self.bare).accessibilityIdentifier(way.id)
                    }
                }
                .modifier(InTurn(on: offered))
                Button("Cancel", action: cancel)
                    .buttonStyle(Self.bare)
                    .accessibilityIdentifier("cancel-signin")
                    .modifier(InTurn(on: gate.moment == .waits))
            }
        }
        .disabled(busy && gate.asks)
        .modifier(Arrives(here: gate.isHere, after: gate.returns ? 0.14 : 0.34))
    }

    private static var bare: Capsules { Kit.wide ? .bare.wide.tall : .bare.wide }
}

private struct Speech: View {
    @Environment(\.accessibilityReduceMotion) private var reduce
    let title: String
    let words: String
    let on: Bool
    var id = "greeting"

    var body: some View {
        VStack(spacing: Kit.pick(10, pad: 6, mac: 6)) {
            Text(title).words(.title).foregroundStyle(Theme.text).balanced().accessibilityAddTraits(.isHeader)
            Text(words)
                .words(Kit.wide ? .chat : .body)
                .foregroundStyle(Theme.text2)
                .balanced()
                .frame(maxWidth: Kit.pick(CGFloat(310), pad: 300, mac: 290).grown)
                .frame(minHeight: 2 * (Kit.wide ? Role.chat : Role.body).line, alignment: .top)
                .accessibilityIdentifier(id)
        }
        .multilineTextAlignment(.center)
        .padding(.horizontal, 16)
        .opacity(on ? 1 : 0)
        .offset(y: on || reduce ? 0 : 8)
        .blur(radius: on || reduce ? 0 : 5)
        .accessibilityHidden(true, isEnabled: !on)
    }
}

/// One of two sets of buttons in the same place: the other ways in, or Cancel.
private struct InTurn: ViewModifier {
    @Environment(\.accessibilityReduceMotion) private var reduce
    let on: Bool

    func body(content: Content) -> some View {
        content
            .opacity(on ? 1 : 0)
            .offset(y: on || reduce ? 0 : -8)
            .animation(reduce ? .fade : on ? .easeOut(duration: 0.22).delay(0.09) : .easeOut(duration: 0.16), value: on)
            .allowsHitTesting(on)
            .accessibilityHidden(true, isEnabled: !on)
    }
}

/// How a part of the window comes, and how it goes when the window opens into the app.
struct Arrives: ViewModifier {
    @Environment(\.accessibilityReduceMotion) private var reduce
    let here: Bool
    let after: Double
    var seconds = 0.56
    var scale = 1.0
    var blur = 6.0

    func body(content: Content) -> some View {
        let still = here || reduce
        content
            .opacity(here ? 1 : 0)
            .scaleEffect(still ? 1 : scale)
            .offset(y: still ? 0 : 14)
            .blur(radius: still ? 0 : blur)
            .animation(reduce ? .fade : here ? .spring(duration: seconds, bounce: 0).delay(after) : .easeOut(duration: 0.2), value: here)
    }
}

/// The glass behind it all. As it lets you in it grows past the edges of the window. It moves with the gate's own
/// `withAnimation`: glass does not see an animation written on a view.
private struct Pane: View {
    @Environment(\.accessibilityReduceMotion) private var reduce
    let gate: Gate

    var body: some View {
        let still = gate.isHere || reduce
        Color.clear
            .floats(in: Theme.rounded(40))
            .padding(gate.moment == .enters && !reduce ? -560 : 0)
            .scaleEffect(still || gate.moment == .enters ? 1 : 0.965)
            .offset(y: still || gate.moment == .enters ? 0 : 18)
            .opacity(gate.isHere ? 1 : 0)
            .accessibilityHidden(true)
    }
}
