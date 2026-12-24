import AppRules
import DesignSystem
import Mochi
import SwiftUI

struct Intro<Foot: View>: View {
    let id: String
    var mood = Mood.ready
    var item = ""
    let title: String
    let words: String
    var error = ""
    var back: (() -> Void)?
    @ViewBuilder let foot: Foot

    var body: some View {
        Group {
            if Kit.wide {
                VStack(spacing: 12) {
                    greeting.frame(maxWidth: .infinity)
                    IntroFoot(error: error) { foot }
                }
            } else {
                Lifted(low: 218) {
                    greeting
                    IntroFoot(error: error) { foot }
                }
            }
        }
        .modifier(IntroPage(id: id, back: back))
    }

    private var greeting: some View {
        let face: CGFloat = Kit.pick(270, pad: 270, mac: 250)
        return ViewThatFits(in: .vertical) {
            hello(face)
            hello(face * 0.62)
            ScrollView { hello(0) }
        }
    }

    private func hello(_ face: CGFloat) -> some View {
        VStack(spacing: 0) {
            if face > 0 {
                Face(mood: mood, size: face, seat: .large, item: item)
                    .padding(.bottom, Kit.pick(34, pad: 20, mac: 14))
            }
            Text(title).words(.title).foregroundStyle(Theme.text).balanced().accessibilityAddTraits(.isHeader)
            Text(words)
                .words(Kit.wide ? .chat : .body)
                .foregroundStyle(Theme.text2)
                .balanced()
                .frame(maxWidth: Kit.pick(CGFloat(300), pad: 380, mac: 300).grown)
                .padding(.top, Kit.pick(10, pad: 6, mac: 6))
        }
        .multilineTextAlignment(.center)
        .padding(.vertical, 12)
        .padding(.horizontal, 16)
    }
}

struct IntroFoot<Buttons: View>: View {
    var error = ""
    @ViewBuilder let buttons: Buttons

    var body: some View {
        if Kit.wide {
            stack.frame(maxWidth: 320)
        } else {
            stack.frame(maxWidth: 420).padding(.horizontal, 16).modifier(AboveHome())
        }
    }

    private var stack: some View {
        VStack(spacing: Kit.pick(10, pad: 6, mac: 6)) {
            if !error.isEmpty {
                Text(Fmt.nice(error))
                    .words(.body)
                    .foregroundStyle(Theme.danger)
                    .multilineTextAlignment(.center)
                    .balanced()
                    .padding(.horizontal, 12)
                    .padding(.bottom, 4)
                    .accessibilityIdentifier("error")
            }
            buttons
        }
    }
}

struct IntroPage: ViewModifier {
    let id: String
    let back: (() -> Void)?
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var here = false

    func body(content: Content) -> some View {
        content
            .opacity(here ? 1 : 0)
            .offset(x: here || still ? 0 : 24)
            .onAppear { withAnimation(.settle) { here = true } }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .padding(.bottom, Kit.wide ? 20 : 0)
            .ignoresSafeArea(.container, edges: Kit.pointer ? .top : [])
            .contentShape(Rectangle())
            .watchesPointer()
            .modifier(IntroBack(back: back))
            .background(Theme.bg.ignoresSafeArea())
            .region(id)
    }
}

private struct IntroBack: ViewModifier {
    let back: (() -> Void)?

    func body(content: Content) -> some View {
        #if os(macOS)
            content.toolbar {
                if let back {
                    ToolbarItem(placement: .navigation) {
                        Button(action: back) { Label("Back", systemImage: "chevron.left") }.accessibilityIdentifier("back")
                    }
                }
            }
        #else
            content.overlay(alignment: .topLeading) {
                if let back {
                    RoundButton("chevron.left", label: "Back", back: .glass, action: back)
                        .accessibilityIdentifier("back")
                        .padding(.leading, 16)
                        .padding(.top, Kit.wide ? 16 : 0)
                }
            }
        #endif
    }
}

extension Capsules {
    var first: some ButtonStyle { FirstButton(style: Kit.wide ? wide.tall : wide) }
}

private struct FirstButton: ButtonStyle {
    let style: Capsules

    func makeBody(configuration: Configuration) -> some View {
        style.makeBody(configuration: configuration).frame(maxWidth: Kit.pick(.infinity, pad: 280, mac: 264))
    }
}
