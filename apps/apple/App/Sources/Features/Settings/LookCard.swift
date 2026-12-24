import AppRules
import DesignSystem
import SwiftUI
import Tokens

struct LookCard: View {
    @Environment(\.asForm) private var asForm
    @State private var look = Appearance.shared
    @State private var scale = TextScale.shared

    var body: some View {
        let all = VStack(spacing: 0) {
            HStack(spacing: Kit.wide ? 12 : 0) {
                ForEach([AppearanceMode.system, .light, .dark], id: \.self) { ModeChoice(mode: $0, on: look.mode == $0) }
            }
            swatches.padding(.top, Kit.pick(20, pad: 22, mac: 20))
            size.padding(.top, Kit.pick(22, pad: 20, mac: 20))
        }
        .sensoryFeedback(.selection, trigger: look.mode)
        .sensoryFeedback(.selection, trigger: look.accent)
        .sensoryFeedback(.selection, trigger: scale.step)
        Group {
            if asForm { all.padding(.horizontal, 60).padding(.top, 6) } else { all.padding(18).card() }
        }
        .region("appearance")
    }

    private var swatches: some View {
        HStack(spacing: Kit.pick(0, pad: 20, mac: 14)) {
            ForEach(AccentChoice.allCases, id: \.self) { choice in
                if !Kit.wide, choice != AccentChoice.allCases.first { Spacer(minLength: 0) }
                swatch(choice)
            }
        }
        .padding(.horizontal, Kit.wide ? 0 : 6)
        .accessibilityElement(children: .contain)
        .accessibilityLabel("Your color")
    }

    private func swatch(_ choice: AccentChoice) -> some View {
        let on = look.accent == choice
        let size: CGFloat = Kit.pick(34, pad: 30, mac: 22)
        return Button {
            withAnimation(.fade) { look.accent = choice }
        } label: {
            Circle()
                .fill(choice.fill)
                .overlay { Circle().strokeBorder(Theme.sep, lineWidth: 0.5) }
                .frame(width: size, height: size)
                .overlay { Circle().strokeBorder(Theme.text, lineWidth: 2.5).padding(-5.5).opacity(on ? 1 : 0) }
                .contentShape(Circle().inset(by: -6))
        }
        .buttonStyle(.press)
        .help(choice.name)
        .accessibilityLabel(choice.name)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("accent-\(choice.rawValue)")
    }

    private var size: some View {
        let last = Double(Sizes.factors.count - 1)
        return HStack(spacing: 14) {
            Text(verbatim: "A").font(.system(size: 14, weight: .semibold)).accessibilityHidden(true)
            Slider(value: Binding(get: { Double(scale.step) }, set: { scale.step = Int($0.rounded()) }), in: 0...last, label: { Text("Text size") })
                .labelsHidden()
                .tint(Theme.accent)
                .accessibilityLabel("Text size")
                .accessibilityValue("\(scale.step + 1) of \(Sizes.factors.count)")
                .accessibilityAdjustableAction { way in
                    scale.step = min(max(scale.step + (way == .increment ? 1 : -1), 0), Sizes.factors.count - 1)
                }
                .accessibilityIdentifier("text-size")
            Text(verbatim: "A").font(.system(size: 22, weight: .semibold)).accessibilityHidden(true)
        }
        .foregroundStyle(Theme.text)
        .padding(.horizontal, 4)
        .frame(maxWidth: Kit.pick(.infinity, pad: 340, mac: 260))
    }
}

private struct ModeChoice: View {
    let mode: AppearanceMode
    let on: Bool
    @State private var box = CGRect.zero

    var body: some View {
        Button {
            AppLook.choose(mode, from: CGPoint(x: box.midX, y: box.minY + 52))
        } label: {
            VStack(spacing: 9) {
                MiniScreen(mode: mode)
                    .overlay {
                        Theme.rounded(MiniScreen.radius + 5.5).strokeBorder(Theme.text, lineWidth: 2.5).padding(-5.5).opacity(on ? 1 : 0)
                    }
                Text(mode.name).words(.sub, on ? .semibold : nil).foregroundStyle(on ? Theme.text : Theme.text2)
            }
            .frame(maxWidth: .infinity)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .onGeometryChange(for: CGRect.self) {
            $0.frame(in: .global)
        } action: {
            box = $0
        }
        .accessibilityLabel(mode.name)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("mode-\(mode.rawValue)")
    }
}

private struct MiniScreen: View {
    let mode: AppearanceMode

    static var radius: CGFloat { Kit.wide ? 12 : 15 }
    private static var size: CGSize { Kit.wide ? CGSize(width: 140, height: 88) : CGSize(width: 62, height: 112) }

    var body: some View {
        ZStack {
            if let scheme = mode.scheme {
                screen.environment(\.colorScheme, scheme)
            } else {
                screen.environment(\.colorScheme, .light)
                screen.environment(\.colorScheme, .dark).mask {
                    HStack(spacing: 0) {
                        Color.clear
                        Theme.mask
                    }
                }
            }
        }
        .frame(width: Self.size.width, height: Self.size.height)
        .clipShape(Theme.rounded(Self.radius))
        .accessibilityHidden(true)
    }

    private var screen: some View {
        let wide = Kit.wide
        return VStack(alignment: .trailing, spacing: wide ? 5 : 6) {
            Theme.rounded(wide ? 4 : 6)
                .fill(Theme.text)
                .frame(width: (Self.size.width - (wide ? 56 : 14)) * 0.62, height: wide ? 11 : 13)
            ForEach(0..<2, id: \.self) { _ in Theme.rounded(wide ? 4 : 6).fill(wide ? Theme.bg3 : Theme.bg2).frame(height: wide ? 15 : 20) }
        }
        .padding(.top, wide ? 12 : 14)
        .padding(.leading, wide ? 46 : 7)
        .padding(.trailing, wide ? 10 : 7)
        .frame(width: Self.size.width, height: Self.size.height, alignment: .top)
        .overlay(alignment: .leading) { if wide { Theme.rounded(8).fill(Theme.bg3).frame(width: 32).padding(4) } }
        .background(Theme.bg)
        .overlay { Theme.rounded(Self.radius).strokeBorder(Theme.sep, lineWidth: 1) }
        .clipped()
    }
}
