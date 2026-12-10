import DesignSystem
import SwiftUI

extension EnvironmentValues {
    /// Which of onboarding's five steps a page is (sign in is 1); 0 outside onboarding.
    @Entry var onboardingStep = 0
}

/// "Step N of 5" over five bars: the steps done, the one you are on, the ones left.
struct StepBars: View {
    static let count = 5
    let step: Int

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Step \(step) of \(Self.count)")
                .font(Theme.F.footnote)
                .foregroundStyle(Theme.text3)
                .accessibilityIdentifier("onb-step")
            HStack(spacing: 4) {
                ForEach(1...Self.count, id: \.self) { i in
                    Capsule()
                        .fill(i < step ? Theme.text2 : i == step ? Theme.text : Theme.overlay(0.12))
                        .frame(height: 4)
                }
            }
            .accessibilityHidden(true)
        }
        .padding(.horizontal, 4)
    }
}
