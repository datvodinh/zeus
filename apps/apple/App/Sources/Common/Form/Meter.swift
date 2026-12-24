import DesignSystem
import SwiftUI

struct Meter: View {
    let label: String
    let value: String
    let part: Double

    var body: some View {
        VStack(spacing: Kit.pick(8, pad: 8, mac: 6)) {
            HStack(spacing: Kit.pick(12, pad: 12, mac: 10)) {
                Text(label).foregroundStyle(Theme.text).frame(maxWidth: .infinity, alignment: .leading)
                Text(value).monospacedDigit().foregroundStyle(Theme.text2).layoutPriority(1)
            }
            .words(.body)
            .lineLimit(1)
            MeterLine(part: part)
        }
        .padding(.top, Kit.pick(3, pad: 2, mac: 2))
        .padding(.bottom, Kit.pick(4, pad: 3, mac: 3))
        .row()
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("meter")
    }
}

struct MeterLine: View {
    let part: Double

    var body: some View {
        GeometryReader { box in
            Capsule().fill(Theme.off)
            Capsule().fill(Theme.text).frame(width: box.size.width * min(1, max(0, part)))
        }
        .clipShape(.capsule)
        .frame(height: Kit.pick(5, pad: 5, mac: 4))
        .animation(.settle, value: part)
        .accessibilityHidden(true)
    }
}
