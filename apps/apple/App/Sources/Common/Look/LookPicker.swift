import Components
import DesignSystem
import Mochi
import SwiftUI

struct LookPicker: View {
    enum Place { case sheet, popover }
    private enum Rack: Hashable { case hat, item }

    @Binding var look: Look
    var place = Place.sheet
    @State private var rack = Rack.hat

    var body: some View {
        VStack(spacing: 0) {
            Face(look, size: Kit.pick(148, pad: 148, mac: 128), seat: .whole)
                .watchesPointer()
                .accessibilityHidden(true)
                .padding(.top, Kit.pick(-8, pad: 6, mac: 6))
                .padding(.bottom, Kit.pick(20, pad: 18, mac: 18))
            tints.padding(.bottom, Kit.pick(22, pad: 18, mac: 18))
            Segments("rack", place: .sheet, options: [(value: .hat, label: "Hat"), (value: .item, label: "Holding")], selection: $rack)
            racks
        }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("look-picker")
        #if os(iOS)
            .sensoryFeedback(.selection, trigger: look)
        #endif
    }

    private var tints: some View {
        let size: CGFloat = Kit.pick(34, pad: 26, mac: 22)
        return HStack(spacing: Kit.pick(0, pad: 22, mac: 18)) {
            ForEach(Look.colors, id: \.key) { color in
                let on = look.color == color.key
                Button {
                    look.color = color.key
                } label: {
                    Circle()
                        .fill(Theme.tone(color.key))
                        .frame(width: size, height: size)
                        .overlay { Circle().stroke(Theme.text, lineWidth: 2.5).padding(-4.25).opacity(on ? 1 : 0) }
                        .animation(.fade, value: on)
                        .contentShape(Circle().inset(by: -8))
                }
                .buttonStyle(.press)
                .accessibilityLabel(color.name)
                .accessibilityAddTraits(on ? .isSelected : [])
                .accessibilityIdentifier("tint-\(color.key)")
                if !Kit.wide, color.key != Look.colors.last?.key { Spacer(minLength: 0) }
            }
        }
        .padding(.horizontal, Kit.pick(16, pad: 0, mac: 0))
    }

    private var racks: some View {
        ZStack {
            grid(on: rack == .hat, side: -1) {
                ForEach(Look.hats, id: \.key) { hat in
                    cell(hat.key, hat.name, on: look.hat == hat.key) {
                        look.hat = hat.key
                    } inside: {
                        Face(Look(hat: hat.key, color: look.color), size: cellSize)
                    }
                }
            }
            grid(on: rack == .item, side: 1) {
                cell("none", "Nothing", on: look.item.isEmpty) {
                    look.item = ""
                } inside: {
                    Face(Look(hat: look.hat, color: look.color), size: cellSize)
                }
                ForEach(Look.items, id: \.key) { item in
                    cell(item.key, item.name, on: look.item == item.key) {
                        look.item = item.key
                    } inside: {
                        ItemPicture(item.key, size: cellSize)
                    }
                }
            }
        }
        .frame(height: place == .popover ? 226 : Kit.pick(268, pad: 268, mac: 244))
        .clipped()
        .padding(.horizontal, bleed)
        .animation(.travel, value: rack)
    }

    private var bleed: CGFloat { place == .popover ? -12 : Kit.pick(-18, pad: -24, mac: -20) }

    private var cellSize: CGFloat { place == .popover ? 48 : Kit.pick(58, pad: 58, mac: 54) }

    private func grid<Cells: View>(on: Bool, side: CGFloat, @ViewBuilder cells: () -> Cells) -> some View {
        let edge: CGFloat = place == .popover ? 8 : Kit.pick(14, pad: 16, mac: 16)
        return ScrollView {
            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 0), count: 5), spacing: Kit.pick(20, pad: 18, mac: 16), content: cells)
                .padding(.horizontal, edge)
                .padding(.top, place == .popover ? 20 : Kit.pick(26, pad: 24, mac: 22))
                .padding(.bottom, Kit.pick(40, pad: 34, mac: 34))
        }
        .scrollIndicators(.never)
        .mask {
            VStack(spacing: 0) {
                LinearGradient(colors: [.clear, Theme.mask], startPoint: UnitPoint(x: 0.5, y: 0.16), endPoint: .bottom).frame(height: 24)
                Theme.mask
                LinearGradient(colors: [Theme.mask, .clear], startPoint: .top, endPoint: .bottom).frame(height: 44)
            }
        }
        .offset(x: on ? 0 : side * 64)
        .opacity(on ? 1 : 0)
        .allowsHitTesting(on)
        .accessibilityHidden(true, isEnabled: !on)
    }

    private func cell<Inside: View>(
        _ key: String, _ name: String, on: Bool, pick: @escaping () -> Void, @ViewBuilder inside: () -> Inside
    ) -> some View {
        Button(action: pick) {
            inside()
                .background {
                    Theme.rounded(20).fill(Theme.lens)
                        .padding(EdgeInsets(top: -9, leading: -5, bottom: -5, trailing: -5))
                        .opacity(on ? 1 : 0)
                        .animation(.fade, value: on)
                }
                .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .help(Kit.pointer ? name : "")
        .accessibilityLabel(name)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("look-\(key)")
    }
}

struct LookSheet: View {
    @Binding var look: Look

    var body: some View {
        SheetPage("", width: 440) {
            LookPicker(look: $look).padding(.bottom, Kit.pick(-28, pad: 0, mac: 0))
        }
        .region("look-sheet")
    }
}
