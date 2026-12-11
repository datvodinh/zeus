#if os(iOS)
    import Components
    import DesignSystem
    import SwiftUI

    /// The iPhone's Mochis (component 54): one row you swipe, around and around. The one in the middle is the
    /// project's face: 96, then 60 at 45%, then 44 at 18%, 22 apart.
    struct MochiRow: View {
        @Binding var look: String
        let tone: String
        @State private var position = ScrollPosition(idType: Never.self)
        @State private var at = -1
        @State private var moving = false

        private static let looks = ProjectLook.avatarLooks
        private static let copies = 9
        private static let count = looks.count * copies
        fileprivate static let slot: CGFloat = 100

        var body: some View {
            GeometryReader { g in
                let middle = g.frame(in: .global).midX
                let side = max(0, (g.size.width - Self.slot) / 2)
                ScrollView(.horizontal) {
                    LazyHStack(spacing: 0) {
                        ForEach(0..<Self.count, id: \.self) { i in
                            MochiBust(look: Self.looks[i % Self.looks.count].key, tone: tone, size: 96)
                                .frame(width: Self.slot, height: 96)
                                .accessibilityHidden(true)
                                .visualEffect { bust, p in
                                    let place = Place((p.frame(in: .global).midX - middle) / Self.slot)
                                    return bust.scaleEffect(place.size / 96).opacity(place.opacity).offset(x: place.shift)
                                }
                                .contentShape(Rectangle())
                                .onTapGesture {
                                    moving = true
                                    withAnimation(.snappy(duration: 0.3)) { show(i) }
                                }
                        }
                    }
                    .frame(width: CGFloat(Self.count) * Self.slot)
                    .padding(.horizontal, side)
                }
                .scrollIndicators(.hidden)
                .scrollTargetBehavior(Slots())
                .scrollPosition($position)
                .onScrollGeometryChange(for: Int.self) {
                    Int(($0.contentOffset.x / Self.slot).rounded())
                } action: { _, now in
                    arrive(now)
                }
                .onScrollPhaseChange { _, phase in
                    moving = phase != .idle
                    if !moving { rest() }
                }
            }
            .frame(height: 96)
            .onChange(of: look, initial: true) { _, _ in if !moving { rest() } }
            .task { rest() }
            .sensoryFeedback(.selection, trigger: look) { was, _ in !was.isEmpty }
            .accessibilityElement()
            .accessibilityLabel("Mochi")
            .accessibilityValue(at < 0 ? "" : Self.looks[at % Self.looks.count].name)
            .accessibilityAdjustableAction { step in
                guard let home = Self.home(look) else { return }
                look = Self.looks[(home + (step == .increment ? 1 : -1)) % Self.looks.count].key
            }
            .accessibilityIdentifier("mochi-row")
        }

        /// The slot of a look in the middle copy, so there are as many Mochis on both sides.
        private static func home(_ look: String) -> Int? {
            looks.firstIndex { $0.key == look }.map { $0 + looks.count * (copies / 2) }
        }

        /// Slot `i` is in the middle at `i` slots of offset, whatever the width.
        private func show(_ i: Int) { position.scrollTo(x: CGFloat(i) * Self.slot) }

        /// Another slot is in the middle: your swipe chose it, anything else goes back to the project's face.
        private func arrive(_ now: Int) {
            at = now
            guard (0..<Self.count).contains(now) else { return }
            if moving { look = Self.looks[now % Self.looks.count].key } else { rest() }
        }

        private func rest() {
            if let home = Self.home(look), home != at { show(home) }
        }

        /// How a bust looks `d` places from the middle.
        private struct Place {
            let size: CGFloat
            let opacity: Double
            let shift: CGFloat

            init(_ d: CGFloat) {
                let far = abs(d)
                size = Self.along(far, [96, 60, 44, 44])
                opacity = Self.along(far, [1, 0.45, 0.18, 0])
                shift = (d < 0 ? -1 : 1) * Self.along(far, [0, 100, 174, 240]) - d * MochiRow.slot
            }

            private static func along(_ far: CGFloat, _ steps: [CGFloat]) -> CGFloat {
                let low = min(Int(far), steps.count - 1), high = min(low + 1, steps.count - 1)
                return steps[low] + (steps[high] - steps[low]) * min(far - CGFloat(low), 1)
            }
        }
    }

    /// A swipe ends on a slot.
    private struct Slots: ScrollTargetBehavior {
        func updateTarget(_ target: inout ScrollTarget, context: TargetContext) {
            target.rect.origin.x = (target.rect.minX / MochiRow.slot).rounded() * MochiRow.slot
        }
    }
#endif
