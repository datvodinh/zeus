import SwiftUI

#if os(iOS)
    import UIKit
#endif

public struct SheetPage<Content: View, Foot: View>: View {
    public enum Size: Sendable { case fits, tall }

    private let title: String
    private let size: Size
    private let width: CGFloat
    private let back: (() -> Void)?
    private let done: String?
    private let closes: Bool
    private let aside: AnyView?
    private let content: Content
    private let foot: Foot
    @Environment(\.dismiss) private var dismiss
    @State private var high: CGFloat = 0
    @State private var low: CGFloat = 0
    @State private var room: CGFloat = 0
    @State private var typing = false

    public init(
        _ title: String, size: Size = .fits, width: CGFloat = 420, back: (() -> Void)? = nil, done: String? = nil, closes: Bool = true,
        aside: AnyView? = nil,
        @ViewBuilder content: () -> Content, @ViewBuilder foot: () -> Foot = { EmptyView() }
    ) {
        self.title = title
        self.size = size
        self.width = width
        self.back = back
        self.done = done
        self.closes = closes
        self.aside = aside
        self.content = content()
        self.foot = foot()
    }

    private var hasFoot: Bool { Foot.self != EmptyView.self }

    public var body: some View {
        Group {
            if Kit.wide { dialog } else { sheet }
        }
        .environment(\.ground, .sheet)
        .presentationBackground(Theme.sheet)
    }

    private var sheet: some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(spacing: Kit.now.gap) { content }
                    .padding(.horizontal, 18)
                    .padding(.bottom, hasFoot ? 0 : 28)
                    .frame(maxWidth: .infinity)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        high = $0
                    }
            }
            .scrollBounceBehavior(.basedOnSize)
            .scrollIndicators(.hidden)
            .softEnds()
            if hasFoot {
                VStack(spacing: 10) { foot }
                    .padding(.horizontal, 18)
                    .padding(.top, 14)
                    .padding(.bottom, 18)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        low = $0
                    }
            }
        }
        .padding(.top, 70)
        .overlay(alignment: .top) { head }
        .ignoresSafeArea(.container, edges: .bottom)
        .modifier(Detents(high: size == .tall ? nil : 70 + high + low - HomeBar.high))
        .presentationDragIndicator(.hidden)
    }

    private var head: some View {
        ZStack {
            Text(title).words(.strong).foregroundStyle(Theme.text).lineLimit(1).padding(.horizontal, 54)
            HStack {
                if let back {
                    RoundButton("chevron.left", label: "Back", back: .fill, action: back).accessibilityIdentifier("sheet-back")
                } else if closes {
                    RoundButton("xmark", label: "Close", back: .fill) { dismiss() }.accessibilityIdentifier("sheet-close")
                }
                Spacer(minLength: 0)
            }
        }
        .frame(height: 44)
        .padding(14)
    }

    /// As high as what it holds. Only beside the keyboard may it be lower, and then its content scrolls: a sheet that
    /// may always be lower is measured once, before it knows its content, and stays a strip.
    @ViewBuilder private var dialog: some View {
        #if os(iOS)
            box
                .frame(maxHeight: typing ? .infinity : nil, alignment: .top)
                .presentationSizing(.fitted)
                .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillShowNotification)) { _ in typing = true }
                .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillHideNotification)) { _ in typing = false }
        #else
            box
        #endif
    }

    private var tall: CGFloat? { size == .tall ? 460 : high > 0 ? min(high, 560) : nil }

    private var box: some View {
        VStack(alignment: .leading, spacing: 0) {
            if !title.isEmpty {
                Text(title).words(.name).foregroundStyle(Theme.text).lineLimit(1).padding(.horizontal, 4).padding(.bottom, 14)
                    .accessibilityAddTraits(.isHeader)
            }
            ScrollView {
                VStack(spacing: Kit.now.gap) { content }
                    .frame(maxWidth: .infinity)
                    .onGeometryChange(for: CGFloat.self) {
                        $0.size.height
                    } action: {
                        high = $0
                    }
            }
            .scrollBounceBehavior(.basedOnSize)
            .softEnds()
            .onGeometryChange(for: CGFloat.self) {
                $0.size.height
            } action: {
                room = $0
            }
            .scrollClipDisabled(size == .fits && high <= room + 1)
            .frame(minHeight: typing ? nil : tall, idealHeight: tall, maxHeight: tall ?? 560)
            HStack(spacing: 8) {
                aside
                Spacer(minLength: 0)
                if let back {
                    Button("Back", action: back).buttonStyle(.quiet).accessibilityIdentifier("sheet-back")
                } else if closes {
                    Button(done ?? (hasFoot ? "Cancel" : "Done")) { dismiss() }
                        .buttonStyle(.quiet)
                        .keyboardShortcut(.cancelAction)
                        .accessibilityIdentifier("sheet-close")
                }
                foot
            }
            .environment(\.asksInRow, true)
            .padding(.top, 18)
        }
        .padding(Kit.pick(20, pad: 24, mac: 20))
        .frame(width: Kit.pick(width, pad: width + 60, mac: width))
    }
}

private struct Detents: ViewModifier {
    let high: CGFloat?

    func body(content: Content) -> some View {
        #if os(iOS)
            if let high { content.presentationDetents([.height(max(120, high))]) } else { content.presentationDetents([.large]) }
        #else
            content
        #endif
    }
}
