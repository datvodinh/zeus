import DesignSystem
import Mochi
import SwiftUI

/// First run (mac-spec, First run): Mochi says hello in the main column, "Welcome to" the app, one tinted glass
/// button and, while it lasts, Getting started as a card under it. The sidebar already has its three places, so
/// nothing moves when the first project arrives.
struct DeskFirstRun: View {
    @Environment(Nav.self) private var nav
    @State private var shown = false

    private static let product = Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? ""

    var body: some View {
        GeometryReader { window in
            ScrollView {
                welcome.frame(maxWidth: .infinity, minHeight: window.size.height)
            }
            .scrollBounceBehavior(.basedOnSize)
        }
        .background(Theme.bg.ignoresSafeArea())
        .onAppear { withAnimation(.fade.delay(0.08)) { shown = true } }
        .region("first-run")
    }

    private var welcome: some View {
        VStack(spacing: 18) {
            Face(mood: .hello, size: CGFloat(300).grown, seat: .large)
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
                    .foregroundStyle(Theme.onAccent)
                    .padding(.horizontal, 22)
                    .frame(minWidth: 198, minHeight: 45)
                    .background(Capsule().fill(Theme.accent))
                    .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .opacity(shown ? 1 : 0)
            .accessibilityIdentifier("new-project-zero")
            GettingStarted()
                .frame(maxWidth: DeskLook.card)
                .opacity(shown ? 1 : 0)
        }
        .padding(.bottom, 36)
    }
}
