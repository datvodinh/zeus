#if os(iOS)
    import Components
    import DesignSystem
    import SwiftUI

    /// The iPhone's Mochis (component 54): one row you swipe, around and around. The one in the middle is the
    /// project's face: 96, then 60 at 45%, then 44 at 18%, 22 apart.
    struct MochiRow: View {
        @Binding var look: String
        let tone: String
        @State private var at: Int?

        private static let looks = ProjectLook.avatarLooks
        private static let copies = 9
        private static let slot: CGFloat = 100

        var body: some View {
            GeometryReader { g in
                let middle = g.frame(in: .global).midX
                ScrollView(.horizontal) {
                    LazyHStack(spacing: 0) {
                        ForEach(0..<Self.looks.count * Self.copies, id: \.self) { i in
                            MochiBust(look: Self.looks[i % Self.looks.count].key, tone: tone, size: 96)
                                .frame(width: Self.slot, height: 96)
                                .visualEffect { bust, p in
                                    let place = Place((p.frame(in: .global).midX - middle) / Self.slot)
                                    return bust.scaleEffect(place.size / 96).opacity(place.opacity).offset(x: place.shift)
                                }
                                .contentShape(Rectangle())
                                .onTapGesture { withAnimation(.snappy(duration: 0.3)) { at = i } }
                        }
                    }
                    .scrollTargetLayout()
                }
                .scrollIndicators(.hidden)
                .contentMargins(.horizontal, max(0, (g.size.width - Self.slot) / 2), for: .scrollContent)
                .scrollTargetBehavior(.viewAligned)
                .scrollPosition(id: $at, anchor: .center)
                .onScrollPhaseChange { _, phase in if phase == .idle { recenter() } }
            }
            .frame(height: 96)
            .onChange(of: at) { _, now in if let now { look = Self.looks[now % Self.looks.count].key } }
            .onChange(of: look, initial: true) { _, now in
                if let at, Self.looks[at % Self.looks.count].key == now { return }
                at = Self.home(now)
            }
            .sensoryFeedback(.selection, trigger: look) { was, _ in !was.isEmpty }
            .accessibilityElement()
            .accessibilityLabel("Mochi")
            .accessibilityValue(Self.looks.first { $0.key == look }?.name ?? "")
            .accessibilityAdjustableAction { step in
                guard let at else { return }
                self.at = at + (step == .increment ? 1 : -1)
                recenter()
            }
            .accessibilityIdentifier("mochi-row")
        }

        /// The slot of a look in the middle copy, so there are as many Mochis on both sides.
        private static func home(_ look: String) -> Int? {
            looks.firstIndex { $0.key == look }.map { $0 + looks.count * (copies / 2) }
        }

        private func recenter() {
            guard let at, let home = Self.home(Self.looks[at % Self.looks.count].key), home != at else { return }
            self.at = home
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
#endif
