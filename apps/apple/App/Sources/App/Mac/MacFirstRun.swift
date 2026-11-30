#if os(macOS)
    import DesignSystem
    import SwiftUI

    /// First run (mac-spec, First run): Mochi says hello in the main column, "Welcome to" the app, and one tinted glass
    /// button. The sidebar already has its three places, so nothing moves when the first project arrives.
    struct MacFirstRun: View {
        @Environment(Nav.self) private var nav
        @State private var shown = false

        private static let product = Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? ""

        var body: some View {
            VStack(spacing: 18) {
                Mochi(state: .hello, size: CGFloat(300).grown, entrance: true)
                Text("Welcome to \(Self.product)")
                    .font(.mac(size: 27, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .opacity(shown ? 1 : 0)
                    .accessibilityIdentifier("empty")
                Button {
                    nav.newProject = true
                } label: {
                    Text("New Project")
                        .font(.mac(size: 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .padding(.horizontal, 22)
                        .frame(minWidth: 198, minHeight: 45)
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.tint(Color.white.opacity(0.17)).interactive(), in: .capsule)
                .opacity(shown ? 1 : 0)
                .accessibilityIdentifier("new-project-zero")
            }
            .padding(.bottom, 36)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Theme.bg.ignoresSafeArea())
            .onAppear { withAnimation(.easeOut(duration: 0.25).delay(0.08)) { shown = true } }
            .region("first-run")
        }
    }
#endif
