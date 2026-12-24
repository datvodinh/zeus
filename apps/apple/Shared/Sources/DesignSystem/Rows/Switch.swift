import SwiftUI

public struct Switch: View {
    @Binding private var isOn: Bool
    @Environment(\.isEnabled) private var enabled

    public init(isOn: Binding<Bool>) {
        _isOn = isOn
    }

    public var body: some View {
        let box = Kit.pick(CGSize(width: 52, height: 32), pad: CGSize(width: 52, height: 32), mac: CGSize(width: 32, height: 19))
        let knob: CGFloat = Kit.pick(27, pad: 27, mac: 15)
        let gap = (box.height - knob) / 2
        Capsule()
            .fill(isOn ? Theme.accent : Theme.off)
            .overlay(alignment: isOn ? .trailing : .leading) {
                Circle()
                    .fill(isOn ? Theme.onAccent : Theme.knob)
                    .shadow(color: Theme.shadow(dark: 0.3, light: 0.3), radius: 2, y: 1)
                    .frame(width: knob, height: knob)
                    .padding(gap)
            }
            .frame(width: box.width, height: box.height)
            .contentShape(Capsule())
            .opacity(enabled ? 1 : 0.5)
            .animation(.snap, value: isOn)
            .onTapGesture { isOn.toggle() }
            .accessibilityAddTraits([.isButton, .isToggle])
            .accessibilityValue(isOn ? "On" : "Off")
    }
}

public struct AppToggleStyle: ToggleStyle {
    public init() {}

    public func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: Kit.now.gap) {
            configuration.label
                .words(.body)
                .foregroundStyle(Theme.text)
                .frame(maxWidth: .infinity, alignment: .leading)
            Switch(isOn: configuration.$isOn)
        }
        .accessibilityRepresentation {
            Toggle(isOn: configuration.$isOn) { configuration.label }
        }
    }
}

extension ToggleStyle where Self == AppToggleStyle {
    public static var app: AppToggleStyle { AppToggleStyle() }
}
